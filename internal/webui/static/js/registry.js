import { clearLog } from "./core/ui.js";
import { getStatus } from "./core/status.js";
import { clearWatch } from "./panels/watch.js";
import * as device from "./panels/device.js";
import * as process from "./panels/process.js";
import * as search from "./panels/search.js";
import * as candidates from "./panels/candidates.js";
import * as pointer from "./panels/pointer.js";
import * as memory from "./panels/memory.js";
import { loadHexdump } from "./panels/hex.js";
import * as maps from "./panels/maps.js";
import * as bookmarks from "./panels/bookmarks.js";
import * as session from "./panels/session.js";

export const actions = {
  loadHexdump,
  clearLog,
  clearWatch,
  ...device,
  ...process,
  ...search,
  ...candidates,
  ...pointer,
  ...memory,
  ...maps,
  ...bookmarks,
  ...session,
};

// Opening a panel refreshes its data; no extra Refresh click is required.
export const loaders = {
  device: device.loadDevices,
  process: () => getStatus()?.device && process.loadProcessList(),
  candidates: candidates.loadCandidates,
  memory: memory.loadFrozen,
  maps: () => getStatus()?.attached && maps.loadMaps(),
  bookmarks: bookmarks.loadBookmarks,
};
