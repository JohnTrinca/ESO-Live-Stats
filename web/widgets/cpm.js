"use strict";

// Frame "CPM": azioni al minuto per giocatore (skill + attacchi leggeri) e
// rapporto di weaving (attacchi leggeri per skill), dai BEGIN_CAST del log.
// Non contano sinergie, pozioni, schivate, bash e cambio arma.
ESOMeter.registerWidget({
  type: "cpm",
  title: "CPM",
  topics: ["cpm"],
  size: { w: 6, h: 9 },
  defaults: { sort: "cpm", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "sort",
      label: "Ordine",
      type: "select",
      options: [
        ["cpm", "CPM più alto prima"],
        ["weave", "Weaving più alto prima"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 12 },
    ESOMeter.scaleSetting,
  ],

  create(body, settings) {
    const { el, barRow } = ESOMeter;
    const head = el("div", "frame-total muted", "CPM · attacchi leggeri per skill");
    const list = el("ol", "bars cpm");
    body.append(head, list);
    body.style.fontSize = `${settings.scale}em`;

    return {
      update(fight) {
        const players = ((fight && fight.players) || [])
          .filter((p) => p.skills + p.lightAttacks > 0)
          .sort(settings.sort === "weave" ? (a, b) => b.weave - a.weave : (a, b) => b.cpm - a.cpm)
          .slice(0, settings.maxRows);
        const top = Math.max(1, ...players.map((p) => p.cpm));
        list.replaceChildren(
          ...players.map((p) =>
            barRow(
              p.cpm / top,
              p.isLocal ? "local" : "",
              [
                ["name", p.name],
                ["pct", p.weave.toFixed(2)],
                ["value", p.cpm.toFixed(1)],
              ],
              `${p.skills} skill · ${p.lightAttacks} attacchi leggeri · ${p.heavyAttacks} pesanti`,
            ),
          ),
        );
      },
    };
  },
});
