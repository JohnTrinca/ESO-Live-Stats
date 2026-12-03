"use strict";

// Frame "Healing alleati": cure effettive e scudi (danno assorbito
// attribuito a chi ha lanciato lo scudo), in barre separate per colore.
ESOMeter.registerWidget({
  type: "heal",
  title: "Healing alleati",
  topics: ["heal"],
  size: { w: 12, h: 9 },
  defaults: { metric: "total", maxRows: 6, overheal: "yes", scale: "1" },
  settings: [
    {
      key: "metric",
      label: "Valore",
      type: "select",
      options: [
        ["total", "Cure + scudi"],
        ["heal", "Solo cure"],
        ["shield", "Solo scudi"],
      ],
    },
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 24 },
    {
      key: "overheal",
      label: "Mostra overheal",
      type: "select",
      options: [
        ["yes", "Sì"],
        ["no", "No"],
      ],
    },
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
    const total = el("div", "frame-total muted");
    const list = el("ol", "bars heal");
    body.append(total, list);
    body.style.fontSize = `${settings.scale}em`;

    const parts = (p) => ({
      heal: settings.metric === "shield" ? 0 : p.healing,
      shield: settings.metric === "heal" ? 0 : p.shielding,
    });

    return {
      update(fight) {
        if (!fight || !fight.players) {
          total.textContent = "";
          list.replaceChildren();
          return;
        }
        const perSec = (v) => (fight.durationMs > 0 ? (v * 1000) / fight.durationMs : 0);
        const rows = fight.players
          .map((p) => ({ p, ...parts(p) }))
          .map((r) => ({ ...r, sum: r.heal + r.shield }))
          .filter((r) => r.sum > 0)
          .sort((a, b) => b.sum - a.sum)
          .slice(0, settings.maxRows);
        const groupSum = fight.players.reduce((s, p) => {
          const x = parts(p);
          return s + x.heal + x.shield;
        }, 0);
        total.textContent = `${compact(perSec(groupSum))} HPS`;
        const top = Math.max(1, ...rows.map((r) => r.sum));

        list.replaceChildren(
          ...rows.map(({ p, heal, shield, sum }) => {
            const li = el("li", p.isLocal ? "local" : "");
            const hb = el("span", "bar");
            hb.style.width = `${(100 * heal) / top}%`;
            const sb = el("span", "bar shield-bar");
            sb.style.left = `${(100 * heal) / top}%`;
            sb.style.width = `${(100 * shield) / top}%`;
            li.append(hb, sb, el("span", "name", p.name));
            const overhealPct = p.healing + p.overheal > 0 ? (100 * p.overheal) / (p.healing + p.overheal) : 0;
            if (settings.overheal === "yes" && settings.metric !== "shield") {
              li.append(el("span", "pct", `OH ${overhealPct.toFixed(0)}%`));
            }
            li.append(el("span", "value", compact(perSec(sum))));
            li.title =
              `Cure ${compact(p.healing)} (${compact(p.hps)}/s) · ` +
              `scudi ${compact(p.shielding)} (${compact(p.sps)}/s) · ` +
              `overheal ${compact(p.overheal)} (${overhealPct.toFixed(1)}%)`;
            return li;
          }),
        );
      },
    };
  },
});
