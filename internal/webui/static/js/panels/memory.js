import { api } from "../core/api.js";
import { refreshStatus } from "../core/status.js";
import {
  actionArgs,
  byId,
  escHtml,
  log,
  renderTable,
  report,
  showPanel,
} from "../core/ui.js";

export async function memModify() {
  const result = await api("/memory/modify", {
    addr: byId("mod-addr").value,
    value: byId("mod-val").value,
  });
  report(result, "Value written. Undo is available.");
  await refreshStatus(true);
}

export async function memUndo() {
  const result = await api("/memory/undo", {});
  report(result, `Undone (depth: ${result.undo_depth})`);
  await refreshStatus(true);
}

export async function memFreeze() {
  const result = await api("/memory/freeze", {
    addr: byId("freeze-addr").value,
    value: byId("freeze-val").value,
  });
  report(result, "Frozen");
  await loadFrozen();
  await refreshStatus(true);
}

export function memUnfreeze() {
  return quickUnfreeze(byId("unfreeze-addr").value);
}

export async function quickUnfreeze(addr) {
  report(await api("/memory/unfreeze", { addr }), "Unfrozen");
  await loadFrozen();
  await refreshStatus(true);
}

export async function loadFrozen() {
  renderTable(
    "frozen-table",
    2,
    await api("/memory/frozen"),
    "None frozen",
    (addr) =>
      `<tr><td class="addr">${escHtml(addr)}</td>
     <td><button class="btn sm danger" data-click="quickUnfreeze" data-args="${actionArgs(addr)}">Unfreeze</button></td></tr>`,
  );
}

export async function setFreezeInterval() {
  const ms = parseInt(byId("freeze-interval").value);
  if (!ms || ms <= 0) {
    log("Invalid interval", false);
    return;
  }
  report(
    await api("/memory/freeze-interval", { interval_ms: ms }),
    `Freeze interval: ${ms}ms`,
  );
}

// Open the memory panel with one form filled in and its value ready to edit.
function prefill(form, addr, value) {
  showPanel("memory");
  byId(`${form}-addr`).value = addr;
  byId(`${form}-val`).value = value;
  byId(`${form}-val`).focus();
}

export function prefillModify(addr, value) {
  prefill("mod", addr, value);
}

export function prefillFreeze(addr, value) {
  prefill("freeze", addr, value);
}
