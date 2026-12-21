// The Vitals mod's provisioning, run against a stand-in for herdr's exec.
// Run with: node --test 'app/test/*.test.mjs'
import { registerHooks } from "node:module";
import { test } from "node:test";
import assert from "node:assert/strict";

// The mod imports exec from "herdr", which exists only inside herdr-app.
registerHooks({
  resolve(specifier, context, next) {
    if (specifier === "herdr") return { url: "herdr:stub", shortCircuit: true };
    return next(specifier, context);
  },
  load(url, context, next) {
    if (url === "herdr:stub") {
      return {
        format: "module",
        source: "export const exec = (...a) => globalThis.herdrExec(...a);",
        shortCircuit: true,
      };
    }
    return next(url, context);
  },
});

const { createAsk } = await import("../mods/vitals/provision.js");

const ok = (stdout) => ({ code: 0, stdout, stderr: "" });

// A Unix machine whose herdr-vitals may vanish: `present` says whether the
// provisioned binary is there; provisioning puts it back.
function unixMachine() {
  const m = { present: false, provisions: 0 };
  globalThis.herdrExec = async (cmd, args) => {
    if (cmd !== "sh") throw new Error(`unexpected ${cmd}`);
    const script = args[1];
    if (script === "uname -s") return ok("Linux\n");
    if (script.includes("herdr-vitals/app/")) {
      m.provisions++;
      m.present = true;
      return ok("/home/u/.local/share/herdr-vitals/app/1/herdr-vitals");
    }
    if (!m.present) return { code: 127, stdout: "", stderr: `${args[2]}: not found` };
    return ok(JSON.stringify({ seen: JSON.parse(args[3]) }));
  };
  return m;
}

test("reinstalls a binary that went missing after it was provisioned", async () => {
  const m = unixMachine();
  const ask = createAsk("1");

  assert.deepEqual(await ask({ n: 1 }, "box"), { seen: { n: 1 } });
  assert.equal(m.provisions, 1);

  m.present = false; // the container restarted and took the home folder with it
  assert.deepEqual(await ask({ n: 2 }, "box"), { seen: { n: 2 } });
  assert.equal(m.provisions, 2);
});

test("a binary present on every request is provisioned once", async () => {
  const m = unixMachine();
  const ask = createAsk("1");
  await ask({}, "box");
  await ask({}, "box");
  assert.equal(m.provisions, 1);
});

test("tries again only once per request", async () => {
  const m = unixMachine();
  const ask = createAsk("1");
  await ask({}, "box");
  // A binary that is there but can't run (sh still says 127) is not retried forever.
  globalThis.herdrExec = async (cmd, args) => {
    if (args[1] === "uname -s") return ok("Linux\n");
    if (args[1].includes("herdr-vitals/app/")) {
      m.provisions++;
      return ok("/x/herdr-vitals");
    }
    return { code: 127, stdout: "", stderr: "/x/herdr-vitals: not found" };
  };
  await assert.rejects(ask({}, "box"), /not found/);
  assert.equal(m.provisions, 2);
});

test("a binary that can't be started on Windows is reinstalled", async () => {
  let present = true;
  let provisions = 0;
  globalThis.herdrExec = async (cmd) => {
    if (cmd === "sh") throw new Error("sh is not recognized as an internal or external command");
    if (cmd === "powershell.exe") {
      provisions++;
      present = true;
      return ok("C:\\vitals\\herdr-vitals.exe");
    }
    if (!present) throw new Error("program not found");
    return ok("{}");
  };
  const ask = createAsk("1");
  await ask({}, "win");
  present = false;
  assert.deepEqual(await ask({}, "win"), {});
  assert.equal(provisions, 2);
});
