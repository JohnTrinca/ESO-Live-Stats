"use strict";

// Frame "Danno subito": danno ricevuto dai nemici, per giocatore o per
// abilità nemica. Il danno assorbito dagli scudi non dice da quale attacco
// venga, quindi è raggruppato a parte.
ESOMeter.registerWidget({
  type: "taken",
  title: "Danno subito",
  topics: ["taken"],
  size: { w: 6, h: 9 },
  defaults: { view: "players", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "view",
      label: "Mostra",
      type: "select",
      options: [
        ["players", "Per giocatore (DTPS)"],
        ["abilities", "Per abilità nemica"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 30 },
    ESOMeter.scaleSetting,
  ],

  create(body, settings) {
    const { el, compact, barRow } = ESOMeter;
    const total = el("div", "frame-total muted");
    const list = el("ol", "bars taken");
    body.append(total, list);
    body.style.fontSize = `${settings.scale}em`;

    return {
      update(fight) {
        if (!fight || !fight.players) {
          total.textContent = "";
          list.replaceChildren();
          return;
        }
        const dtps = fight.durationMs > 0 ? (fight.taken * 1000) / fight.durationMs : 0;
        total.textContent = `${compact(fight.taken)} · ${compact(dtps)} DTPS`;

        if (settings.view === "abilities") {
          const rows = (fight.takenBy || []).slice(0, settings.maxRows);
          const top = Math.max(1, ...rows.map((r) => r.amount));
          list.replaceChildren(
            ...rows.map((r) =>
              barRow(
                r.amount / top,
                r.ability === "Assorbito dagli scudi" ? "absorbed" : "",
                [
                  ["name", `${r.ability} · ${r.source}`],
                  ["pct", `${(r.share * 100).toFixed(1)}%`],
                  ["value", compact(r.amount)],
                ],
                `${r.hits} colpi su ${r.players} giocatori`,
              ),
            ),
          );
          return;
        }

        const players = fight.players
          .filter((p) => p.taken > 0)
          .sort((a, b) => b.taken - a.taken)
          .slice(0, settings.maxRows);
        const top = Math.max(1, ...players.map((p) => p.taken));
        list.replaceChildren(
          ...players.map((p) =>
            barRow(
              p.taken / top,
              p.isLocal ? "local" : "",
              [
                ["name", p.name],
                ["pct", compact(p.taken)],
                ["value", compact(p.dtps)],
              ],
              `${p.account} — ${p.taken.toLocaleString("it-IT")} subiti`,
            ),
          ),
        );
      },
    };
  },
});
