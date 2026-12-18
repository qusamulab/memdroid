import { clearLog } from "./ui.js";
import { getStatus } from "./status.js";
import { clearWatch } from "./watch.js";
import * as device from "./device.js";
import * as process from "./process.js";
import * as search from "./search.js";
import * as candidates from "./candidates.js";
import * as pointer from "./pointer.js";
import * as memory from "./memory.js";
import { loadHexdump } from "./hex.js";
import * as maps from "./maps.js";
import * as bookmarks from "./bookmarks.js";
import * as session from "./session.js";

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
