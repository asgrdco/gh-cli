// Example host Worker. This file is the integration, not a tested deployment:
// running it needs a Worker Loader binding, a sqlite Durable Object, and
// egress mode "direct" so the shell isolate can fetch gh.wasm and api.github.com.
//
//   import { withWorkspace } from "@cloudflare/computer";
//   import { WorkerShellBackend, SHELL_CORE_MODULES } from "@cloudflare/computer/backends/worker-shell";
//   import { ghShellModuleGroup } from "@chkn/gh-wasm";
//
// The snippet below is the backend constructor a Durable Object would use.

import { WorkerShellBackend, SHELL_CORE_MODULES } from "@cloudflare/computer/backends/worker-shell";
import { ghShellModuleGroup } from "../src/shell.js";

export function ghBackend({ loader, binding, id, ctx, wasmURL, wasmExecSource }) {
  return new WorkerShellBackend({
    loader,
    workspace: { binding, id },
    ctx,
    // Ambient fetch is blocked unless egress is opened. gh and the wasm
    // download both use the isolate's fetch.
    egress: { mode: "direct" },
    commands: [
      ghShellModuleGroup(SHELL_CORE_MODULES, {
        wasmURL,
        wasmExecSource,
      }),
    ],
  });
}
