"use strict";

// Frame "Vita nemici": barre di vita di boss ed élite del fight.
// La vita si aggiorna a ogni evento del log, quindi con il suo ritardo.
ESOMeter.registerWidget({
  type: "enemies",
  title: "Vita nemici",
  topics: ["enemies"],
  size: { w: 12, h: 5 },
  defaults: { filter: "elite", maxRows: 4, scale: "1" },
  settings: [
    {
      key: "filter",
      label: "Mostra",
      type: "select",
      options: [
        ["boss", "Solo boss"],
        ["elite", "Boss ed élite (vita ≥ 1M)"],
        ["all", "Tutti i nemici"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 20 },
    {
      key: "scale",
      label: "Dimensione testo",
      type: "select",
      options: [
        ["0.85", "Piccola"],
        ["1", "Normale"],
        ["1.2", "Grande"],
        ["1.5", "Molto grande"],
      ],
    },
  ],

  create(body, settings) {
    const { el, compact } = ESOMeter;
    const list = el("ol", "bars hp");
    const empty = el("div", "muted empty", "Nessun nemico");
    body.append(list, empty);
    body.style.fontSize = `${settings.scale}em`;

    const keep = (e) => {
      if (settings.filter === "boss") return e.isBoss;
      if (settings.filter === "elite") return e.isBoss || e.maxHealth >= 1e6;
      return true;
    };

    return {
      update(fight) {
        const enemies = (fight && fight.enemies ? fight.enemies : []).filter(keep).slice(0, settings.maxRows);
        empty.hidden = enemies.length > 0;
        list.replaceChildren(
          ...enemies.map((e) => {
            const frac = e.maxHealth > 0 ? e.health / e.maxHealth : 0;
            const li = el("li", [e.isBoss ? "boss" : "", e.dead ? "dead" : ""].join(" ").trim());
            const bar = el("span", "bar");
            bar.style.width = `${frac * 100}%`;
            li.append(bar);
            if (e.shield > 0 && e.maxHealth > 0) {
              const sh = el("span", "shield");
              sh.style.left = `${frac * 100}%`;
              sh.style.width = `${Math.min(1 - frac, e.shield / e.maxHealth) * 100}%`;
              li.append(sh);
            }
            li.append(
              el("span", "name", e.name),
              el("span", "pct", e.dead ? "morto" : `${(frac * 100).toFixed(1)}%`),
              el("span", "value", compact(e.health)),
            );
            li.title = `${e.health.toLocaleString("it-IT")} / ${e.maxHealth.toLocaleString("it-IT")}` +
              (e.shield ? ` (+${e.shield.toLocaleString("it-IT")} scudo)` : "");
            return li;
          }),
        );
      },
    };
  },
});
