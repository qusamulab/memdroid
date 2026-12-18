import { bindActions } from "./actions.js";
import { actions, loaders } from "./registry.js";
import { refreshStatus } from "./status.js";
import { log, showPanel } from "./ui.js";
import { startWatch } from "./watch.js";

bindActions(actions);

document.addEventListener("panelchange", (event) => {
  Promise.resolve(loaders[event.detail]?.()).catch((error) =>
    log(error.message, false),
  );
});

await refreshStatus();
showPanel("device", false);
startWatch();
// Schedule the next poll after completion so slow transports cannot stack work.
async function poll() {
  await refreshStatus();
  setTimeout(poll, 2000);
}
setTimeout(poll, 2000);

document.addEventListener("candidateschanged", () => {
  if (document.getElementById("panel-candidates").classList.contains("active"))
    void loaders.candidates(0);
});
