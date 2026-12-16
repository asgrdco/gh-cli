# gh on WebAssembly for WorkerShellBackend

This directory builds `gh` as `GOOS=js GOARCH=wasm` and registers it as a `gh` command in the just-bash shell used by `@cloudflare/computer`'s `WorkerShellBackend`.

## Target

`GOOS=js GOARCH=wasm` with the standard Go toolchain (not TinyGo, not `wasip1`).

`net/http` on this target can use the host `fetch` API, which is how a Worker isolate makes HTTP requests. Go turns that path off only when `process.argv0` has the prefix `node`. workerd sets `argv0` to `workerd`, so a Worker would not hit that check. This build still installs its own `http.RoundTripper` (`internal/wasmhttp`) so every request calls `fetch`. go-gh uses `http.DefaultTransport` when it is not given one, so every gh client picks the transport up.

The transport sets `redirect: "manual"`. `fetch` would otherwise follow 3xx responses itself, and `http.Client.CheckRedirect` would never run. gh uses that hook. `api.WithoutFollowingRedirects` stops at the redirect. That matters because Go turns a 301, 302, or 303 into a GET, and the Fetch spec does the same rewrite. A DELETE of a renamed resource can then come back successful without deleting anything. Token revocation calls `WithoutFollowingRedirects` for this reason. The same split matters for credentials. gh adds `Authorization` for the host it is calling, and Go drops that header when a redirect changes host. If `fetch` followed the redirect, the second request would not come back through gh, so that policy would not run. Same-host GET redirects, such as a renamed repository, work either way.

The same runtime already speaks the callback-style `fs` object in `wasm_exec.js`. The glue in `wasm/computer` implements that object on top of an in-memory tree or a just-bash filesystem, and it supplies `process.cwd` / `chdir`, argv, and env. stdin, stdout, and stderr are the command's streams.

`wasip1` was the other serious option. Its argv, env, and stdio map cleanly onto a WASI shim, but preview 1 has no `fetch`, and Go's WASI network is sockets, which a Worker does not have. A custom `//go:wasmimport` transport would be extra host glue for the same HTTP result, with a second filesystem bridge. TinyGo would be smaller, and it does not compile this module graph (reflection-heavy cobra/yaml/json, plus packages that need the full standard library).

Tradeoff: the binary is still large. The trimmed `bin/gh.wasm` is 36,677,627 bytes, 8,107,055 bytes gzipped (down from 53,451,557 and 11,458,299). That is too big to inline in a Worker script, so the shell command fetches the wasm from a URL. `github.com/mgutz/ansi` is about 100 KB of object code and stays linked: `pkg/iostreams` still calls it. The wasm survey hook does not. `--jq` and `--template` are not built in; filter with the shell `jq` command. Plain `gh api` output does not use a template.

## Build

From the repository root, with the Go toolchain in `go.mod`:

```sh
./wasm/build.sh
```

That writes:

- `bin/gh.wasm`
- `wasm/computer/vendor/wasm_exec.js` (copied from `$(go env GOROOT)`, so it matches the compiler)
- `wasm/computer/generated/runtime-sources.js` (runtime sources inlined for the Worker module table)

## Test

```sh
npm install --prefix wasm/computer
npm test --prefix wasm/computer
```

The Node tests instantiate the wasm, run `gh version`, `gh api` against a fake `fetch` (including a body from stdin and from a just-bash file), reject `gh issue list` with the git-subprocess error, and send `gh api user` with a dummy `GH_TOKEN` at `api.github.com` (the observed result is HTTP 401). A second test checks that `ghShellModuleGroup` replaces `shell.js` while keeping the published shell entry as `shell-base.js`.

`WorkerShellBackend` itself was not booted under wrangler or miniflare. Its entry imports `cloudflare:workers` and needs a Worker Loader binding plus an egress policy. The registration check is against the published module table instead.

## Registering `gh` with WorkerShellBackend

`commands` on `WorkerShellBackend` is not a list of just-bash commands. It is a list of shell module groups (`Record<string, { js: string }>`). The backend spreads core, then each group (later keys win), then runtime shims, and starts module `shell.js`, export `ShellWorker`. The published `shell.js` still calls `this.extraCommands(ws)` on every exec. `ShellWorker` is exported, but the backend always loads its own bundled class, so a subclass in the host Worker never runs.

`ghShellModuleGroup` uses the public `commands` option without forking `@cloudflare/computer`: it renames the bundled `shell.js` to `shell-base.js` and supplies a `shell.js` that extends that class and appends `gh`. See `wasm/computer/example/worker.js`.

```js
import { WorkerShellBackend, SHELL_CORE_MODULES } from "@cloudflare/computer/backends/worker-shell";
import { ghShellModuleGroup } from "./wasm/computer/src/shell.js";
import { readFileSync } from "node:fs";

const wasmExecSource = readFileSync("wasm/computer/vendor/wasm_exec.js", "utf8");

new WorkerShellBackend({
  loader,
  workspace: { binding, id },
  ctx,
  egress: { mode: "direct" },
  commands: [
    ghShellModuleGroup(SHELL_CORE_MODULES, {
      wasmURL: "https://example.com/gh.wasm",
      wasmExecSource,
    }),
  ],
});
```

Host the wasm file somewhere the Dynamic Worker can `fetch`. Set `GH_TOKEN` or `GH_ENTERPRISE_TOKEN` in the exec environment. `GH_HOST` selects the host. There is no keyring and no browser login.

Outside WorkerShellBackend, `defineGhCommand({ wasm })` from `wasm/computer/src/command.js` is a just-bash `customCommands` entry. Pass the wasm bytes directly. Call `installWasmExec` with the matching `wasm_exec.js` first.

## What works

API-backed commands whose inputs are flags, env, stdin, or files: `gh api`, and the REST/GraphQL commands that share that client (`repo view` / `list`, `issue` and `pr` `list` / `view` / `create` / `comment`, and the rest of the tree that does not need a subprocess). Issue, PR, and repo views print the markdown source. `gh status` prints its sections one after another instead of in two columns. Authentication is `GH_TOKEN`, `GITHUB_TOKEN`, or `GH_ENTERPRISE_TOKEN`. Config reads and writes go through the virtual filesystem (`HOME` defaults to `/home/gh`).

## What does not, and why

These are stubbed or they fail with an explicit error. They need something a Worker isolate does not have.

| Area | Why it stays out |
| --- | --- |
| git subprocesses (`pr checkout`, `repo clone`, `repo sync`, anything that shells out to git) | No `exec`. The host workspace already has its own `git` command. |
| `gh auth login` / device flow / browser | No browser and no clipboard. Set a token env var. |
| Keyring | `zalando/go-keyring` has no js/wasm backend. Tokens in the environment or in the virtual config file work. |
| Interactive prompts, `gh extension browse` | survey, huh, and bubbletea do not compile to js/wasm. Pass flags. Non-TTY is already how the shell runs. |
| External editor (`--body` prompts) | No process to spawn `$EDITOR`. Pass `--body` or `--body-file`. |
| Pagers | stdout is not a TTY, so gh does not start one. |
| `gh attestation`, `gh release verify` / `verify-asset` | sigstore and in-toto do not compile (`unix.Access` and similar). |
| `gh send-telemetry` | The native command links the protobuf telemetry payload. The wasm build returns an error instead. |
| Rendered markdown (`glamour` / Chroma) | Chroma's lexer tables were about 8 MB of the wasm image. Views print the markdown source. |
| Two-column `gh status` | That layout is lipgloss. Sections are printed in order. `go-gh` still links lipgloss for table cell width. |
| `--jq` / `-q` and `--template` / `-t` | gojq and the Go template stack (sprig and the rest) are not linked. Both flags return an error. Pipe JSON to the shell `jq` command. Plain `gh api` output is unchanged. |
| `gh codespace` | dev tunnels, SSH, and an interactive terminal. |
| Extensions | Installing or execing an extension binary needs a process. `gh extension browse` is the stub above. |
| SSH signing, gpg, credential helpers that exec | Same process limit. |

The argv plus environment block given to the Go runtime must fit in 8 KiB. The runner keeps `GH_*`, `GITHUB_*`, `HOME`, and a short proxy/XDG allow-list.

Concurrent `gh` invocations in one isolate are serialized. The Go runtime keeps `fs` and `process` on the global object, and a module can only run `main` once, so each call instantiates a fresh instance.
