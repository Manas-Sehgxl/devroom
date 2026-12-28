// Puts the finished page into dist/index.html, so that people can read it before React starts.
import { readFile, rm, writeFile } from "node:fs/promises";

const { page } = await import("./.ssr/server.js");
const html = await readFile("dist/index.html", "utf8");
if (!html.includes("<!--page-->")) throw new Error("dist/index.html has no place for the page");
await writeFile("dist/index.html", html.replace("<!--page-->", () => page()));
await rm(".ssr", { recursive: true });
