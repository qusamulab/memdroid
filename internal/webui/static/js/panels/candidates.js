import { api } from "../core/api.js";
import { refreshStatus } from "../core/status.js";
import { actionArgs, byId, escHtml, report, tableMessage } from "../core/ui.js";

let currentPage = 0;
let total = 0;
let requestID = 0;

function selectedPageSize() {
  return Number(byId("cand-pagesize").value);
}

function candidateRow({ addr, value }) {
  return `<tr><td class="addr">${escHtml(addr)}</td><td class="val">${escHtml(value)}</td><td>
      <button class="btn sm" data-click="prefillModify" data-args="${actionArgs(addr, value)}">Edit</button>
      <button class="btn sm success" data-click="prefillFreeze" data-args="${actionArgs(addr, value)}">Freeze</button>
      <button class="btn sm" data-click="prefillPointer" data-args="${actionArgs(addr)}">Pointer</button>
      </td></tr>`;
}

const noCandidates =
  '<tr><td class="empty" colspan="3">No candidate addresses yet.<br>Run a search or try a different value.<br><button type="button" class="btn sm" data-panel="search">Go to search →</button></td></tr>';

export async function loadCandidates(page = currentPage) {
  const request = ++requestID;
  const pageSize = selectedPageSize();
  const result = await api(
    `/search/candidates?page=${page}&page_size=${pageSize}`,
  );
  // Ignore an older page response if the user has already navigated elsewhere.
  if (request !== requestID) return;
  if (result.error) {
    tableMessage("cand-table", 3, result.error, true);
    byId("cand-pagination").style.display = "none";
    return;
  }
  total = result.total;
  const pages = Math.max(1, Math.ceil(total / pageSize));
  if (page >= pages) return loadCandidates(pages - 1);
  currentPage = page;
  byId("cand-count").textContent = total.toLocaleString();
  byId("cand-table").innerHTML =
    result.items.map(candidateRow).join("") || noCandidates;
  byId("cand-pageinfo").textContent =
    `Page ${page + 1} of ${pages} · ${total.toLocaleString()} results`;
  byId("cand-pagination").style.display = total > pageSize ? "" : "none";
  setUnavailable("cand-prev", page === 0);
  setUnavailable("cand-next", page >= pages - 1);
}

// The data attribute keeps the button disabled when actions.js next updates it.
function setUnavailable(id, unavailable) {
  const button = byId(id);
  button.dataset.unavailable = String(unavailable);
  button.disabled = unavailable;
}

export function candPage(delta) {
  const pages = Math.ceil(total / selectedPageSize());
  const next = currentPage + delta;
  if (next >= 0 && next < pages) return loadCandidates(next);
}

export async function freezeAll() {
  const result = await api("/memory/freeze-all", {});
  report(result, `Frozen ${result.count} addresses`);
  await refreshStatus(true);
}
