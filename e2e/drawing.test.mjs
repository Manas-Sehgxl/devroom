// A person can point at a named part of a drawing, and the pin stays on that part.
import assert from "node:assert/strict";
import { test } from "node:test";
import { until, world } from "./kit.mjs";

test("a comment on a drawing goes to the part, not to one line of it", async () => {
  const w = await world();
  try {
    const a = await w.helper("a", ["-dir", await w.project("strata", "examples/strata"), "-name", "Asha", "-no-open", "-port", "4440"]);
    const A = await w.open("Asha", a.url);
    await A.app.locator("#keycaps").waitFor();
    await A.comment("#keycaps", "Open this one first");
    const where = A.page.locator(".card .head small");
    await until("the card names the part", async () => (await where.innerText()) === "Keycaps");
    // The pin follows the part when the scroll moves it.
    const pin = A.app.locator(".p");
    await pin.waitFor();
    const top = async () => (await pin.boundingBox()).y;
    const before = await top();
    await A.app.locator("body").evaluate(() => scrollTo(0, 0.4 * document.documentElement.scrollHeight));
    await until("the pin moves up with the keycaps", async () => (await top()) < before - 60);
    assert.deepEqual(w.problems, []);
  } finally {
    await w.end();
  }
});
