import { api } from "../core/api.js";
import { byId, escHtml, inputText, log, showPanel } from "../core/ui.js";

export async function runPointerScan() {
  const body = { addr: inputText("ptr-addr") };
  const depth = parseInt(byId("ptr-depth").value);
  const offset = inputText("ptr-offset");
  if (depth) body.max_depth = depth;
  if (offset) body.max_offset = parseInt(offset, 16) || parseInt(offset);
  log("Pointer scan started…");
  const result = await api("/pointer/scan", body);
  if (result.error) {
    log(result.error, false);
    return;
  }
  const { chains } = result;
  if (!chains.length) {
    byId("ptr-tree").innerHTML = '<span class="empty">No chains found</span>';
    log("No chains found", false);
    return;
  }
  const modules = groupByModule(chains);
  byId("ptr-tree").innerHTML = [...modules].map(renderModule).join("");
  log(`Found ${chains.length} chains in ${modules.size} modules`);
}

function groupByModule(chains) {
  const modules = new Map();
  for (const chain of chains) {
    const name = chain.label || "(unknown)";
    if (!modules.has(name)) modules.set(name, []);
    modules.get(name).push(chain);
  }
  return modules;
}

function renderModule([name, chains]) {
  return (
    `<div style="margin-bottom:12px">` +
    `<div style="color:var(--green);font-weight:600;margin-bottom:4px">${escHtml(name)}</div>` +
    chains.map(renderChain).join("") +
    `</div>`
  );
}

const indent = "&nbsp;".repeat(4);

function renderChain({ base, offsets, path }) {
  const steps = offsets
    .map(
      (offset) =>
        ` <span style="color:var(--yellow)">${escHtml(formatOffset(offset))}</span>`,
    )
    .join("");
  return (
    `<div style="color:var(--text)">${indent}<span class="addr">${escHtml(base)}</span>${steps}</div>` +
    `<div>${indent}${indent}<span style="color:var(--text3);font-size:11.5px">${escHtml(path)}</span></div>`
  );
}

function formatOffset(offset) {
  return `${offset >= 0 ? "+" : "-"}0x${Math.abs(offset).toString(16)}`;
}

export function prefillPointer(addr) {
  showPanel("pointer");
  byId("ptr-addr").value = addr;
}
