// The start screen: open a project, join with an invite, close the rooms. No terminal.
import assert from "node:assert/strict";
import { existsSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { until, world } from "./kit.mjs";

test("a person opens a project and a teammate joins, without a terminal", async () => {
  const w = await world();
  try {
    const dir = await w.project("shop");
    const a = await w.helper("asha", ["home", "-no-open", "-port", "4400"], { env: { HOME: w.dir, USERPROFILE: w.dir } });
    const A = await w.open("Asha", a.url);
    await A.page.getByRole("button", { name: "shop HTML" }).click();
    await A.shot("home");
    await A.page.getByRole("button", { name: "Open this project" }).click();
    await A.app.locator("h1").waitFor({ timeout: 20000 });
    await until("the start screen ends", () => a.p.exitCode !== null, 40000);
    await A.app.locator("h1").waitFor(); // The room stays.
    await A.page.getByRole("button", { name: "Invite" }).click();
    await A.page.getByLabel("New people").selectOption("edit");
    const command = await A.page.locator(".copy code").innerText();
    await A.page.keyboard.press("Escape");

    const b = await w.helper("karthik", ["home", "-no-open", "-port", "4420"], { env: { HOME: join(w.dir, "home-karthik"), USERPROFILE: join(w.dir, "home-karthik") } });
    const B = await w.open("Karthik", b.url);
    await B.page.getByLabel("Invite from your teammate").fill("http://example.com/nothing");
    await B.page.getByRole("button", { name: "Join", exact: true }).click();
    await B.page.getByText("not a complete Devroom invite").waitFor();
    await B.page.getByLabel("Invite from your teammate").fill(command); // the full command, as people paste it
    await B.page.getByRole("button", { name: "Join", exact: true }).click();
    await B.page.getByRole("button", { name: "Get the files" }).click({ timeout: 25000 });
    await B.app.locator("h1").waitFor();
    for (const x of [B, A]) {
      x.page.once("dialog", (d) => d.accept());
      await x.page.getByRole("button", { name: "Your settings" }).click();
      await x.page.getByRole("button", { name: /Leave the room|Close the room/ }).click();
      await x.page.getByText("The room is closed").waitFor();
      const at = x.page.url();
      await until("the program ends", () => fetch(at).then(() => false, () => true));
    }
    assert.ok(existsSync(join(dir, "index.html")));
    assert.deepEqual(w.problems.filter((x) => !/WebSocket|ERR_CONNECTION/.test(x)), []);
  } finally {
    await w.end();
  }
});
