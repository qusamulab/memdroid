export function byId(id) {
  return document.getElementById(id);
}

// Text the user typed, without surrounding whitespace.
export function inputText(id) {
  return byId(id).value.trim();
}

export function timestamp() {
  return new Date().toLocaleTimeString("en", { hour12: false });
}

export function escHtml(value) {
  return String(value).replace(
    /[&<>"']/g,
    (c) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
      })[c],
  );
}

// JSON data is escaped for an HTML attribute, never interpreted as code.
export function actionArgs(...args) {
  return escHtml(JSON.stringify(args));
}

export function log(message, ok = true) {
  const line = document.createElement("div");
  line.className = "log-line " + (ok ? "ok" : "err");
  line.innerHTML = `<span class="ts">${timestamp()}</span>${escHtml(message)}`;
  const history = byId("log");
  history.prepend(line);
  while (history.children.length > 80) history.lastChild.remove();

  const toast = document.createElement("div");
  toast.className = "toast " + (ok ? "ok" : "err");
  const text = document.createElement("span");
  text.textContent = message;
  const close = document.createElement("button");
  close.type = "button";
  close.textContent = "×";
  close.setAttribute("aria-label", "Dismiss notification");
  close.addEventListener("click", () => toast.remove());
  toast.append(text, close);
  const notifications = byId("notifications");
  notifications.append(toast);
  while (notifications.children.length > 3) notifications.firstChild.remove();
  // Errors remain available in the activity history after the toast closes.
  setTimeout(() => toast.remove(), ok ? 5000 : 12000);
}

// Log the outcome of an API call and return whether it succeeded.
export function report(result, message) {
  log(result.error || message, !result.error);
  return !result.error;
}

export function clearLog() {
  byId("log").replaceChildren();
}

export function showPanel(name, focus = true) {
  const target = byId("panel-" + name);
  if (!target) return;
  document.querySelectorAll(".panel").forEach((panel) => {
    panel.classList.toggle("active", panel === target);
    panel.hidden = panel !== target;
  });
  document.querySelectorAll("nav [data-panel]").forEach((button) => {
    const active = button.dataset.panel === name;
    button.classList.toggle("active", active);
    if (active) button.setAttribute("aria-current", "page");
    else button.removeAttribute("aria-current");
  });
  if (focus) {
    const heading = target.querySelector("h1");
    heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
    byId("content").scrollTop = 0;
  }
  document.dispatchEvent(new CustomEvent("panelchange", { detail: name }));
}

export function tableMessage(id, columns, message, error = false) {
  byId(id).innerHTML =
    `<tr><td class="empty${error ? " error" : ""}" colspan="${columns}">${escHtml(message)}</td></tr>`;
}

// Fill a table from an API list, which is an array or an { error } object.
export function renderTable(id, columns, list, emptyMessage, renderRow) {
  if (list.error) tableMessage(id, columns, list.error, true);
  else if (!list.length) tableMessage(id, columns, emptyMessage);
  else byId(id).innerHTML = list.map(renderRow).join("");
}
