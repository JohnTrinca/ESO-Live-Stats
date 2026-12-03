"use strict";

// Frame "Ultimate del gruppo": punti ultimate di ogni membro, presi dallo
// stato unità del log. È sempre lo stato attuale, anche quando si guarda un
// fight passato, e arriva con il ritardo del log.
ESOMeter.registerWidget({
  type: "ultimates",
  title: "Ultimate del gruppo",
  topics: ["ultimates"],
  size: { w: 6, h: 9 },
  defaults: { sort: "ult", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "sort",
      label: "Ordine",
      type: "select",
      options: [
        ["ult", "Ultimate più alta prima"],
        ["party", "Posizione nel gruppo"],
        ["name", "Nome"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 12 },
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
    const { el, barRow, duration } = ESOMeter;
    const list = el("ol", "bars ult");
    const empty = el("div", "muted empty", "Nessun dato del gruppo");
    body.append(list, empty);
    body.style.fontSize = `${settings.scale}em`;

    const order = {
      ult: (a, b) => b.ultimate - a.ultimate || a.partyIndex - b.partyIndex,
      party: (a, b) => a.partyIndex - b.partyIndex,
      name: (a, b) => a.name.localeCompare(b.name),
    };

    return {
      update(_fight, state) {
        const ults = ((state && state.ultimates) || [])
          .slice()
          .sort(order[settings.sort] || order.ult)
          .slice(0, settings.maxRows);
        empty.hidden = ults.length > 0;
        list.replaceChildren(
          ...ults.map((u) => {
            const cls = [
              u.isLocal ? "local" : "",
              u.percent >= 1 ? "full" : "",
              u.ageMs > 60000 ? "stale" : "",
            ].join(" ").trim();
            let title = u.account;
            if (u.lastUsedAgoMs >= 0) {
              title += ` — ultima ultimate${u.lastUsed ? ` (${u.lastUsed})` : ""} ${duration(u.lastUsedAgoMs)} fa`;
            }
            if (u.ageMs > 60000) title += ` — dato vecchio di ${duration(u.ageMs)}`;
            return barRow(u.percent, cls, [
              ["name", u.name],
              ["pct", `${Math.round(u.percent * 100)}%`],
              ["value", String(u.ultimate)],
            ], title);
          }),
        );
      },
    };
  },
});
