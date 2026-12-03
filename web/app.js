"use strict";

// Prima versione del frontend: barra di stato + frame "Danno alleati".
// TODO(M4): registro dei widget, griglia gridstack, layout salvati.

const $ = (id) => document.getElementById(id);

const ui = {
  dot: $("fight-dot"),
  label: $("fight-label"),
  time: $("fight-time"),
  select: $("fight-select"),
  warning: $("warning"),
  total: $("group-total"),
  list: $("damage-list"),
  logbar: $("logbar"),
};

let lastState = null;
let selected = "live"; // "live" oppure l'id di un fight dello storico

// --- formattazione ---

function compact(n) {
  if (n >= 1e9) return (n / 1e9).toFixed(2) + "B";
  if (n >= 1e6) return (n / 1e6).toFixed(2) + "M";
  if (n >= 1e4) return (n / 1e3).toFixed(1) + "k";
  return Math.round(n).toLocaleString("it-IT");
}

function duration(ms) {
  const s = Math.floor(ms / 1000);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

// --- rendering ---

function shownFight(state) {
  if (selected === "live") return state.fight;
  return state.history.find((f) => String(f.id) === selected) || state.fight;
}

function renderSelect(state) {
  const want = ["live", ...state.history.map((f) => String(f.id))].join(",");
  if (ui.select.dataset.ids === want) return;
  ui.select.dataset.ids = want;
  ui.select.replaceChildren(el("option", "", "Corrente"));
  ui.select.firstChild.value = "live";
  for (const f of state.history) {
    const o = el("option", "", `#${f.id} ${f.label} (${duration(f.durationMs)})`);
    o.value = String(f.id);
    ui.select.append(o);
  }
  ui.select.value = selected;
  if (ui.select.value !== selected) selected = ui.select.value = "live";
}

function renderStatus(state, fight) {
  ui.dot.classList.toggle("active", !!fight && fight.active);
  ui.label.textContent = fight ? fight.label : "Nessun combattimento";
  ui.time.textContent = fight ? duration(fight.durationMs) : "";

  const log = state.log;
  let warn = "";
  if (!log.found) warn = `Log non trovato: ${log.path || "?"}. Hai attivato /encounterlog?`;
  else if (log.caughtUp && log.idleMs > 120000) warn = "Il log non cresce da più di 2 minuti. Hai attivato /encounterlog?";
  ui.warning.textContent = warn;
  ui.warning.hidden = !warn;

  const parts = [];
  if (log.zone) parts.push(log.zone);
  if (log.replay) parts.push("replay");
  else if (!log.caughtUp && log.found) parts.push("lettura iniziale…");
  else if (log.lagMs) parts.push(`ritardo ${(log.lagMs / 1000).toFixed(1)} s`);
  if (log.parseErrors) parts.push(`${log.parseErrors} righe non lette`);
  parts.push(`v${state.version}`);
  ui.logbar.textContent = parts.join(" · ");
}

function renderDamage(fight) {
  if (!fight || !fight.players) {
    ui.total.textContent = "";
    ui.list.replaceChildren();
    return;
  }
  ui.total.textContent = `${compact(fight.groupDps)} DPS · ${compact(fight.groupDamage)}`;
  const top = Math.max(1, ...fight.players.map((p) => p.damage));
  const rows = fight.players.map((p) => {
    const li = el("li", p.isLocal ? "local" : "");
    const bar = el("span", "bar");
    bar.style.width = `${(100 * p.damage) / top}%`;
    const name = el("span", "name", p.name);
    name.title = p.account;
    li.append(bar, name, el("span", "pct", `${(p.share * 100).toFixed(1)}%`), el("span", "value", compact(p.dps)));
    return li;
  });
  ui.list.replaceChildren(...rows);
}

function render() {
  if (!lastState) return;
  renderSelect(lastState);
  const fight = shownFight(lastState);
  renderStatus(lastState, fight);
  renderDamage(fight);
}

ui.select.addEventListener("change", () => {
  selected = ui.select.value;
  render();
});

// --- dati ---

function connect() {
  const es = new EventSource("api/stream");
  es.addEventListener("state", (e) => {
    lastState = JSON.parse(e.data);
    render();
  });
  es.onerror = () => {
    ui.warning.textContent = "Connessione al programma persa, riprovo…";
    ui.warning.hidden = false;
  };
}

connect();
