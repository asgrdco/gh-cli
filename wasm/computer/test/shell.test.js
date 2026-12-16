import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

import coreModules from "@cloudflare/computer/shell/core";

import { ghShellModuleGroup } from "../src/shell.js";

// Same fold as WorkerShellBackend's assembleShellModules: core, then each
// group, later keys win. Importing the backend entry from Node fails because
// it imports cloudflare:workers.

const wasmExec = readFileSync(fileURLToPath(new URL("../vendor/wasm_exec.js", import.meta.url)), "utf8");

test("gh shell group replaces shell.js and keeps the original entry", () => {
  const group = ghShellModuleGroup(coreModules, {
    wasmURL: "https://example.invalid/gh.wasm",
    wasmExecSource: wasmExec,
  });
  const modules = { ...coreModules, ...group };
  assert.match(modules["shell.js"].js, /class ShellWorker extends BaseShellWorker/);
  assert.match(modules["shell.js"].js, /extraCommands\(\)/);
  assert.match(modules["shell.js"].js, /ghCommand\(\)/);
  assert.equal(modules["shell-base.js"].js, coreModules["shell.js"].js);
  assert.match(modules["shell-base.js"].js, /this\.extraCommands\(/);
  assert.match(modules["gh-wasm-exec.js"].js, /globalThis\.fs\.writeSync/);
  assert.match(modules["gh-bootstrap.js"].js, /https:\/\/example\.invalid\/gh\.wasm/);
  assert.match(modules["gh-command.js"].js, /from "\.\/gh-run\.js"/);
  assert.equal(modules["shell.js"].js.includes("shell-base.js"), true);
});
