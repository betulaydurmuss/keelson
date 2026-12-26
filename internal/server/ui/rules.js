// What is looked for, why, and what to do about it.
import { el, show, plural } from "./dom.js";
import { get } from "./api.js";
import { port } from "./app.js";

const titles = { bad: "Mistakes", warn: "Warnings", info: "Notes" };

export async function rulesPage(main, aim) {
  const codes = await get("codes");
  const found = await get("findings");
  const count = (code) => found.filter((f) => f.code === code).length;
  show(main,
    el("h1", {}, plural(codes.length, "rule")),
    el("p", { class: "lead" }, "Mistakes make ", el("code", {}, "keelson check"), " fail, warnings only with ", el("code", {}, "-strict"), `. The number says how often ${port.state.name} breaks a rule.`),
    Object.entries(titles).map(([level, title]) => [el("h2", {}, title), el("dl", { class: "codes" }, codes.filter((c) => c.level === level).map((c) => el("div", { class: c.code === aim ? "aim" : null },
      el("dt", {}, c.title, count(c.code) > 0 && el("span", { class: "count " + level }, count(c.code)), el("code", { class: "soft" }, c.code)),
      el("dd", {}, c.why, " ", c.fix))))]));
}
