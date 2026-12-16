// Build a WorkerShellBackend `commands` module group that registers `gh`.
//
// WorkerShellBackend does not accept a CustomCommand callback. It copies
// module groups into the Dynamic Worker's module table (core first, then each
// group; later keys win) and always starts main module "shell.js", exported
// class ShellWorker. That class calls this.extraCommands(ws) on every exec.
// A group can replace shell.js with a subclass and keep the original module
// under another name. The original's ./chunk-*.js imports still resolve
// because those modules stay in the table.
//
// The wasm binary is fetched from wasmURL rather than inlined. The trimmed
// build is about 40 MB (about 9 MB gzip), which is too large to put in the
// Worker script. The Dynamic Worker needs egress that allows both wasmURL and
// api.github.com. Pass egress: { mode: "direct" } for open outbound fetch.

import { runtimeSources } from "../generated/runtime-sources.js";

const SPECIFIERS = [
  ["./run.js", "./gh-run.js"],
  ["./gofs.js", "./gh-gofs.js"],
  ["./memfs.js", "./gh-memfs.js"],
  ["./path.js", "./gh-path.js"],
  ["./command.js", "./gh-command.js"],
];

function rewriteSpecifiers(source) {
  let out = source;
  for (const [from, to] of SPECIFIERS) {
    out = out.replaceAll(`from "${from}"`, `from "${to}"`);
  }
  return out;
}

/**
 * @param {Readonly<Record<string, {js: string}>>} coreModules
 *   SHELL_CORE_MODULES, or any module group that contains shell.js.
 * @param {{ wasmURL: string, wasmExecSource: string }} options
 *   wasmExecSource is the Go wasm_exec.js that matches the compiler which
 *   produced the wasm binary.
 * @returns {Record<string, {js: string}>}
 */
export function ghShellModuleGroup(coreModules, options) {
  if (!coreModules?.["shell.js"]?.js) {
    throw new Error("ghShellModuleGroup: coreModules.shell.js is missing. Pass SHELL_CORE_MODULES.");
  }
  if (!options?.wasmURL) throw new Error("ghShellModuleGroup: wasmURL is required");
  if (!options?.wasmExecSource) throw new Error("ghShellModuleGroup: wasmExecSource is required");

  const patchedExec = options.wasmExecSource.replace(
    "fs.writeSync(fd, new Uint8Array(this._inst.exports.mem.buffer, p, n));",
    "globalThis.fs.writeSync(fd, new Uint8Array(this._inst.exports.mem.buffer, p, n));",
  );

  const bootstrap = `
import { defineGhCommand } from "./gh-command.js";

const wasmURL = ${JSON.stringify(options.wasmURL)};
let wasmPromise;
function loadWasm() {
  if (!wasmPromise) {
    wasmPromise = fetch(wasmURL).then(async (response) => {
      if (!response.ok) {
        throw new Error("failed to fetch gh.wasm: " + response.status + " " + wasmURL);
      }
      return new Uint8Array(await response.arrayBuffer());
    });
  }
  return wasmPromise;
}

export function ghCommand() {
  return {
    name: "gh",
    async execute(args, ctx) {
      const wasm = await loadWasm();
      return defineGhCommand({ wasm }).execute(args, ctx);
    },
  };
}
`;

  const shell = `
import "./gh-wasm-exec.js";
import { ShellWorker as BaseShellWorker } from "./shell-base.js";
import { ghCommand } from "./gh-bootstrap.js";

export class ShellWorker extends BaseShellWorker {
  extraCommands() {
    return [ghCommand()];
  }
}
`;

  return {
    "shell-base.js": { js: coreModules["shell.js"].js },
    "shell.js": { js: shell },
    "gh-wasm-exec.js": { js: `${patchedExec}\nexport {};\n` },
    "gh-bootstrap.js": { js: bootstrap },
    "gh-command.js": { js: rewriteSpecifiers(runtimeSources["command.js"]) },
    "gh-run.js": { js: rewriteSpecifiers(runtimeSources["run.js"]) },
    "gh-gofs.js": { js: rewriteSpecifiers(runtimeSources["gofs.js"]) },
    "gh-memfs.js": { js: rewriteSpecifiers(runtimeSources["memfs.js"]) },
    "gh-path.js": { js: rewriteSpecifiers(runtimeSources["path.js"]) },
  };
}
