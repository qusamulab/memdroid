import { api } from "../core/api.js";
import { actionArgs, byId, escHtml, renderTable, report } from "../core/ui.js";

export async function loadBookmarks() {
  renderTable(
    "bm-table",
    6,
    await api("/bookmark/list"),
    "No bookmarks",
    (b) =>
      `<tr>
      <td style="color:var(--text3)">${b.index}</td>
      <td class="addr">${escHtml(b.addr)}</td>
      <td>${escHtml(b.label)}</td>
      <td style="color:var(--text2)">${escHtml(b.type)}</td>
      <td class="val">${escHtml(b.value)}</td>
      <td><button class="btn sm danger" data-click="bmRemove" data-args="${actionArgs(b.index)}">✕</button></td>
    </tr>`,
  );
}

export async function bmAdd() {
  const result = await api("/bookmark/add", {
    addr: byId("bm-addr").value,
    label: byId("bm-label").value,
  });
  report(result, "Bookmark added");
  await loadBookmarks();
}

export async function bmRemove(index) {
  report(await api("/bookmark/remove", { index }), "Removed");
  await loadBookmarks();
}

export async function bmModifyAll() {
  const result = await api("/bookmark/modify-all", {
    value: byId("bm-modval").value,
  });
  report(result, `Modified ${result.count} bookmarks`);
  await loadBookmarks();
}
