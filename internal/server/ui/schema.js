// The rules, as somebody reads them who wants to set something.
import { el, show, plural, prose, copyButton } from "./dom.js";
import { get } from "./api.js";

const limits = (r) => [
  r.values && `one of ${r.values.join(", ")}`, r.min && `at least ${r.min}`, r.max && `at most ${r.max}`, r.pattern && ["matches ", el("code", {}, r.pattern)],
  r.hasDefault && ["default ", el("code", {}, r.default || "empty")], r.example && ["for example ", el("code", {}, r.example)],
  r.only && `only in ${r.only.join(", ")}`, r.same && "the same everywhere", r.differ && "different everywhere",
].filter(Boolean);

const rule = (r, aim) => el("section", { class: r.path === aim ? "rule aim" : "rule" },
  el("h2", {}, r.path, " ", el("span", { class: "type" }, r.type), r.required && !r.hasDefault && el("span", { class: "tag" }, "required"), r.secret && el("span", { class: "tag navy" }, "secret"), r.deprecated && el("span", { class: "tag yellow" }, "on its way out")),
  r.description && el("p", {}, prose(r.description)),
  r.deprecated && el("p", {}, prose(r.deprecated)),
  limits(r).length > 0 && el("p", { class: "soft" }, limits(r).map((l, i) => [i > 0 && "; ", l])));

const text = (s) => s.rules.map((r) => `${r.path}\t${r.type}\t${r.description ?? ""}`).join("\n");
const extra = { warn: "are reported as a warning", allow: "are fine", refuse: "are a mistake" };

export async function schemaPage(main, aim) {
  const s = await get("schema");
  show(main,
    el("h1", {}, plural(s.rules.length, "rule")),
    el("p", { class: "lead" }, "From ", el("code", {}, s.file), `. Settings without a rule ${extra[s.extra]}.`),
    s.rules.length > 0 && el("div", { class: "bar" }, copyButton("Copy as a list", () => text(s))),
    s.rules.map((r) => rule(r, aim)));
}
