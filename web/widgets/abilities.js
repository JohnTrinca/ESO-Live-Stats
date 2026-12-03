"use strict";

// Frame "Dettaglio abilità": danno per abilità di un giocatore (stile
// Combat Metrics). Il giocatore si sceglie dal menu nel frame; di base è
// quello locale.
ESOMeter.registerWidget({
  type: "abilities",
  title: "Dettaglio abilità",
  topics: ["abilities"],
  size: { w: 6, h: 12 },
  defaults: { maxRows: 15, scale: "1" },
  settings: [
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 40 },
    ESOMeter.scaleSetting,
  ],

  create(body, settings) {
    const { el, compact, barRow } = ESOMeter;
    const pick = el("select", "player-pick");
    pick.title = "Giocatore";
    const total = el("div", "frame-total muted");
    const list = el("ol", "bars");
    const empty = el("div", "muted empty", "Nessun danno");
    body.append(pick, total, list, empty);
    body.style.fontSize = `${settings.scale}em`;

    let chosen = ""; // nome scelto nel menu; vuoto = giocatore locale
    let last = null;
    pick.addEventListener("change", () => {
      chosen = pick.value;
      render(last);
    });

    function render(fight) {
      const players = ((fight && fight.players) || []).filter((p) => p.damage > 0);
      const names = players.map((p) => p.name).sort((a, b) => a.localeCompare(b)); // ordine stabile
      const current = [...pick.options].map((o) => o.value);
      if (current.join("\n") !== names.join("\n")) {
        pick.replaceChildren(
          ...names.map((n) => {
            const o = el("option", "", n);
            o.value = n;
            return o;
          }),
        );
      }
      const p = players.find((x) => x.name === chosen) || players.find((x) => x.isLocal) || players[0];
      empty.hidden = !!p;
      if (!p) {
        total.textContent = "";
        list.replaceChildren();
        return;
      }
      pick.value = p.name;
      total.textContent = `${compact(p.damage)} · ${compact(p.dps)} DPS`;
      const rows = (p.abilities || []).slice(0, settings.maxRows);
      const top = Math.max(1, ...rows.map((a) => a.damage));
      list.replaceChildren(
        ...rows.map((a) =>
          barRow(
            a.damage / top,
            p.isLocal ? "local" : "",
            [
              ["name", a.name],
              ["pct", `${(a.share * 100).toFixed(1)}%`],
              ["value", compact(a.dps)],
            ],
            `${a.damage.toLocaleString("it-IT")} danni · ${a.hits} colpi · critici ${(a.critRate * 100).toFixed(0)}%`,
          ),
        ),
      );
    }

    return {
      update(fight) {
        last = fight;
        render(fight);
      },
    };
  },
});
