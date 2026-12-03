"use strict";

// Frame "Timer e fasi": durata del fight, vita del boss principale, momento
// in cui è sceso sotto ogni soglia del 10% (con il tempo tra una soglia e la
// precedente) e una stima lineare del tempo che manca alla sua morte.
ESOMeter.registerWidget({
  type: "phases",
  title: "Timer e fasi",
  topics: ["phases"],
  size: { w: 4, h: 9 },
  defaults: { scale: "1" },
  settings: [ESOMeter.scaleSetting],

  create(body, settings) {
    const { el, duration } = ESOMeter;
    const timer = el("div", "phase-timer", "0:00");
    const boss = el("div", "phase-boss muted");
    const list = el("ol", "phase-marks");
    body.append(timer, boss, list);
    body.style.fontSize = `${settings.scale}em`;

    return {
      update(fight) {
        if (!fight) {
          timer.textContent = "0:00";
          boss.textContent = "";
          list.replaceChildren();
          return;
        }
        timer.textContent = duration(fight.durationMs);
        timer.classList.toggle("active", !!fight.active);
        const ph = fight.phases;
        if (!ph) {
          boss.textContent = "Nessun boss";
          list.replaceChildren();
          return;
        }
        let info = `${ph.target} · ${ph.dead ? "morto" : `${(ph.healthPct * 100).toFixed(1)}%`}`;
        if (ph.etaMs >= 0) info += ` · ~${duration(ph.etaMs)} alla fine`;
        boss.textContent = info;
        let prev = 0;
        list.replaceChildren(
          ...ph.marks.map((m) => {
            const li = el("li");
            li.append(
              el("span", "pct", `${m.pct}%`),
              el("span", "at", duration(m.offsetMs)),
              el("span", "split muted", `+${duration(m.offsetMs - prev)}`),
            );
            prev = m.offsetMs;
            return li;
          }),
        );
      },
    };
  },
});
