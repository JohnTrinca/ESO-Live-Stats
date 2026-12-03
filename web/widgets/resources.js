"use strict";

// Frame "Risorse alleati": vita, magicka e stamina attuali di ogni membro,
// dallo stato unità del log (con il suo ritardo). Utile agli healer per
// vedere chi è basso o a secco.
ESOMeter.registerWidget({
  type: "resources",
  title: "Risorse alleati",
  topics: ["resources"],
  size: { w: 6, h: 9 },
  defaults: { sort: "party", maxRows: 12, scale: "1" },
  settings: [
    {
      key: "sort",
      label: "Ordine",
      type: "select",
      options: [
        ["party", "Posizione nel gruppo"],
        ["health", "Vita più bassa prima"],
        ["resource", "Risorsa più bassa prima"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 12 },
    ESOMeter.scaleSetting,
  ],

  create(body, settings) {
    const { el, duration } = ESOMeter;
    const list = el("ol", "resources");
    const empty = el("div", "muted empty", "Nessun dato del gruppo");
    body.append(list, empty);
    body.style.fontSize = `${settings.scale}em`;

    const frac = (v, m) => (m > 0 ? Math.max(0, Math.min(1, v / m)) : 0);
    const low = (m) => Math.min(frac(m.magicka, m.maxMagicka), frac(m.stamina, m.maxStamina));
    const order = {
      party: (a, b) => a.partyIndex - b.partyIndex,
      health: (a, b) => frac(a.health, a.maxHealth) - frac(b.health, b.maxHealth),
      resource: (a, b) => low(a) - low(b),
    };

    const meter = (cls, v, m) => {
      const track = el("span", `res ${cls}`);
      const fill = el("span", "fill");
      fill.style.width = `${frac(v, m) * 100}%`;
      track.append(fill);
      track.title = `${v.toLocaleString("it-IT")} / ${m.toLocaleString("it-IT")}`;
      return track;
    };

    return {
      update(_fight, state) {
        const members = ((state && state.group) || [])
          .slice()
          .sort(order[settings.sort] || order.party)
          .slice(0, settings.maxRows);
        empty.hidden = members.length > 0;
        list.replaceChildren(
          ...members.map((m) => {
            const cls = [m.isLocal ? "local" : "", m.ageMs > 60000 ? "stale" : "", m.health <= 0 ? "dead" : ""];
            const li = el("li", cls.join(" ").trim());
            const name = el("span", "name", m.name);
            name.title = m.account + (m.ageMs > 60000 ? ` — dato vecchio di ${duration(m.ageMs)}` : "");
            li.append(
              name,
              meter("hp", m.health, m.maxHealth),
              meter("mag", m.magicka, m.maxMagicka),
              meter("stam", m.stamina, m.maxStamina),
            );
            return li;
          }),
        );
      },
    };
  },
});
