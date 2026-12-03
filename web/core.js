"use strict";

// Nucleo condiviso: registro dei widget e funzioni di formattazione.
// Ogni file in widgets/ chiama ESOMeter.registerWidget({...}).
//
// Un widget dichiara:
//   type      identificatore stabile (salvato nei layout)
//   title     titolo mostrato nel frame
//   topics    dati che gli servono dallo stream: "damage", "heal", "enemies",
//             "deaths", "ultimates", "debuffs", "taken", "abilities",
//             "resources", "buffs", "cpm", "phases", "synergies"
//   size      dimensione iniziale nella griglia {w, h} (12 colonne)
//   defaults  impostazioni predefinite
//   settings  campi del pannello impostazioni:
//             {key, label, type: "number"|"select", min, max, options: [[valore, etichetta]]}
//   create(body, settings) → { update(fight, state), destroy?() }
window.ESOMeter = (() => {
  const widgets = new Map();

  function registerWidget(def) {
    widgets.set(def.type, def);
  }

  function compact(n) {
    const a = Math.abs(n);
    if (a >= 1e9) return (n / 1e9).toFixed(2) + "B";
    if (a >= 1e6) return (n / 1e6).toFixed(2) + "M";
    if (a >= 1e4) return (n / 1e3).toFixed(1) + "k";
    return Math.round(n).toLocaleString("it-IT");
  }

  function duration(ms) {
    const s = Math.max(0, Math.floor(ms / 1000));
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
  }

  function el(tag, cls, text) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  // barRow crea una riga con barra di sfondo: parts = [[classe, testo], ...]
  function barRow(fraction, cls, parts, title) {
    const li = el("li", cls);
    const bar = el("span", "bar");
    bar.style.width = `${Math.max(0, Math.min(1, fraction)) * 100}%`;
    li.append(bar);
    for (const [c, text] of parts) li.append(el("span", c, text));
    if (title) li.title = title;
    return li;
  }

  // impostazione comune della dimensione del testo
  const scaleSetting = {
    key: "scale",
    label: "Dimensione testo",
    type: "select",
    options: [
      ["0.85", "Piccola"],
      ["1", "Normale"],
      ["1.2", "Grande"],
      ["1.5", "Molto grande"],
    ],
  };

  return { widgets, registerWidget, compact, duration, el, barRow, scaleSetting };
})();
