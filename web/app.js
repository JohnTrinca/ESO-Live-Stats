"use strict";

// Dashboard: griglia di frame (gridstack), layout salvati sul backend,
// stato in tempo reale via Server-Sent Events.

const { widgets, el, compact, duration } = ESOMeter;
const $ = (id) => document.getElementById(id);

const ui = {
  dot: $("fight-dot"),
  label: $("fight-label"),
  time: $("fight-time"),
  fightSelect: $("fight-select"),
  editToggle: $("edit-toggle"),
  editBar: $("edit-bar"),
  layoutSelect: $("layout-select"),
  widgetAdd: $("widget-add"),
  warning: $("warning"),
  logbar: $("logbar"),
  dialog: $("settings"),
};

// --- archiviazione locale (solo cache e preferenze) ---

const store = {
  get(key, fallback) {
    try {
      const v = localStorage.getItem("esometer." + key);
      return v === null ? fallback : JSON.parse(v);
    } catch {
      return fallback;
    }
  },
  set(key, value) {
    try {
      localStorage.setItem("esometer." + key, JSON.stringify(value));
    } catch {
      /* archiviazione non disponibile */
    }
  },
};

// --- layout ---

function defaultLayouts() {
  return {
    version: 1,
    layouts: [
      {
        name: "Predefinito",
        widgets: [
          { id: "w1", type: "damage", x: 0, y: 0, w: 12, h: 14, settings: {} },
          { id: "w2", type: "enemies", x: 0, y: 14, w: 12, h: 5, settings: {} },
          { id: "w3", type: "heal", x: 0, y: 19, w: 6, h: 9, settings: {} },
          { id: "w4", type: "deaths", x: 6, y: 19, w: 6, h: 9, settings: {} },
          { id: "w5", type: "ultimates", x: 0, y: 28, w: 6, h: 9, settings: {} },
          { id: "w6", type: "debuffs", x: 6, y: 28, w: 6, h: 9, settings: {} },
        ],
      },
      {
        name: "Analisi",
        widgets: [
          { id: "a1", type: "damage", x: 0, y: 0, w: 6, h: 12, settings: {} },
          { id: "a2", type: "abilities", x: 6, y: 0, w: 6, h: 12, settings: {} },
          { id: "a3", type: "taken", x: 0, y: 12, w: 6, h: 9, settings: {} },
          { id: "a4", type: "resources", x: 6, y: 12, w: 6, h: 9, settings: {} },
          { id: "a5", type: "buffs", x: 0, y: 21, w: 6, h: 10, settings: {} },
          { id: "a6", type: "buffs", x: 6, y: 21, w: 6, h: 10, settings: { group: "defensive" } },
          { id: "a7", type: "phases", x: 0, y: 31, w: 4, h: 9, settings: {} },
          { id: "a8", type: "cpm", x: 4, y: 31, w: 4, h: 9, settings: {} },
          { id: "a9", type: "synergies", x: 8, y: 31, w: 4, h: 9, settings: {} },
        ],
      },
    ],
  };
}

let layoutsDoc = defaultLayouts();
let layout = null; // layout corrente (riferimento dentro layoutsDoc)
let grid = null;
const instances = new Map(); // id del frame → { def, settings, api, el }

async function loadLayouts() {
  let doc = null;
  try {
    const res = await fetch("api/layouts");
    if (res.ok) doc = await res.json();
  } catch {
    /* backend non raggiungibile: si usa la cache */
  }
  if (!doc || !Array.isArray(doc.layouts) || doc.layouts.length === 0) {
    doc = store.get("layouts", null);
  }
  if (!doc || !Array.isArray(doc.layouts) || doc.layouts.length === 0) doc = defaultLayouts();
  layoutsDoc = doc;
}

let saveTimer = null;
function saveLayouts() {
  store.set("layouts", layoutsDoc);
  clearTimeout(saveTimer);
  saveTimer = setTimeout(async () => {
    try {
      const res = await fetch("api/layouts", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(layoutsDoc),
      });
      if (!res.ok) throw new Error(res.statusText);
    } catch (err) {
      showWarning(`Layout non salvato sul programma: ${err.message}`);
    }
  }, 400);
}

function pickLayoutName() {
  const fromUrl = new URLSearchParams(location.search).get("layout");
  const names = layoutsDoc.layouts.map((l) => l.name);
  for (const n of [fromUrl, store.get("layout", null)]) {
    if (n && names.includes(n)) return n;
  }
  return names[0];
}

function renderLayoutSelect() {
  ui.layoutSelect.replaceChildren(
    ...layoutsDoc.layouts.map((l) => {
      const o = el("option", "", l.name);
      o.value = l.name;
      return o;
    }),
  );
  ui.layoutSelect.value = layout.name;
}

function nextWidgetId() {
  const used = new Set(layoutsDoc.layouts.flatMap((l) => l.widgets.map((w) => w.id)));
  let i = 1;
  while (used.has("w" + i)) i++;
  return "w" + i;
}

// --- frame ---

function frameSettings(def, w) {
  return { ...def.defaults, ...(w.settings || {}) };
}

function buildFrame(w) {
  const def = widgets.get(w.type);
  const item = el("div", "grid-stack-item");
  item.setAttribute("gs-id", w.id);
  const content = el("div", "grid-stack-item-content frame");
  const head = el("header", "frame-head");
  const title = el("span", "frame-title", def ? def.title : `Frame sconosciuto: ${w.type}`);
  const gear = el("button", "icon edit-only", "⚙");
  gear.title = "Impostazioni";
  const close = el("button", "icon edit-only", "✕");
  close.title = "Rimuovi";
  head.append(title, el("span", "spacer"), gear, close);
  const body = el("div", "frame-body");
  content.append(head, body);
  item.append(content);

  gear.addEventListener("click", () => openSettings(w.id));
  close.addEventListener("click", () => removeFrame(w.id));

  const inst = { w, def, el: item, body, api: null };
  mountWidget(inst);
  instances.set(w.id, inst);
  return item;
}

function mountWidget(inst) {
  if (inst.api && inst.api.destroy) inst.api.destroy();
  inst.body.replaceChildren();
  inst.body.removeAttribute("style");
  inst.api = inst.def ? inst.def.create(inst.body, frameSettings(inst.def, inst.w)) : null;
}

function addFrameToGrid(w, autoPosition) {
  const item = buildFrame(w);
  grid.el.append(item);
  grid.makeWidget(item, autoPosition ? { w: w.w, h: w.h, autoPosition: true } : { x: w.x, y: w.y, w: w.w, h: w.h });
  const n = item.gridstackNode;
  if (n) Object.assign(w, { x: n.x, y: n.y, w: n.w, h: n.h });
}

function removeFrame(id) {
  const inst = instances.get(id);
  if (!inst) return;
  if (inst.api && inst.api.destroy) inst.api.destroy();
  grid.removeWidget(inst.el);
  instances.delete(id);
  layout.widgets = layout.widgets.filter((w) => w.id !== id);
  saveLayouts();
  onTopicsChanged();
}

function showLayout(name) {
  layout = layoutsDoc.layouts.find((l) => l.name === name) || layoutsDoc.layouts[0];
  store.set("layout", layout.name);
  for (const inst of instances.values()) if (inst.api && inst.api.destroy) inst.api.destroy();
  instances.clear();
  // removeAll va chiamato fuori da batchUpdate: dentro, gridstack non
  // toglie gli elementi dal DOM e i frame del layout precedente restano
  grid.removeAll(true);
  grid.el.querySelectorAll(".grid-stack-item").forEach((n) => n.remove());
  grid.batchUpdate();
  for (const w of layout.widgets) addFrameToGrid(w, false);
  grid.batchUpdate(false);
  renderLayoutSelect();
  onTopicsChanged();
  render();
}

// --- impostazioni di un frame ---

function openSettings(id) {
  const inst = instances.get(id);
  if (!inst || !inst.def) return;
  const current = frameSettings(inst.def, inst.w);
  $("settings-title").textContent = inst.def.title;
  const fields = $("settings-fields");
  fields.replaceChildren();
  const inputs = {};
  for (const s of inst.def.settings || []) {
    const label = el("label", "", s.label);
    let input;
    if (s.type === "select") {
      input = el("select");
      for (const [value, text] of s.options) {
        const o = el("option", "", text);
        o.value = value;
        input.append(o);
      }
    } else {
      input = el("input");
      input.type = "number";
      if (s.min !== undefined) input.min = s.min;
      if (s.max !== undefined) input.max = s.max;
    }
    input.value = current[s.key];
    inputs[s.key] = { input, spec: s };
    label.append(input);
    fields.append(label);
  }
  ui.dialog.onclose = () => {
    if (ui.dialog.returnValue !== "ok") return;
    const next = {};
    for (const [key, { input, spec }] of Object.entries(inputs)) {
      let v = input.value;
      if (spec.type === "number") {
        v = Number(v);
        if (!Number.isFinite(v)) v = inst.def.defaults[key];
        if (spec.min !== undefined) v = Math.max(spec.min, v);
        if (spec.max !== undefined) v = Math.min(spec.max, v);
      }
      next[key] = v;
    }
    inst.w.settings = next;
    mountWidget(inst);
    saveLayouts();
    render();
  };
  ui.dialog.showModal();
}

// --- modalità modifica ---

let editing = false;

function setEditing(on) {
  editing = on;
  document.body.classList.toggle("editing", on);
  ui.editBar.hidden = !on;
  ui.editToggle.setAttribute("aria-pressed", String(on));
  grid.setStatic(!on);
}

function renderWidgetAdd() {
  ui.widgetAdd.replaceChildren(el("option", "", "+ Aggiungi frame…"));
  ui.widgetAdd.firstChild.value = "";
  for (const def of widgets.values()) {
    const o = el("option", "", def.title);
    o.value = def.type;
    ui.widgetAdd.append(o);
  }
}

ui.editToggle.addEventListener("click", () => setEditing(!editing));
$("edit-done").addEventListener("click", () => setEditing(false));

ui.layoutSelect.addEventListener("change", () => showLayout(ui.layoutSelect.value));

ui.widgetAdd.addEventListener("change", () => {
  const def = widgets.get(ui.widgetAdd.value);
  ui.widgetAdd.value = "";
  if (!def) return;
  const w = { id: nextWidgetId(), type: def.type, w: def.size.w, h: def.size.h, settings: {} };
  layout.widgets.push(w);
  addFrameToGrid(w, true);
  saveLayouts();
  onTopicsChanged();
  render();
});

function askName(message, initial) {
  const name = (prompt(message, initial) || "").trim();
  if (!name) return null;
  if (layoutsDoc.layouts.some((l) => l.name === name)) {
    alert(`Esiste già un layout chiamato "${name}".`);
    return null;
  }
  return name;
}

$("layout-new").addEventListener("click", () => {
  const name = askName("Nome del nuovo layout (parte come copia di quello attuale):", "");
  if (!name) return;
  const copy = JSON.parse(JSON.stringify(layout));
  copy.name = name;
  for (const w of copy.widgets) w.id = nextWidgetId() + "_" + Math.random().toString(36).slice(2, 6);
  layoutsDoc.layouts.push(copy);
  saveLayouts();
  showLayout(name);
});

$("layout-rename").addEventListener("click", () => {
  const name = askName("Nuovo nome del layout:", layout.name);
  if (!name) return;
  layout.name = name;
  store.set("layout", name);
  saveLayouts();
  renderLayoutSelect();
});

$("layout-delete").addEventListener("click", () => {
  if (layoutsDoc.layouts.length <= 1) {
    alert("Non puoi eliminare l'unico layout.");
    return;
  }
  if (!confirm(`Eliminare il layout "${layout.name}"?`)) return;
  layoutsDoc.layouts = layoutsDoc.layouts.filter((l) => l !== layout);
  saveLayouts();
  showLayout(layoutsDoc.layouts[0].name);
});

// --- fight mostrato ---

let lastState = null;
let selected = "live"; // "live" oppure l'id di un fight dello storico
const fightCache = new Map(); // id → riepilogo completo (i fight conclusi non cambiano)

function shownFight() {
  if (!lastState) return null;
  if (selected === "live") return lastState.fight;
  return fightCache.get(selected) || null;
}

async function selectFight(value) {
  selected = value;
  if (value !== "live" && !fightCache.has(value)) {
    try {
      const res = await fetch(`api/fights/${encodeURIComponent(value)}`);
      if (res.ok) fightCache.set(value, await res.json());
    } catch {
      /* ignorato: si riprova alla prossima selezione */
    }
  }
  render();
}

ui.fightSelect.addEventListener("change", () => selectFight(ui.fightSelect.value));

function renderFightSelect(state) {
  const ids = ["live", ...state.history.map((f) => String(f.id))].join(",");
  if (ui.fightSelect.dataset.ids === ids) return;
  ui.fightSelect.dataset.ids = ids;
  const live = el("option", "", "Corrente");
  live.value = "live";
  ui.fightSelect.replaceChildren(
    live,
    ...state.history.map((f) => {
      const o = el("option", "", `#${f.id} ${f.label} · ${duration(f.durationMs)} · ${compact(f.groupDps)}`);
      o.value = String(f.id);
      return o;
    }),
  );
  ui.fightSelect.value = selected;
  if (ui.fightSelect.value !== selected) {
    selected = "live";
    ui.fightSelect.value = "live";
  }
}

// --- barra di stato ---

let connectionWarning = "";
function showWarning(text) {
  ui.warning.textContent = text;
  ui.warning.hidden = !text;
}

function renderStatus(state, fight) {
  ui.dot.classList.toggle("active", !!fight && fight.active);
  ui.label.textContent = fight ? fight.label : "Nessun combattimento";
  ui.time.textContent = fight ? duration(fight.durationMs) : "";

  const log = state.log;
  let warn = connectionWarning;
  if (!warn && !log.found) warn = `Log non trovato: ${log.path || "?"}. Hai attivato /encounterlog?`;
  else if (!warn && !log.replay && log.caughtUp && log.idleMs > 120000) {
    warn = "Il log non cresce da più di 2 minuti. Hai attivato /encounterlog?";
  }
  showWarning(warn);

  const parts = [];
  if (log.zone) parts.push(log.zone);
  if (log.replay) parts.push("replay");
  else if (!log.caughtUp && log.found) parts.push("lettura iniziale…");
  else if (log.lagMs) parts.push(`ritardo ${(log.lagMs / 1000).toFixed(1)} s`);
  if (log.parseErrors) parts.push(`${log.parseErrors} righe non lette`);
  parts.push(`v${state.version}`);
  ui.logbar.textContent = parts.join(" · ");
}

function render() {
  if (!lastState) return;
  renderFightSelect(lastState);
  const fight = shownFight();
  renderStatus(lastState, fight);
  for (const inst of instances.values()) {
    if (inst.api) inst.api.update(fight, lastState);
  }
}

// --- stream ---

let source = null;
let streamTopics = "";

function currentTopics() {
  const t = new Set();
  for (const inst of instances.values()) for (const topic of (inst.def && inst.def.topics) || []) t.add(topic);
  return [...t].sort().join(",");
}

function onTopicsChanged() {
  const topics = currentTopics();
  if (source && topics === streamTopics) return;
  streamTopics = topics;
  if (source) source.close();
  // senza frame si chiede solo lo stato ("none" non è un topic reale)
  source = new EventSource(`api/stream?topics=${encodeURIComponent(topics || "none")}`);
  source.addEventListener("state", (e) => {
    lastState = JSON.parse(e.data);
    connectionWarning = "";
    render();
  });
  source.onerror = () => {
    connectionWarning = "Connessione al programma persa, riprovo…";
    showWarning(connectionWarning);
  };
}

// --- avvio ---

async function main() {
  grid = GridStack.init(
    {
      column: 12,
      cellHeight: 28,
      margin: 4,
      float: false,
      staticGrid: true,
      draggable: { handle: ".frame-head" },
      resizable: { handles: "se" },
    },
    $("grid"),
  );
  grid.on("change", (_event, items) => {
    for (const n of items || []) {
      const w = layout.widgets.find((x) => x.id === n.id);
      if (w) Object.assign(w, { x: n.x, y: n.y, w: n.w, h: n.h });
    }
    saveLayouts();
  });
  renderWidgetAdd();
  await loadLayouts();
  showLayout(pickLayoutName());
}

main();
