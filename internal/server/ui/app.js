// Finds the page for the address and draws it again when a file changes.
import { el, show } from "./dom.js";
import { get, listen } from "./api.js";
import { boardPage } from "./board.js";
import { findingsPage } from "./findings.js";
import { envPage } from "./env.js";
import { schemaPage } from "./schema.js";
import { tryPage } from "./try.js";
import { rulesPage } from "./rules.js";
import { aboutPage } from "./about.js";

export const port = { state: { envs: [], levels: {} }, version: "" };

const pages = [
  ["board", "Board", boardPage],
  ["findings", "Findings", findingsPage],
  ["env", "Environments", envPage],
  ["schema", "Schema", schemaPage],
  ["try", "Try", tryPage],
  ["rules", "Rules", rulesPage],
  ["about", "About", aboutPage],
];

const $ = (id) => document.getElementById(id);
const main = $("main");
let online = true, trouble = "";

function notice() {
  const text = !online ? "The server does not answer. Trying again." : trouble || (port.state.error ? `The schema could not be read again, this is the state before: ${port.state.error}` : "");
  $("notice").textContent = text;
  $("notice").hidden = !text;
}

function frame(name) {
  show($("ship"), port.state.name);
  show($("nav"), pages.map(([id, title]) => el("a", { href: "#/" + id, "aria-current": id === name ? "page" : null }, title)));
  show($("foot"), `keelson ${port.version}`, port.mode === "demo" ? ", showing a made-up project" : "", ". Secrets never leave the server.");
}

// The address is #/page/argument/argument; arguments may hold anything.
async function draw(moved) {
  const [name, ...args] = location.hash.replace(/^#\/?/, "").split("/").map((s) => { try { return decodeURIComponent(s); } catch { return s; } });
  const page = pages.find(([id]) => id === name) ?? pages[0];
  frame(page[0]);
  document.title = `${page[1]} - keelson`;
  trouble = "";
  try {
    await page[2](main, ...args);
  } catch (e) {
    trouble = e.message;
    if (moved) show(main);
  }
  notice();
  if (!moved) return;
  const at = main.querySelector(".aim");
  if (at) at.scrollIntoView({ block: "center" });
  else scrollTo(0, 0);
}

async function load() {
  const m = await get("meta");
  Object.assign(port, { state: m.state, version: m.version, mode: m.mode });
}

addEventListener("hashchange", () => { draw(true); main.focus({ preventScroll: true }); });
try {
  await load();
  await draw(true);
} catch (e) {
  trouble = e.message;
  notice();
}
listen(async (state) => {
  if (state.count === port.state.count && state.read === port.state.read) return;
  await load();
  // A text that is being written is not taken away.
  if (location.hash.startsWith("#/try")) { frame("try"); notice(); } else draw(false);
}, (ok) => { online = ok; notice(); });
