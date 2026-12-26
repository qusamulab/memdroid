import assert from "node:assert/strict";
import { readdir, readFile } from "node:fs/promises";
import { test } from "node:test";

import { blockedReason } from "../static/js/core/actions.js";
import { actions, loaders } from "../static/js/registry.js";

test("declarative actions in templates and dynamic rows are registered", async () => {
  const referenced = new Set();
  for (const folder of ["templates", "templates/panels", "static/js", "static/js/core", "static/js/panels"]) {
    const dir = new URL(`../${folder}/`, import.meta.url);
    for (const name of await readdir(dir)) {
      if (!/\.(html|js)$/.test(name)) continue;
      const source = await readFile(new URL(name, dir), "utf8");
      for (const [, action] of source.matchAll(/data-(?:click|change|input|enter)="([^"]+)"/g)) {
        assert.equal(typeof actions[action], "function", `${name}: ${action}`);
        referenced.add(action);
      }
      for (const [, requirement] of source.matchAll(/data-requires="([^"]+)"/g)) {
        assert.ok(blockedReason(requirement, {}), `${name}: ${requirement}`);
      }
    }
  }
  assert.deepEqual(referenced, new Set(Object.keys(actions)));
  const panels = await readdir(new URL("../templates/panels/", import.meta.url));
  for (const name of Object.keys(loaders)) {
    assert.ok(panels.includes(`${name}.html`), `missing panel for loader ${name}`);
  }
});

test("controls require the appropriate state even when invoked from the keyboard", () => {
  const ready = { device: "test", attached: true, candidates: 1, undo_depth: 1 };
  for (const key of ["device", "attached", "candidates", "undo"]) {
    assert.ok(blockedReason(key, {}));
    assert.equal(blockedReason(key, ready), "");
  }
  assert.ok(blockedReason("candidates", { ...ready, attached: false }));
  assert.ok(blockedReason("candidates", { ...ready, candidates: 0 }));
  assert.equal(blockedReason(undefined, {}), "");
});
