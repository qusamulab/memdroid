import { api } from "./api.js";
import { byId } from "./ui.js";

let latest = {};
let inFlight;

export function getStatus() {
  return latest;
}

// Coalesce polling and action refreshes; a slow response never starts a second poll.
export function refreshStatus(fresh = false) {
  if (inFlight) return fresh ? inFlight.then(() => refreshStatus()) : inFlight;
  inFlight = updateStatus().finally(() => {
    inFlight = undefined;
  });
  return inFlight;
}

async function updateStatus() {
  const status = await api("/status");
  latest = status.error ? {} : status;
  renderConnection(status.error);
  document.dispatchEvent(new Event("statuschange"));
  if (status.error) return;
  renderBadges(status);
  renderSetupSteps(status);
  byId("search-summary").hidden = status.candidates === 0;
  byId("search-summary-text").textContent =
    status.candidates.toLocaleString() + " candidate addresses in this session";
}

function renderConnection(error) {
  const connection = byId("connection-state");
  connection.textContent = error ? "Disconnected" : "Server online";
  connection.classList.toggle("online", !error);
  const notice = byId("connection-alert");
  notice.hidden = !error;
  notice.textContent = error || "";
}

function renderBadges(status) {
  setBadge("sb-device", status.device || "No device", !!status.device);
  setBadge(
    "sb-attach",
    status.attached ? "PID " + status.pid : "Not attached",
    status.attached,
  );
  byId("sb-type").textContent = status.value_type;
  byId("sb-candidates").textContent =
    status.candidates.toLocaleString() + " candidates";
  setCount(
    "sb-frozen",
    `❄ ${status.frozen.length} frozen`,
    status.frozen.length,
  );
  setCount("sb-undo", `↩ undo ${status.undo_depth}`, status.undo_depth);
  // Leave the selector alone while a type change is in progress.
  const type = byId("value-type");
  if (!type.disabled) type.value = status.value_type;
}

function setBadge(id, text, active) {
  const badge = byId(id);
  const dot = document.createElement("span");
  dot.className = "dot";
  badge.replaceChildren(dot, text);
  badge.className = "badge " + (active ? "on" : "off");
}

// Counters are only shown while there is something to count.
function setCount(id, text, count) {
  byId(id).textContent = text;
  byId(id).style.display = count > 0 ? "" : "none";
}

function renderSetupSteps(status) {
  setStep("step-device", status.device, "Select an ADB target");
  setStep(
    "step-process",
    status.attached && "PID " + status.pid,
    "Choose a running app",
  );
  setStep(
    "step-search",
    status.candidates > 0 && status.candidates.toLocaleString() + " candidates",
    "Find and refine values",
  );
}

// A step is complete once it has a result to show in place of its hint.
function setStep(id, result, hint) {
  byId(id).classList.toggle("complete", !!result);
  byId(id + "-detail").textContent = result || hint;
}
