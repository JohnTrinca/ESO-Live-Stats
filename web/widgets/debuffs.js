"use strict";

// Frame "Debuff sul boss": copertura dei debuff sul bersaglio principale
// del fight (il boss con più vita, altrimenti il nemico più grosso).
(() => {
  // debuff principali, nell'ordine in cui mostrarli; alias = nome breve
  const KEY = [
    ["Major Breach"], ["Minor Breach"],
    ["Major Vulnerability"], ["Minor Vulnerability"],
    ["Major Brittle"], ["Minor Brittle"],
    ["Off Balance"], ["Crusher"],
    ["Line-Breaker", "Alkosh"], ["Touch of Z'en", "Z'en"],
    ["Way of Martial Knowledge", "Martial Knowledge"],
    ["Minor Lifesteal"], ["Minor Magickasteal"],
    ["Major Cowardice"], ["Minor Cowardice"],
    ["Major Maim"], ["Minor Maim"],
    ["Major Defile"], ["Minor Defile"],
  ];
  // mostrati anche a 0%, per vedere subito cosa manca
  const ALWAYS = new Set([
    "Major Breach", "Minor Breach", "Major Vulnerability", "Minor Vulnerability",
    "Major Brittle", "Minor Brittle", "Off Balance", "Crusher", "Line-Breaker",
  ]);
  const KEY_INDEX = new Map(KEY.map(([n], i) => [n, i]));
  const ALIAS = new Map(KEY.filter((k) => k[1]).map(([n, a]) => [n, a]));

  ESOMeter.registerWidget({
    type: "debuffs",
    title: "Debuff sul boss",
    topics: ["debuffs"],
    size: { w: 6, h: 9 },
    defaults: { show: "key", maxRows: 14, scale: "1" },
    settings: [
      {
        key: "show",
        label: "Mostra",
        type: "select",
        options: [
          ["key", "Debuff principali"],
          ["all", "Tutti i debuff del gruppo"],
        ],
      },
      { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 40 },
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
      const head = el("div", "frame-total muted");
      const list = el("ol", "bars debuffs");
      const empty = el("div", "muted empty", "Nessun boss");
      body.append(head, list, empty);
      body.style.fontSize = `${settings.scale}em`;

      return {
        update(fight) {
          const d = fight && fight.debuffs;
          empty.hidden = !!d;
          if (!d) {
            head.textContent = "";
            list.replaceChildren();
            return;
          }
          head.textContent = `${d.target} · ${duration(d.windowMs)}`;
          let rows = d.debuffs;
          if (settings.show === "key") {
            const seen = new Map(rows.map((r) => [r.name, r]));
            rows = KEY.map(([n]) => seen.get(n) || (ALWAYS.has(n) ? { name: n, uptime: 0, active: false } : null))
              .filter(Boolean);
            rows.sort((a, b) => KEY_INDEX.get(a.name) - KEY_INDEX.get(b.name));
          }
          rows = rows.slice(0, settings.maxRows);
          list.replaceChildren(
            ...rows.map((r) =>
              barRow(
                r.uptime,
                [r.active ? "active" : "", r.uptime === 0 ? "missing" : ""].join(" ").trim(),
                [
                  ["dot", r.active ? "●" : "○"],
                  ["name", ALIAS.get(r.name) || r.name],
                  ["value", `${Math.round(r.uptime * 100)}%`],
                ],
                r.name + (r.active ? " — attivo ora" : ""),
              ),
            ),
          );
        },
      };
    },
  });
})();
