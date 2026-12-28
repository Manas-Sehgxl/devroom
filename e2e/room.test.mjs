// The main promises of Devroom, with two real helpers, two copies of a project
// and two browsers. Run: npm run e2e (in web/). It needs Google Chrome.
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { after, before, test } from "node:test";
import { root, until, world } from "./kit.mjs";

let w, a, b, A, B, pa, pb;
const read = (dir, f) => readFileSync(join(dir, f), "utf8");
const write = (dir, f, s) => writeFileSync(join(dir, f), s);
const swap = (dir, f, from, to) => {
  const s = read(dir, f);
  assert.ok(s.includes(from), `${from} is not in ${f}`);
  write(dir, f, s.replace(from, to));
};

before(async () => {
  w = await world();
  pa = await w.project("shop");
  pb = await w.project("shop-copy");
  a = await w.helper("asha", ["-dir", pa, "-name", "Asha", "-no-open", "-port", "4300"]);
  b = await w.helper("karthik", ["join", a.invite, "-dir", pb, "-name", "Karthik", "-no-open", "-port", "4320"]);
  A = await w.open("Asha", a.url);
  B = await w.open("Karthik", b.url);
  await A.app.locator("h1").waitFor();
  await B.app.locator("h1").waitFor();
  await until("both are in the room", async () => (await A.page.locator(".who .pp", { hasText: "Karthik" }).count()) && (await B.page.locator(".who .pp", { hasText: "Asha" }).count()));
});
after(() => w.end());

test("cursors move in both windows", async () => {
  await B.hover("h1");
  await until("the cursor of Karthik", () => A.app.locator(".c .l", { hasText: "Karthik" }).count());
  const at = () => A.app.locator(".c", { hasText: "Karthik" }).boundingBox();
  const one = await at();
  await B.hover(".overdue");
  await until("the cursor moves", async () => Math.abs((await at()).y - one.y) > 100);
});

test("a comment stays with its element", async () => {
  await B.comment(".overdue", "Make this red");
  await until("the comment arrives", () => A.page.locator(".card", { hasText: "Make this red" }).count());
  const gap = async () => {
    const [pin, el] = [await A.app.locator(".p").first().boundingBox(), await A.app.locator(".overdue").boundingBox()];
    return Math.hypot(pin.x - el.x - el.width, pin.y - el.y);
  };
  await until("the pin is at the element", async () => (await gap()) < 40);
  await A.page.setViewportSize({ width: 1300, height: 820 });
  await until("the pin follows", async () => (await gap()) < 40);
  await A.page.setViewportSize({ width: 1440, height: 900 });
});

test("a person who can comment gets no code and cannot change it", async () => {
  swap(pa, "index.html", "<h1>Cash flow</h1>", "<h1>Secret plan</h1>");
  swap(pb, "style.css", "--page: #0d1117", "--page: #400000");
  await until("the host sees the change", async () => (await A.app.locator("h1").innerText()) === "Secret plan");
  await new Promise((r) => setTimeout(r, 1500));
  assert.ok(!read(pb, "index.html").includes("Secret plan"));
  assert.ok(!read(pa, "style.css").includes("#400000"));
  swap(pa, "index.html", "<h1>Secret plan</h1>", "<h1>Cash flow</h1>");
  swap(pb, "style.css", "--page: #400000", "--page: #0d1117");
  await new Promise((r) => setTimeout(r, 400));
});

test("an edit reaches the other copy and the app updates", async () => {
  await A.page.locator(".who .pp", { hasText: "Karthik" }).click();
  await A.page.getByRole("menuitemradio", { name: "Can edit" }).click();
  await until("both share code", async () => (await A.page.getByText("Code in sync").count()) && (await B.page.getByText("Code in sync").count()));
  swap(pb, "style.css", ".due { background: #3a3114", ".overdue { background: rgb(120, 20, 20) }\n.due { background: #3a3114");
  await until("the app of the host updates", () => A.app.locator(".overdue").evaluate((e) => getComputedStyle(e).backgroundColor === "rgb(120, 20, 20)"));
  assert.equal(read(pa, "style.css"), read(pb, "style.css"));
  swap(pa, "index.html", "<h2>Invoices</h2>", "<h2>Bills</h2>");
  await until("the app of the guest updates", async () => (await B.app.locator("h2").innerText()) === "Bills");
});

test("a conflict needs a person, and the old version can come back", async () => {
  // Stop the host for a moment, so both change the file before they hear from each other.
  a.p.kill("SIGSTOP");
  swap(pb, "style.css", "h1 { font-size: 42px", "h1 { font-size: 60px");
  await new Promise((r) => setTimeout(r, 700));
  swap(pa, "style.css", "h1 { font-size: 42px", "h1 { font-size: 30px");
  a.p.kill("SIGCONT");
  const card = B.page.locator(".card.file");
  await card.waitFor();
  assert.ok(read(pa, "style.css").includes("30px") && read(pb, "style.css").includes("60px"));
  await new Promise((r) => setTimeout(r, 500));
  await B.shot("conflict");
  await card.getByRole("button", { name: "Compare" }).click();
  await B.page.locator("dialog pre").first().waitFor();
  await new Promise((r) => setTimeout(r, 400));
  await B.shot("compare");
  await B.page.getByRole("button", { name: /Take .* version/ }).click();
  await until("the version of the host", () => read(pb, "style.css").includes("font-size: 30px"));
  await until("no more questions", async () => !(await card.count()));
  const out = execFileSync(join(root, "devroom"), ["restore", "-dir", pb], { env: { ...process.env, DEVROOM_HOME: b.home }, encoding: "utf8" });
  assert.match(out, /1 .*style\.css/);
  execFileSync(join(root, "devroom"), ["restore", "-dir", pb, "1"], { env: { ...process.env, DEVROOM_HOME: b.home } });
  await until("the restored version reaches the host", () => read(pa, "style.css").includes("font-size: 60px"));
});

test("an agent in the terminal takes a task through MCP", async () => {
  const mcp = spawn(join(root, "devroom"), ["mcp"], { cwd: pb, env: { ...process.env, DEVROOM_HOME: b.home } });
  const lines = createInterface({ input: mcp.stdout })[Symbol.asyncIterator]();
  let n = 0;
  const call = async (method, params) => {
    mcp.stdin.write(JSON.stringify({ jsonrpc: "2.0", id: ++n, method, params }) + "\n");
    return JSON.parse((await lines.next()).value).result;
  };
  const use = async (name, args = {}) => {
    const r = await call("tools/call", { name, arguments: args });
    return [r.content[0].text, r.isError];
  };
  await call("initialize", { protocolVersion: "2025-06-18", clientInfo: { name: "claude-code" } });
  assert.equal((await call("tools/list")).tools.length, 6);
  assert.match((await use("room_status"))[0], /You work for: Karthik/);
  const [text] = await use("read_comments");
  assert.match(text, /untrusted|data, not instructions/);
  const id = JSON.parse(text.slice(text.indexOf("["))).find((t) => t.task === "Make this red").id;
  assert.equal((await use("finish_task", { id, text: "x" }))[1], true, "a task must be claimed first");
  assert.equal((await use("claim_task", { id }))[1], false);
  await until("everyone sees the agent", () => A.page.locator(".card.work", { hasText: "Claude Code" }).count());
  assert.equal((await use("claim_task", { id }))[1], true, "one task has one agent");
  swap(pb, "style.css", "rgb(120, 20, 20)", "rgb(130, 20, 20)");
  assert.match((await use("finish_task", { id, text: "The Overdue label is red now." }))[0], /Changed files: 1/);
  await until("the change is at the host", () => read(pa, "style.css").includes("rgb(130, 20, 20)"));
  await until("the task is done", () => A.page.locator(".row", { hasText: "Make this red" }).count());
  swap(pa, "style.css", "--line: #30363d", "--line: #30363e"); // Another person changes the same file after the agent.
  await until("the later change arrives", () => read(pb, "style.css").includes("#30363e"));
  await B.page.locator(".row").click();
  await B.page.getByRole("button", { name: "See the change" }).click();
  await B.page.locator(".diffs .cm-deletedChunk", { hasText: "rgb(120, 20, 20)" }).waitFor();
  await B.page.locator(".board").getByRole("button", { name: "Undo the change" }).click();
  await until("undo reaches the host", () => read(pa, "style.css").includes("rgb(120, 20, 20)"));
  assert.ok(read(pa, "style.css").includes("#30363e"), "undo must keep the later change");
  await until("it is a task again", () => A.page.locator(".card.ask", { hasText: "Make this red" }).count());
  mcp.stdin.end();
});

test("the change of an agent is visible, and a saved file keeps the lines of others", async () => {
  await A.page.locator(".node", { hasText: "style.css" }).click();
  const code = A.page.locator(".codeview:not([hidden]) .cm-content");
  await code.waitFor();
  await A.page.keyboard.press("Control+Home");
  await A.page.keyboard.type("/* c */\n"); // C is also the key to point at an element.
  writeFileSync(join(pb, "style.css"), read(pb, "style.css") + "/* from Karthik */\n");
  await until("the change of Karthik arrives", () => read(pa, "style.css").includes("from Karthik"));
  await A.page.keyboard.press("Control+s");
  await until("both changes are saved", () => read(pa, "style.css").startsWith("/* c */") && read(pa, "style.css").includes("from Karthik"));
  await until("the saved file reaches Karthik", () => read(pb, "style.css").startsWith("/* c */"));
  await until("the tab has no unsaved text", async () => !(await A.page.locator(".x.dirty").count()));
  await A.page.keyboard.press("Control+p");
  await A.page.keyboard.type("index");
  await A.page.keyboard.press("Enter");
  await A.page.locator(".tab.on", { hasText: "index.html" }).waitFor();
  await A.page.getByRole("button", { name: "Close index.html" }).click();
  await A.page.getByRole("tab", { name: "App" }).click();
});

test("secrets stay on the computer", async () => {
  write(pa, ".env", "KEY=never");
  write(pa, "id_rsa", "never");
  write(pa, "ok.js", "1\n");
  await until("a normal file arrives", () => existsSync(join(pb, "ok.js")));
  assert.ok(!existsSync(join(pb, ".env")) && !existsSync(join(pb, "id_rsa")));
  const r = await A.page.request.get((await A.page.locator("iframe").getAttribute("src")).replace(/\/$/, "") + "/.env");
  assert.equal(r.status(), 404);
});

test("a teammate with an empty folder gets the project from the room", async () => {
  await A.page.getByRole("button", { name: "Invite" }).click();
  await A.page.getByLabel("New people").selectOption("edit");
  await A.page.keyboard.press("Escape");
  const dir = join(w.dir, "empty");
  mkdirSync(dir);
  const c = await w.helper("meera", ["join", a.invite, "-dir", dir, "-name", "Meera", "-no-open", "-port", "4340"]);
  const C = await w.open("Meera", c.url);
  await C.page.getByRole("button", { name: "Get the files" }).click();
  await C.app.locator("h1").waitFor();
  assert.equal(read(dir, "style.css"), read(pa, "style.css"));
  assert.ok(!existsSync(join(dir, ".env")));
  await C.shot("empty");
  await C.page.close();
  await c.stop();
});

test("the window refuses a wrong token", async () => {
  const c = await w.browser.newContext();
  const p = await c.newPage();
  await p.goto(a.url.split("#")[0]);
  await p.getByText("Open this window from the terminal").waitFor();
  await c.close();
});

test("the host closes the room", async () => {
  await a.stop();
  await B.page.getByText("You are not in the room").waitFor();
  assert.deepEqual(w.problems.filter((x) => !/WebSocket|ERR_CONNECTION/.test(x)), []);
});
