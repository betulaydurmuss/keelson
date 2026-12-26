// A text is checked while it is written, without a file.
import { el, show, plural, field } from "./dom.js";
import { post } from "./api.js";
import { port } from "./app.js";
import { findingList } from "./findings.js";

const samples = {
  env: "# paste a file here\nSESSION_SECRET=changeme\nSEED_DATA=yes\nLOG=debug\n",
  yaml: "server:\n  port: \"8080\"\n  timeout: 5 minutes\nlog:\n  level: verbose\n",
  toml: "[server]\nport = 99999\ntimeout = \"5m\"\n",
  json: "{\n  \"server\": {\"port\": true}\n}\n",
};
const kept = { env: "", format: "env", text: samples.env };
let turn = 0;

export async function tryPage(main) {
  const { envs } = port.state;
  if (!envs.some((e) => e.name === kept.env)) kept.env = envs.at(-1)?.name ?? "";
  const out = el("div", { class: "answer", "aria-live": "polite" });
  const area = el("textarea", { id: "text", rows: 16, spellcheck: "false", "aria-label": "Text to check", oninput: () => { kept.text = area.value; later(); } });
  area.value = kept.text;
  const check = async () => {
    const mine = ++turn;
    try {
      const { findings, values } = await post("try", kept);
      if (mine !== turn) return;
      const wrong = findings.filter((f) => f.level !== "info" && f.code !== "missing");
      const missing = findings.filter((f) => f.code === "missing");
      show(out,
        el("h2", {}, wrong.length ? plural(wrong.length, "thing") + " to look at" : "What is there is right"),
        wrong.length > 0 && findingList(wrong),
        missing.length > 0 && el("p", {}, el("b", {}, "Not set here: "), missing.map((f) => f.path).join(", "), "."),
        el("p", { class: "soft" }, `${plural(values.length, "setting")} read.`));
      for (const b of out.querySelectorAll("code")) b.textContent = b.textContent.replace("this text:", "line ");
    } catch (e) {
      if (mine === turn) show(out, el("p", { class: "red" }, e.message));
    }
  };
  let timer = 0;
  const later = () => { clearTimeout(timer); timer = setTimeout(check, 200); };
  const swap = (e) => {
    if (kept.text === samples[kept.format] || kept.text.trim() === "") area.value = kept.text = samples[e.target.value];
    kept.format = e.target.value;
    check();
  };
  show(main,
    el("h1", {}, "Try a text"),
    el("p", { class: "lead" }, "It is checked in memory against the schema and stored nowhere."),
    el("div", { class: "bar" },
      field("As", el("select", { id: "env", onchange: (e) => { kept.env = e.target.value; check(); } }, envs.map((e) => el("option", { value: e.name, selected: e.name === kept.env }, e.name)))),
      field("Format", el("select", { id: "format", onchange: swap }, Object.keys(samples).map((f) => el("option", { value: f, selected: f === kept.format }, f === "env" ? ".env" : f.toUpperCase()))))),
    el("div", { class: "halves" }, area, out));
  await check();
}
