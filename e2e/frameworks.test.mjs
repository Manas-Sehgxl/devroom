// Vite and Next.js with their own dev servers. Install the examples first.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { root, until, world } from "./kit.mjs";

const cases = [
  { name: "react-vite", cmd: ["node_modules/.bin/vite", "--port"], file: "src/App.jsx", el: "h1", from: "<h1>Listening Room</h1>", to: "<h1>Quiet Room</h1>", text: "Quiet Room", state: [".moods button:nth-child(2)", ".moods button:nth-child(2)[aria-pressed=true]"] },
  { name: "nextjs", cmd: ["node_modules/.bin/next", "dev", "-p"], file: "app/page.jsx", el: "h1", from: "<h1>Trek Notes</h1>", to: "<h1>Walk Notes</h1>", text: "Walk Notes", state: [".packing input", ".packing input:checked"] },
];

for (const [n, c] of cases.entries())
  test(c.name, { skip: !existsSync(join(root, "examples", c.name, "node_modules")) && "not installed" }, async () => {
    const w = await world();
    const servers = [];
    try {
      const dirs = [];
      for (const [i, who] of ["one", "two"].entries()) {
        const dir = await w.project(who, "examples/" + c.name);
        execFileSync("cp", ["-r", join(root, "examples", c.name, "node_modules"), dir]);
        servers.push(spawn(join(dir, c.cmd[0]), [...c.cmd.slice(1), String(5400 + n * 10 + i)], { cwd: dir, detached: true, stdio: "ignore" }));
        dirs.push(dir);
      }
      const a = await w.helper("a", ["-dir", dirs[0], "-name", "Asha", "-no-open", "-port", "4340", "-role", "edit"]);
      const b = await w.helper("b", ["join", a.invite, "-dir", dirs[1], "-name", "Karthik", "-no-open", "-port", "4360"]);
      const A = await w.open("Asha", a.url);
      const B = await w.open("Karthik", b.url);
      // Devroom finds each dev server by its process, so no address is given.
      for (const x of [A, B]) await x.app.locator(c.el).waitFor({ timeout: 40000 });
      await until("code in sync", async () => (await A.page.getByText("Code in sync").count()) && (await B.page.getByText("Code in sync").count()));
      await B.hover("h1");
      await until("a cursor", () => A.app.locator(".c .l", { hasText: "Karthik" }).count());
      await until("the page works", async () => (await A.app.locator(c.state[0]).first().click(), A.app.locator(c.state[1]).count()), 20000);
      await new Promise((r) => setTimeout(r, 800));
      const f = join(dirs[1], c.file);
      writeFileSync(f, readFileSync(f, "utf8").replace(c.from, c.to));
      await until("both apps update", async () => (await A.app.locator("h1").innerText()) === c.text && (await B.app.locator("h1").innerText()) === c.text, 20000);
      assert.equal(await A.app.locator(c.state[1]).count(), 1, "hot reload must keep the state of the page");
      await A.shot(c.name);
      if (c.name === "nextjs") {
        await A.app.getByText("About these notes").click();
        await until("the page name in the window", async () => (await A.page.locator(".page").innerText()) === "/about", 20000);
        await A.app.getByRole("heading", { name: "About", exact: true }).waitFor();
      }
      assert.deepEqual(w.problems, []);
    } finally {
      for (const s of servers) try { process.kill(-s.pid); } catch {}
      await w.end();
    }
  });
