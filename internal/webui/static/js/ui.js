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
  const ts = new Date().toLocaleTimeString("en", { hour12: false });
  line.innerHTML = `<span class="ts">${ts}</span>${escHtml(message)}`;
  const history = document.getElementById("log");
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
  const notifications = document.getElementById("notifications");
  notifications.append(toast);
  while (notifications.children.length > 3) notifications.firstChild.remove();
  // Errors remain available in the activity history after the toast closes.
  setTimeout(() => toast.remove(), ok ? 5000 : 12000);
}

export function clearLog() {
  document.getElementById("log").replaceChildren();
}

export function showPanel(name, focus = true) {
  const target = document.getElementById("panel-" + name);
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
    document.getElementById("content").scrollTop = 0;
  }
  document.dispatchEvent(new CustomEvent("panelchange", { detail: name }));
}

export function tableMessage(id, columns, message, error = false) {
  document.getElementById(id).innerHTML =
    `<tr><td class="empty${error ? " error" : ""}" colspan="${columns}">${escHtml(message)}</td></tr>`;
}
