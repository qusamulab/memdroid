import { api } from "../core/api.js";
import { byId, inputText, log } from "../core/ui.js";

function formatLine({ offset, hex, ascii }) {
  return `${offset.toString(16).padStart(8, "0")}  ${hex.padEnd(47, " ")}  |${ascii}|`;
}

export async function loadHexdump() {
  const addr = inputText("hex-addr");
  if (!addr) {
    log("Address required", false);
    return;
  }
  const query = new URLSearchParams({
    addr,
    size: inputText("hex-size") || "256",
  });
  const result = await api(`/memory/hexdump?${query}`);
  if (result.error) {
    log(result.error, false);
    return;
  }
  const lines = result.hex_lines;
  if (!lines.length) {
    byId("hex-output").textContent = "No data";
    return;
  }
  byId("hex-output").textContent = lines.map(formatLine).join("\n");
  log(`Hex dump loaded: ${lines.length} lines`);
}
