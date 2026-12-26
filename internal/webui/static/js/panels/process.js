import { api } from "../core/api.js";
import { refreshStatus } from "../core/status.js";
import {
  actionArgs,
  byId,
  escHtml,
  inputText,
  log,
  renderTable,
  report,
  showPanel,
} from "../core/ui.js";

let allProcesses = [];

export async function loadProcessList() {
  const processes = await api("/process/list");
  allProcesses = processes.error ? [] : processes;
  if (processes.error) renderProcesses(processes);
  else filterProc();
}

function renderProcesses(processes) {
  renderTable(
    "proc-table",
    3,
    processes,
    "No matching processes. Try another name or refresh the list.",
    (p) =>
      `<tr><td style="color:var(--text2)">${p.pid}</td>
     <td>${escHtml(p.name)}</td>
     <td><button class="btn sm" data-click="doAttach" data-args="${actionArgs(p.pid, p.name)}">Attach</button></td></tr>`,
  );
}

export function filterProc() {
  const q = byId("proc-filter").value.toLowerCase();
  renderProcesses(
    allProcesses.filter(
      (p) => p.name.toLowerCase().includes(q) || String(p.pid).includes(q),
    ),
  );
}

export async function searchProc() {
  const name = inputText("proc-search");
  if (!name) {
    log("Enter a process name to search for.", false);
    return;
  }
  const matches = await api("/process/search", { name });
  if (matches.error) {
    log(matches.error, false);
    return;
  }
  if (!matches.length) {
    log("No matching process found", false);
    return;
  }
  if (matches.length === 1) {
    await doAttach(matches[0].pid, matches[0].name);
    return;
  }
  renderProcesses(matches);
  log(`Found ${matches.length} matches — click Attach`);
}

export async function doAttach(pid, name = "") {
  const ok = report(
    await api("/process/attach", { pid, name }),
    `Attached PID ${pid}`,
  );
  await refreshStatus(true);
  if (ok) showPanel("search");
}

export async function attachPID() {
  const pid = Number(byId("attach-pid").value);
  if (!Number.isInteger(pid) || pid <= 0) {
    log("Enter a positive process ID.", false);
    return;
  }
  await doAttach(pid);
}

export async function detach() {
  report(await api("/process/detach", {}), "Detached");
  await refreshStatus(true);
}

export async function stopProc() {
  report(await api("/process/stop", {}), "Stopped");
}

export async function continueProc() {
  report(await api("/process/continue", {}), "Continued");
}
