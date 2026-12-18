import { api } from "./api.js";
import { log } from "./ui.js";

export async function loadHexdump() {
  const addr = document.getElementById("hex-addr").value.trim();
  const size = document.getElementById("hex-size").value.trim() || "256";
  if (!addr) {
    log("Address required", false);
    return;
  }
  const res = await api(
    `/memory/hexdump?addr=${encodeURIComponent(addr)}&size=${encodeURIComponent(size)}`,
  );
  if (res.error) {
    log(res.error, false);
    return;
  }
  const out = document.getElementById("hex-output");
  if (!res.hex_lines || !res.hex_lines.length) {
    out.textContent = "No data";
    return;
  }
  const lines = res.hex_lines.map((l) => {
    const off = l.offset.toString(16).padStart(8, "0");
    const hex = l.hex.padEnd(47, " ");
    return `${off}  ${hex}  |${l.ascii}|`;
  });
  out.textContent = lines.join("\n");
  log(`Hex dump loaded: ${res.hex_lines.length} lines`);
}
