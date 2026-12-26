import { byId, escHtml, timestamp } from "../core/ui.js";

export function clearWatch() {
  byId("watch-log").innerHTML =
    '<div class="empty">Waiting for value changes…</div>';
}

function showEvent({ kind, addr, prev, cur, condition, triggered }) {
  const feed = byId("watch-log");
  feed.querySelector(".empty")?.remove();
  const line = document.createElement("div");
  line.className = "watch-event";
  line.innerHTML =
    `<span class="wts">${timestamp()}</span><span class="waddr">${escHtml(addr)}</span>` +
    `<span class="wprev">${escHtml(kind === "alert" ? "⚠ " + condition : prev)}</span>` +
    `<span class="warrow">${triggered ? "✎" : "→"}</span><span class="wcur">${escHtml(cur)}</span>`;
  feed.prepend(line);
  while (feed.children.length > 200) feed.lastChild.remove();
}

// Recover the live feed after a server restart or a temporary connection loss.
export function startWatch() {
  let delay = 1000;
  let stopped = false;
  let timer;
  let socket;
  const state = byId("watch-state");
  function connect() {
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    socket = new WebSocket(`${protocol}//${location.host}/ws/watch`);
    socket.onopen = () => {
      delay = 1000;
      state.textContent = "Live";
      state.className = "badge on";
    };
    socket.onmessage = (message) => {
      let event;
      try {
        event = JSON.parse(message.data);
      } catch {
        return;
      }
      showEvent(event);
    };
    socket.onclose = () => {
      if (stopped) return;
      state.textContent = "Reconnecting…";
      state.className = "badge warn";
      timer = setTimeout(connect, delay);
      delay = Math.min(delay * 2, 15000);
    };
  }
  connect();
  window.addEventListener("pagehide", () => {
    stopped = true;
    clearTimeout(timer);
    socket.close();
  });
}
