// Everything that is wrong, the worst first, by environment.
import { el, show, plural, field } from "./dom.js";
import { get } from "./api.js";
import { port } from "./app.js";
import { words } from "./flags.js";

const kept = { env: "", notes: false };

export const place = (f) => (f.line ? `${f.file}:${f.line}` : f.file ?? "");

export const findingList = (fs) => el("ol", { class: "findings" }, fs.map((f) => el("li", { class: f.level },
  el("span", { class: "level" }, words[f.level]),
  el("div", {}, el("p", {}, f.path && el("b", {}, f.path), f.path && ": ", f.text),
    el("p", { class: "soft" }, f.env || "several environments", f.file && ", ", el("code", {}, place(f)), ", ", el("a", { href: "#/rules/" + f.code }, f.code))))));

export async function findingsPage(main) {
  const fs = await get("findings");
  const { envs } = port.state;
  if (!envs.some((e) => e.name === kept.env)) kept.env = "";
  const list = el("div"), head = el("h1");
  const fill = () => {
    const mine = fs.filter((f) => !kept.env || !f.env || f.env === kept.env);
    const left = mine.filter((f) => kept.notes || f.level !== "info");
    const notes = mine.filter((f) => f.level === "info").length;
    show(head, left.length ? `${plural(left.filter((f) => f.level === "bad").length, "mistake")}, ${plural(left.filter((f) => f.level === "warn").length, "warning")}` : "Nothing wrong");
    show(list, left.length > 0 && findingList(left), !kept.notes && notes > 0 && el("p", { class: "soft" }, `${plural(notes, "note")} left out.`));
  };
  show(main, head,
    el("p", { class: "lead" }, "The same list as ", el("code", {}, "keelson check"), " writes. It ends with exit code 1 as long as there is a mistake."),
    el("div", { class: "bar" },
      field("Environment", el("select", { id: "env", onchange: (e) => { kept.env = e.target.value; fill(); } }, el("option", { value: "" }, "all"), envs.map((e) => el("option", { value: e.name, selected: e.name === kept.env }, e.name)))),
      el("label", { class: "field" }, el("input", { type: "checkbox", id: "notes", checked: kept.notes, onchange: (e) => { kept.notes = e.target.checked; fill(); } }), "Notes, too")),
    list);
  fill();
}
