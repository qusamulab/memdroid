import { api } from "../core/api.js";
import { actionArgs, byId, escHtml, renderTable } from "../core/ui.js";

let allMaps = [];

export async function loadMaps() {
  const maps = await api("/maps");
  allMaps = maps.error ? [] : maps;
  if (maps.error) renderMaps(maps);
  else filterMaps();
}

function renderMaps(maps) {
  renderTable(
    "maps-table",
    5,
    maps,
    "—",
    (r) => `<tr>
      <td class="addr">${escHtml(r.start)}</td>
      <td class="addr">${escHtml(r.end)}</td>
      <td style="color:var(--text2)">${(r.size / 1024).toFixed(0)} KB</td>
      <td>${escHtml(r.name || "[anon]")}</td>
      <td><button class="btn sm" data-click="prefillSearch" data-args="${actionArgs(r.start, r.end)}">Search</button></td>
    </tr>`,
  );
}

export function filterMaps() {
  const q = byId("maps-filter").value.toLowerCase();
  renderMaps(
    allMaps.filter(
      (r) => r.name.toLowerCase().includes(q) || r.start.includes(q),
    ),
  );
}
