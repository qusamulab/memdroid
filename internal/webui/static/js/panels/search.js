import { api } from "../core/api.js";
import { refreshStatus } from "../core/status.js";
import { byId, inputText, log, report, showPanel } from "../core/ui.js";

export async function setType() {
  const type = byId("value-type").value;
  report(
    await api("/search/type", { type }),
    `Value type changed to ${type}. Previous candidates cleared.`,
  );
  await refreshStatus(true);
}

export function regionChanged() {
  byId("custom-region").hidden = byId("search-region").value !== "custom";
}

export async function searchValue() {
  const value = inputText("search-val");
  if (!value) {
    log("Enter a value to search for.", false);
    return;
  }
  const region = byId("search-region").value;
  const body = {
    value,
    type: byId("value-type").value,
    region,
  };
  if (region === "custom") {
    body.region_start = inputText("region-start");
    body.region_end = inputText("region-end");
  }
  await presentResults(await api("/search/value", body));
}

export async function filter(mode) {
  const body = { mode };
  if (mode === "value") {
    body.value = inputText("filter-val");
    if (!body.value) {
      log("Enter the current value to filter by.", false);
      return;
    }
  }
  await presentResults(await api("/search/filter", body));
}

export function filterExact() {
  return filter("value");
}

export async function searchReset() {
  report(
    await api("/search/reset", {}),
    "Search cleared. Start a new scan when ready.",
  );
  await refreshStatus(true);
}

export async function searchPattern() {
  const pattern = inputText("pattern-val");
  if (!pattern) {
    log("Enter a byte pattern, such as FF 00 ?? 01.", false);
    return;
  }
  await presentResults(await api("/search/pattern", { pattern }));
}

export async function searchString() {
  const value = byId("string-val").value;
  if (!value) {
    log("Enter text to search for.", false);
    return;
  }
  await presentResults(
    await api("/search/string", {
      value,
      encoding: byId("string-enc").value,
    }),
  );
}

async function presentResults(result) {
  if (result.error) {
    log(result.error, false);
    return;
  }
  const count = result.candidates;
  log(
    count > 0
      ? `${count.toLocaleString()} candidate addresses found.${result.truncated ? " Result limit reached; narrow your search." : ""}`
      : "No matches. Try another value, type, or memory region.",
  );
  await refreshStatus(true);
  // Filtering stays on the search panel so repeated refinement takes one click.
  byId("search-summary").hidden = false;
  if (!count)
    byId("search-summary-text").textContent =
      "No matches. Adjust the value or memory region and try again.";
  document.dispatchEvent(new CustomEvent("candidateschanged"));
}

export function prefillSearch(start, end) {
  showPanel("search");
  byId("search-region").value = "custom";
  byId("region-start").value = start;
  byId("region-end").value = end;
  regionChanged();
  byId("search-val").focus();
  log(`Search range selected: ${start} – ${end}`);
}
