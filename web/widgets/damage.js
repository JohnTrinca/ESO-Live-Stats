"use strict";

// Frame "Danno alleati": barre DPS stile Hodor.
ESOMeter.registerWidget({
  type: "damage",
  title: "Danno alleati",
  topics: ["damage"],
  size: { w: 12, h: 14 },
  defaults: { metric: "dps", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "metric",
      label: "Valore",
      type: "select",
      options: [
        ["dps", "DPS totale"],
        ["boss", "Danno sul boss (DPS)"],
        ["damage", "Danno totale"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 24 },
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
    const { el, compact, barRow } = ESOMeter;
    const total = el("div", "frame-total muted");
    const list = el("ol", "bars");
    body.append(total, list);
    body.style.fontSize = `${settings.scale}em`;

    const perSec = (fight, v) => (fight.durationMs > 0 ? (v * 1000) / fight.durationMs : 0);

    return {
      update(fight) {
        if (!fight || !fight.players) {
          total.textContent = "";
          list.replaceChildren();
          return;
        }
        const value = (p) => {
          if (settings.metric === "boss") return perSec(fight, p.bossDamage);
          if (settings.metric === "damage") return p.damage;
          return p.dps;
        };
        const groupValue =
          settings.metric === "boss" ? perSec(fight, fight.bossDamage)
          : settings.metric === "damage" ? fight.groupDamage
          : fight.groupDps;
        total.textContent = settings.metric === "damage" ? compact(groupValue) : `${compact(groupValue)} DPS`;

        const players = fight.players
          .filter((p) => p.damage > 0)
          .sort((a, b) => value(b) - value(a))
          .slice(0, settings.maxRows);
        const top = Math.max(1, ...players.map(value));
        const sum = fight.players.reduce((s, p) => s + value(p), 0) || 1;
        list.replaceChildren(
          ...players.map((p) =>
            barRow(
              value(p) / top,
              p.isLocal ? "local" : "",
              [
                ["name", p.name],
                ["pct", `${((100 * value(p)) / sum).toFixed(1)}%`],
                ["value", compact(value(p))],
              ],
              p.account,
            ),
          ),
        );
      },
    };
  },
});
