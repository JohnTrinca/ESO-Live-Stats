"use strict";

// Frame "Sinergie e resurrezioni": sinergie usate da ogni giocatore (o per
// sinergia) e resurrezioni completate nel fight.
ESOMeter.registerWidget({
  type: "synergies",
  title: "Sinergie e resurrezioni",
  topics: ["synergies"],
  size: { w: 6, h: 9 },
  defaults: { view: "players", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "view",
      label: "Mostra",
      type: "select",
      options: [
        ["players", "Per giocatore"],
        ["synergies", "Per sinergia"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 30 },
    ESOMeter.scaleSetting,
  ],

  create(body, settings) {
    const { el, barRow, duration } = ESOMeter;
    const list = el("ol", "bars synergies");
    const empty = el("div", "muted empty", "Nessuna sinergia");
    const rezHead = el("div", "frame-total muted");
    const rez = el("ol", "rez");
    body.append(list, empty, rezHead, rez);
    body.style.fontSize = `${settings.scale}em`;

    return {
      update(fight) {
        const players = (fight && fight.players) || [];
        let rows;
        if (settings.view === "synergies") {
          const by = new Map();
          for (const p of players) {
            for (const s of p.synergies || []) {
              const r = by.get(s.name) || { name: s.name, count: 0, who: [] };
              r.count += s.count;
              r.who.push(`${p.name}: ${s.count}`);
              by.set(s.name, r);
            }
          }
          rows = [...by.values()].map((r) => ({ name: r.name, count: r.count, title: r.who.join("\n"), local: false }));
        } else {
          rows = players.map((p) => ({
            name: p.name,
            count: (p.synergies || []).reduce((s, x) => s + x.count, 0),
            title: (p.synergies || []).map((s) => `${s.name}: ${s.count}`).join("\n"),
            local: p.isLocal,
          }));
        }
        rows = rows.filter((r) => r.count > 0).sort((a, b) => b.count - a.count).slice(0, settings.maxRows);
        empty.hidden = rows.length > 0;
        const top = Math.max(1, ...rows.map((r) => r.count));
        list.replaceChildren(
          ...rows.map((r) => barRow(r.count / top, r.local ? "local" : "", [["name", r.name], ["value", String(r.count)]], r.title)),
        );

        const rs = (fight && fight.resurrections) || [];
        rezHead.textContent = rs.length ? `Resurrezioni: ${rs.length}` : "";
        rez.replaceChildren(
          ...rs.map((r) => {
            const li = el("li");
            li.append(
              el("span", "at muted", duration(r.offsetMs)),
              el("span", "", `${r.by} → ${r.target || "?"}`),
              el("span", "muted", r.soulGem ? " · pietra dell'anima" : ""),
            );
            return li;
          }),
        );
      },
    };
  },
});
