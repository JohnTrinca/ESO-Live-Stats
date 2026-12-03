"use strict";

// Frame "Buff di gruppo": copertura media dei buff principali sui membri
// del fight, oppure sul solo giocatore locale.
(() => {
  const OFFENSIVE = [
    "Major Courage", "Minor Courage", "Major Force", "Minor Force",
    "Major Slayer", "Minor Slayer", "Major Berserk", "Minor Berserk",
    "Powerful Assault", "Empower", "Aggressive Horn",
    "Major Brutality", "Minor Brutality", "Major Sorcery", "Minor Sorcery",
    "Major Savagery", "Minor Savagery", "Major Prophecy", "Minor Prophecy",
    "Major Heroism", "Minor Heroism",
  ];
  const DEFENSIVE = [
    "Major Resolve", "Minor Resolve", "Major Protection", "Minor Protection",
    "Major Evasion", "Minor Evasion", "Minor Toughness", "Minor Aegis",
    "Major Vitality", "Minor Vitality", "Major Mending", "Minor Mending",
    "Major Fortitude", "Minor Fortitude", "Major Endurance", "Minor Endurance",
    "Major Intellect", "Minor Intellect", "Major Expedition", "Minor Expedition",
  ];
  const ORDER = new Map([...OFFENSIVE, ...DEFENSIVE].map((n, i) => [n, i]));

  ESOMeter.registerWidget({
    type: "buffs",
    title: "Buff di gruppo",
    topics: ["buffs"],
    size: { w: 6, h: 9 },
    defaults: { group: "offensive", who: "group", maxRows: 14, scale: "1" },
    settings: [
      {
        key: "group",
        label: "Buff",
        type: "select",
        options: [
          ["offensive", "Offensivi"],
          ["defensive", "Difensivi e risorse"],
          ["all", "Tutti"],
        ],
      },
      {
        key: "who",
        label: "Su chi",
        type: "select",
        options: [
          ["group", "Media del gruppo"],
          ["local", "Solo il mio personaggio"],
        ],
      },
      { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 40 },
      ESOMeter.scaleSetting,
    ],

    create(body, settings) {
      const { el, barRow } = ESOMeter;
      const list = el("ol", "bars buffs");
      const empty = el("div", "muted empty", "Nessun buff");
      body.append(list, empty);
      body.style.fontSize = `${settings.scale}em`;

      const wanted =
        settings.group === "offensive" ? new Set(OFFENSIVE)
        : settings.group === "defensive" ? new Set(DEFENSIVE)
        : null;
      const rank = (n) => (ORDER.has(n) ? ORDER.get(n) : 999);

      return {
        update(fight) {
          const rows = ((fight && fight.buffs) || [])
            .filter((b) => !wanted || wanted.has(b.name))
            .map((b) => {
              if (settings.who !== "local") return { ...b, value: b.uptime };
              const me = b.players.find((p) => p.isLocal);
              return { ...b, value: me ? me.uptime : 0 };
            })
            .filter((b) => b.value > 0)
            .sort((a, b) => rank(a.name) - rank(b.name))
            .slice(0, settings.maxRows);
          empty.hidden = rows.length > 0;
          list.replaceChildren(
            ...rows.map((b) =>
              barRow(
                b.value,
                "",
                [
                  ["name", b.name],
                  ["value", `${Math.round(b.value * 100)}%`],
                ],
                b.players
                  .slice()
                  .sort((x, y) => y.uptime - x.uptime)
                  .map((p) => `${p.name}: ${Math.round(p.uptime * 100)}%`)
                  .join("\n"),
              ),
            ),
          );
        },
      };
    },
  });
})();
