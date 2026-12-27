// Starts real helpers and real browsers. Nothing here plays a person or an agent.
import { spawn } from "node:child_process";
import { cp, mkdtemp, rm, mkdir, writeFile, readFile } from "node:fs/promises";
import { tmpdir, homedir } from "node:os";
import { join } from "node:path";
import { createRequire } from "node:module";
const { chromium } = createRequire(new URL("../web/package.json", import.meta.url))("playwright-core");

export const root = new URL("..", import.meta.url).pathname;
export const shots = process.env.SHOTS;

export async function world() {
  const dir = await mkdtemp(join(tmpdir(), "devroom-e2e-"));
  const procs = [];
  const browser = await chromium.launch({ channel: "chrome", args: ["--autoplay-policy=no-user-gesture-required", ...(process.env.VOICE ? ["--use-fake-ui-for-media-stream", "--use-fake-device-for-media-stream", `--use-file-for-fake-audio-capture=${process.env.VOICE}%noloop`] : [])] });
  const w = {
    dir, browser, problems: [],
    // project makes a copy of an example.
    async project(name, from = "examples/html") {
      const to = join(dir, name);
      await cp(join(root, from), to, { recursive: true, filter: (s) => !/node_modules|\.next/.test(s) });
      return to;
    },
    // helper starts devroom with its own settings, so each one is another person.
    async helper(name, args, { cwd, live = false, env = {} } = {}) {
      const home = join(dir, "home-" + name);
      await mkdir(home, { recursive: true });
      if (live) await writeFile(join(home, "env"), await readFile(join(homedir(), ".config/devroom/env"), "utf8"), { mode: 0o600 });
      const p = spawn(join(root, "devroom"), args, { cwd, env: { ...process.env, DEVROOM_HOME: home, SARVAM_API_KEY: "", ...env } });
      const h = { p, home, out: "", stop: () => new Promise((r) => (p.exitCode !== null ? r() : (p.once("exit", r), p.kill("SIGTERM")))) };
      procs.push(h);
      for (const s of [p.stdout, p.stderr]) s.on("data", (b) => (h.out += b));
      if (process.env.RACE) p.stderr.on("data", (b) => /DATA RACE|panic/.test(b) && console.log(String(b).slice(0, 2500)));
      const find = async (re) => {
        for (let i = 0; i < 100; i++) {
          const m = re.exec(h.out);
          if (m) return m[1];
          if (p.exitCode !== null) break;
          await new Promise((r) => setTimeout(r, 100));
        }
        throw new Error(`${name} did not start: ${h.out}`);
      };
      h.url = await find(/Window\s+(\S+)/);
      if (args[0] !== "join" && args[0] !== "home") h.invite = await find(/devroom join '([^']+)'/);
      return h;
    },
    async open(name, url, size = { width: 1440, height: 900 }, opts = process.env.SCALE ? { deviceScaleFactor: +process.env.SCALE } : {}) {
      const c = await browser.newContext({ viewport: size, ...opts });
      // The layer in the app uses a closed shadow root. Only this test opens it.
      await c.addInitScript(() => {
        const o = Element.prototype.attachShadow;
        Element.prototype.attachShadow = function (i) { return o.call(this, { ...i, mode: "open" }); };
      });
      const page = await c.newPage();
      page.on("pageerror", (e) => w.problems.push(`${name}: ${e.message}`));
      page.on("console", (m) => m.type() === "error" && w.problems.push(`${name}: ${m.text()} ${m.location().url}`));
      await page.goto(url);
      const app = page.frameLocator("iframe");
      return {
        page, app,
        shot: (n) => shots && page.screenshot({ path: join(shots, n + ".png") }),
        // hover moves the real mouse to an element in the app.
        async hover(sel, dx = 0.5, dy = 0.5) {
          const b = await app.locator(sel).first().boundingBox();
          await page.mouse.move(b.x + b.width * dx, b.y + b.height * dy, { steps: 4 });
        },
        async comment(sel, text) {
          await page.getByRole("button", { name: "Point", exact: true }).click();
          await this.hover(sel);
          await page.mouse.down();
          await page.mouse.up();
          await page.locator(".say .chip").waitFor();
          await page.getByLabel("Comment").fill(text);
          await page.keyboard.press("Enter");
        },
      };
    },
    async end() {
      await browser.close();
      await Promise.all(procs.map((h) => h.stop()));
      await rm(dir, { recursive: true, force: true });
    },
  };
  return w;
}

export const until = async (what, f, ms = 10000) => {
  const end = Date.now() + ms;
  let last;
  while (Date.now() < end) {
    try {
      if ((last = await f())) return last;
    } catch (e) {
      last = e;
    }
    await new Promise((r) => setTimeout(r, 60));
  }
  throw new Error(`${what} did not happen. Last: ${last}`);
};
