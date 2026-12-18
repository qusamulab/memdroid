import { getStatus } from "./status.js";
import { log, showPanel } from "./ui.js";

const pending = new Set();

// Buttons and keyboard shortcuts use the same prerequisites.
export function blockedReason(requirement, status) {
  switch (requirement) {
    case "device":
      return status.device ? "" : "Select a device first.";
    case "attached":
      return status.attached ? "" : "Attach a process first.";
    case "candidates":
      return status.attached && status.candidates > 0
        ? ""
        : "Run a search to find candidates first.";
    case "undo":
      return status.undo_depth > 0 ? "" : "No changes to undo.";
    default:
      return "";
  }
}

// Commands in the same group share a busy state.
const groups = {
  searchValue: "scan",
  searchPattern: "scan",
  searchString: "scan",
  filter: "scan",
  filterExact: "scan",
  setType: "scan",
  searchReset: "scan",
  attachPID: "process",
  searchProc: "process",
  doAttach: "process",
  detach: "process",
};

function actionGroup(name) {
  return groups[name] ?? name;
}

function updateControls() {
  const status = getStatus();
  document
    .querySelectorAll(
      "[data-requires], [data-click], [data-change], [data-enter]",
    )
    .forEach((control) => {
      // Inputs remain editable so values can be prepared before attaching.
      const action =
        control.dataset.click ||
        control.dataset.change ||
        control.dataset.enter;
      const busy = pending.has(actionGroup(action));
      const blocked =
        control.tagName === "BUTTON" &&
        blockedReason(control.dataset.requires, status);
      control.disabled = !!(
        busy ||
        blocked ||
        control.dataset.unavailable === "true"
      );
      if (blocked) control.title = blocked;
      else control.removeAttribute("title");
    });
  const activity = document.getElementById("activity-state");
  activity.textContent = pending.size ? "Working…" : "Ready";
  activity.classList.toggle("working", pending.size > 0);
}

export function bindActions(actions) {
  async function invoke(control, name) {
    const group = actionGroup(name);
    if (!actions[name] || pending.has(group)) return;
    const reason = blockedReason(control.dataset.requires, getStatus());
    if (reason) {
      log(reason, false);
      return;
    }
    const args = JSON.parse(control.dataset.args || "[]");
    const hadFocus = document.activeElement === control;
    pending.add(group);
    const button = control.tagName === "BUTTON";
    const label = control.textContent;
    if (button) control.textContent = "Working…";
    control.setAttribute("aria-busy", "true");
    updateControls();
    try {
      await actions[name](...args);
    } catch (error) {
      log(error.message || "Operation failed. Please try again.", false);
    } finally {
      pending.delete(group);
      if (button) control.textContent = label;
      control.removeAttribute("aria-busy");
      updateControls();
      if (
        hadFocus &&
        control.isConnected &&
        !control.closest(".panel")?.hidden &&
        document.activeElement === document.body
      )
        control.focus({ preventScroll: true });
    }
  }
  document.addEventListener("click", (event) => {
    const panel = event.target.closest("[data-panel]");
    if (panel) {
      showPanel(panel.dataset.panel);
      return;
    }
    const control = event.target.closest("[data-click]");
    if (control && !control.disabled)
      void invoke(control, control.dataset.click);
  });
  for (const kind of ["change", "input"]) {
    document.addEventListener(kind, (event) => {
      const control = event.target.closest(`[data-${kind}]`);
      if (control && !control.disabled)
        void invoke(control, control.dataset[kind]);
    });
  }
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || event.isComposing) return;
    const control = event.target.closest("[data-enter]");
    if (control && !control.disabled) {
      event.preventDefault();
      void invoke(control, control.dataset.enter);
    }
  });
  document.addEventListener("statuschange", updateControls);
  updateControls();
}
