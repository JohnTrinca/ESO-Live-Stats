"use strict";

// Punto di partenza del frontend: per ora controlla solo /api/health.
// TODO(M4): registro dei widget, gridstack, layout, stream SSE.
(async function main() {
  const status = document.getElementById("status");
  try {
    const res = await fetch("api/health");
    const health = await res.json();
    status.textContent = `ESO Meter ${health.version} — backend OK`;
  } catch (err) {
    status.textContent = "Backend non raggiungibile";
  }
})();
