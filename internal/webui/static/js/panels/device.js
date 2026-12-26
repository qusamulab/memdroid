import { api } from "../core/api.js";
import { getStatus, refreshStatus } from "../core/status.js";
import {
  actionArgs,
  escHtml,
  inputText,
  log,
  renderTable,
  report,
  showPanel,
} from "../core/ui.js";

export async function loadDevices() {
  const devices = await api("/device/list");
  const selected = getStatus().device;
  renderTable(
    "device-table",
    2,
    devices,
    "No devices found. Connect via USB, authorize debugging, and refresh.",
    ({ serial }) =>
      `<tr><td class="addr">${escHtml(serial)}</td><td><button class="btn sm primary" data-click="selectDevice" data-args="${actionArgs(serial)}">${selected === serial ? "Selected · Continue →" : "Select device"}</button></td></tr>`,
  );
}

export async function selectDevice(serial) {
  const ok = report(
    await api("/device/select", { serial }),
    `Device selected: ${serial}`,
  );
  await refreshStatus(true);
  if (ok) showPanel("process");
}

export async function connectWifi() {
  const addr = inputText("wifi-addr");
  if (!addr) {
    log("Enter the device IP address and ADB port.", false);
    return;
  }
  report(
    await api("/device/connect-wifi", { addr }),
    `Connected: ${addr}. Select the device to continue.`,
  );
  await refreshStatus(true);
  await loadDevices();
}

export async function disconnectWifi() {
  const addr = inputText("wifi-addr");
  if (!addr) {
    log("Enter the device address to disconnect.", false);
    return;
  }
  report(
    await api("/device/disconnect-wifi", { addr }),
    `Disconnected: ${addr}`,
  );
  await refreshStatus(true);
  await loadDevices();
}
