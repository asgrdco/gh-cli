import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

import { Bash } from "just-bash";
import { defineGhCommand, installWasmExec, runGh } from "../src/index.js";

const wasmPath = fileURLToPath(new URL("../../../bin/gh.wasm", import.meta.url));
const wasmExecPath = fileURLToPath(new URL("../vendor/wasm_exec.js", import.meta.url));
const wasm = readFileSync(wasmPath);
const wasmExec = readFileSync(wasmExecPath, "utf8");
installWasmExec(wasmExec);

test("gh version runs under the wasm runtime", async () => {
  const result = await runGh({ args: ["version"], wasm });
  assert.equal(result.exitCode, 0, result.stderr);
  assert.match(result.stdout, /gh version/);
});

test("gh api uses fetch and the shell jq command filters the JSON", async () => {
  const seen = [];
  const previous = globalThis.fetch;
  globalThis.fetch = async (url, init) => {
    seen.push({ url: String(url), method: init?.method, body: init?.body });
    const payload = JSON.stringify({ full_name: "cli/cli", private: false });
    return new Response(payload, {
      status: 200,
      headers: { "content-type": "application/json" },
    });
  };
  try {
    const bash = new Bash({
      customCommands: [defineGhCommand({ wasm })],
      cwd: "/",
    });
    const result = await bash.exec("gh api repos/cli/cli | jq -r .full_name", {
      env: { GH_TOKEN: "gho_test_token", GH_NO_UPDATE_NOTIFIER: "1" },
    });
    assert.equal(result.exitCode, 0, result.stderr);
    assert.equal(result.stdout.trim(), "cli/cli");
    assert.equal(seen.length, 1);
    assert.match(seen[0].url, /api\.github\.com\/repos\/cli\/cli$/);
    assert.equal(seen[0].method, "GET");
  } finally {
    globalThis.fetch = previous;
  }
});

test("gh api --template tells the caller to pipe to jq", async () => {
  const result = await runGh({
    args: ["api", "repos/cli/cli", "--template", "{{.full_name}}"],
    env: { GH_TOKEN: "gho_test_token" },
    wasm,
    fetch: async () =>
      new Response('{"full_name":"cli/cli"}\n', {
        status: 200,
        headers: { "content-type": "application/json" },
      }),
  });
  assert.notEqual(result.exitCode, 0);
  assert.match(result.stderr, /--template is not available in this wasm build/);
  assert.match(result.stderr, /gh pr list --json number,title \| jq/);
});

test("gh api without --template still prints JSON", async () => {
  const result = await runGh({
    args: ["api", "repos/cli/cli"],
    env: { GH_TOKEN: "gho_test_token" },
    wasm,
    fetch: async () =>
      new Response('{"full_name":"cli/cli"}\n', {
        status: 200,
        headers: { "content-type": "application/json" },
      }),
  });
  assert.equal(result.exitCode, 0, result.stderr);
  assert.match(result.stdout, /"full_name":\s*"cli\/cli"/);
});

test("gh api --jq tells the caller to pipe to jq", async () => {
  const result = await runGh({
    args: ["api", "repos/cli/cli", "--jq", ".full_name"],
    env: { GH_TOKEN: "gho_test_token" },
    wasm,
    fetch: async () =>
      new Response('{"full_name":"cli/cli"}\n', {
        status: 200,
        headers: { "content-type": "application/json" },
      }),
  });
  assert.notEqual(result.exitCode, 0);
  assert.match(result.stderr, /--jq is not available in this wasm build/);
  assert.match(result.stderr, /\| jq "\.full_name"/);
});

test("gh api --input reads stdin from the caller", async () => {
  let bodyText = "";
  const fetchImpl = async (_url, init) => {
    const body = init?.body;
    if (body instanceof Uint8Array) bodyText = new TextDecoder().decode(body);
    else bodyText = String(body ?? "");
    return new Response('{"ok":true}\n', {
      status: 201,
      headers: { "content-type": "application/json" },
    });
  };
  const result = await runGh({
    args: ["api", "--method", "POST", "repos/cli/cli/issues", "--input", "-"],
    env: { GH_TOKEN: "gho_test_token" },
    stdin: '{"title":"from wasm"}\n',
    wasm,
    fetch: fetchImpl,
  });
  assert.equal(result.exitCode, 0, result.stderr);
  assert.match(bodyText, /from wasm/);
  assert.match(result.stdout, /"ok":\s*true/);
});

test("just-bash runs gh as a custom command and shares the virtual filesystem", async () => {
  const command = defineGhCommand({ wasm });
  const bash = new Bash({
    customCommands: [command],
    cwd: "/",
  });
  await bash.writeFile("/body.json", '{"title":"via bash"}\n');
  let sawBody = "";
  const previous = globalThis.fetch;
  globalThis.fetch = async (_url, init) => {
    const body = init?.body;
    sawBody = body instanceof Uint8Array ? new TextDecoder().decode(body) : String(body ?? "");
    return new Response('{"url":"https://github.com/cli/cli/issues/1"}\n', {
      status: 201,
      headers: { "content-type": "application/json" },
    });
  };
  try {
    const result = await bash.exec("gh api --method POST repos/cli/cli/issues --input /body.json", {
      env: { GH_TOKEN: "gho_test_token", GH_NO_UPDATE_NOTIFIER: "1" },
    });
    assert.equal(result.exitCode, 0, result.stderr);
    assert.match(result.stdout, /cli\/cli\/issues\/1/);
    assert.match(sawBody, /via bash/);
  } finally {
    globalThis.fetch = previous;
  }
});

test("git subprocesses fail with an explicit wasm error", async () => {
  const result = await runGh({ args: ["issue", "list"], env: { GH_TOKEN: "gho_test_token" }, wasm });
  assert.notEqual(result.exitCode, 0);
  assert.match(result.stderr, /git subprocesses are not available in this wasm build/);
});

test("a dummy token reaches the real GitHub API", async () => {
  const result = await runGh({
    args: ["api", "user"],
    env: { GH_TOKEN: "gho_not_a_real_token", GH_DEBUG: "api" },
    wasm,
  });
  assert.notEqual(result.exitCode, 0);
  assert.match(result.stderr, /api\.github\.com/);
  assert.match(result.stderr, /401/);
});
