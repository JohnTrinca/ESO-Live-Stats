"use strict";

// Frame "Morti": elenco delle morti del gruppo con il colpo finale.
// Un clic su una morte apre il recap: gli ultimi secondi di danni, cure e
// scudi ricevuti, per capire perché è morto.
ESOMeter.registerWidget({
  type: "deaths",
  title: "Morti",
  topics: ["deaths"],
  size: { w: 12, h: 7 },
  defaults: { maxRows: 10, scale: "1" },
  settings: [
    { key: "maxRows", label: "Righe massime", type: "number", min: 1, max: 30 },
    {
      key: "scale",
      label: "Dimensione testo",
      type: "select",
      options: [
        ["0.85", "Piccola"],
        ["1", "Normale"],
        ["1.2", "Grande"],
      ],
    },
  ],

  create(body, settings) {
    const { el, compact, duration } = ESOMeter;
    const list = el("ol", "deaths");
    const empty = el("div", "muted empty", "Nessuna morte");
    const recap = el("div", "recap");
    recap.hidden = true;
    body.append(list, empty, recap);
    body.style.fontSize = `${settings.scale}em`;

    let fightId = null;
    let openN = null;
    let lastKey = "";
    const cache = new Map(); // "fight/n" → recap

    async function showRecap(n) {
      if (openN === n) {
        openN = null;
        recap.hidden = true;
        markOpen();
        return;
      }
      openN = n;
      markOpen();
      const key = `${fightId}/${n}`;
      let d = cache.get(key);
      if (!d) {
        recap.replaceChildren(el("div", "muted", "Caricamento…"));
        recap.hidden = false;
        try {
          const res = await fetch(`api/fights/${fightId}/deaths/${n}`);
          if (!res.ok) throw new Error(res.statusText);
          d = await res.json();
          cache.set(key, d);
        } catch (err) {
          recap.replaceChildren(el("div", "muted", `Recap non disponibile: ${err.message}`));
          return;
        }
      }
      if (openN === n) renderRecap(d);
    }

    function markOpen() {
      for (const li of list.children) li.classList.toggle("open", Number(li.dataset.n) === openN);
    }

    function renderRecap(d) {
      const events = d.recap || [];
      const sum = (kind) => events.filter((r) => r.kind === kind).reduce((s, r) => s + r.amount, 0);
      const head = el("div", "recap-head", `${d.name} — ultimi 5 s prima della morte`);
      const totals = el(
        "div",
        "recap-totals muted",
        `Danni subiti ${compact(sum("damage"))} · cure ${compact(sum("heal"))} · assorbiti ${compact(sum("shield"))}`,
      );
      // le cure tutte in overheal (a vita piena) sono solo rumore
      const rows = events.filter((r) => r.kind !== "heal" || r.amount > 0).map((r) => {
        const row = el("div", `recap-row ${r.kind}`);
        const hp = r.maxHealth > 0 ? r.health / r.maxHealth : 0;
        const hpBar = el("span", "recap-hp");
        hpBar.style.setProperty("--hp", `${Math.round(hp * 100)}%`);
        hpBar.title = `Vita dopo: ${r.health.toLocaleString("it-IT")} / ${r.maxHealth.toLocaleString("it-IT")}`;
        const sign = r.kind === "damage" ? "−" : "+";
        let amount = `${sign}${compact(r.amount)}`;
        if (r.overflow > 0) amount += r.kind === "damage" ? ` (+${compact(r.overflow)} oltre)` : ` (OH ${compact(r.overflow)})`;
        row.append(
          el("span", "recap-t", `${(r.offsetMs / 1000).toFixed(1)}s`),
          el("span", "recap-ability", r.ability || "?"),
          el("span", "recap-source muted", r.source),
          el("span", "recap-amount", amount),
          hpBar,
        );
        if (r.kind === "shield") row.title = "Assorbito da uno scudo";
        return row;
      });
      recap.replaceChildren(head, totals, ...(rows.length ? rows : [el("div", "muted", "Nessun evento registrato")]));
      recap.hidden = false;
    }

    return {
      update(fight) {
        const deaths = fight && fight.deaths ? fight.deaths : [];
        if (!fight || fight.id !== fightId) {
          fightId = fight ? fight.id : null;
          openN = null;
          recap.hidden = true;
        }
        empty.hidden = deaths.length > 0;
        const key = `${fightId}:${deaths.length}`;
        if (key === lastKey) return; // le morti già mostrate non cambiano
        lastKey = key;
        list.replaceChildren(
          ...deaths.slice(-settings.maxRows).map((d) => {
            const li = el("li", d.isLocal ? "local" : "");
            li.dataset.n = d.n;
            li.append(
              el("span", "death-t muted", duration(d.offsetMs)),
              el("span", "name", d.name),
              el("span", "death-cause", d.ability ? `${d.ability}${d.killer ? " · " + d.killer : ""}` : d.killer),
            );
            li.title = "Clic per il recap";
            li.addEventListener("click", () => showRecap(d.n));
            return li;
          }),
        );
        markOpen();
      },
    };
  },
});
