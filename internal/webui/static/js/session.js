import { api } from "./api.js";
import { refreshStatus } from "./status.js";
import { byId, report } from "./ui.js";

function sessionFile() {
  return { path: byId("sess-path").value || "memdroid.json" };
}

export async function sessSave() {
  const result = await api("/session/save", sessionFile());
  report(result, `Saved → ${result.path}`);
}

export async function sessLoad() {
  const result = await api("/session/load", sessionFile());
  report(result, `Loaded ← ${result.path}`);
  await refreshStatus(true);
}
