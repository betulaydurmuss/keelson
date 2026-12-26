// The board: every setting in every environment, as hoists of flags.
import { el, show, plural, hint, unhint, field } from "./dom.js";
import { get } from "./api.js";
import { port } from "./app.js";
import { flag, told } from "./flags.js";

const views = { all: ["All settings", () => true], apart: ["That differ or are missing", (r) => r.state !== "same"], wrong: ["With warnings or mistakes", (r) => r.level === "bad" || r.level === "warn"] };
const kept = { view: "all", text: "" };

const link = (...parts) => "#/" + parts.map(encodeURIComponent).join("/");

function cell(row, c) {
  const text = c.state === "unset" ? "not set" : c.state === "outside" ? "" : c.text === "" ? "empty" : c.text;
  const tell = (e) => hint(e, `${row.path} in ${c.env}: ${told(c)}`, c.text && c.text, c.mark && `The same letter stands for the same hidden value.`, c.file && `${c.file}, line ${c.line}`);
  const inside = [flag(c), el("span", { class: c.state === "set" && c.text !== "" ? "value" : "value soft" }, text, c.mark && el("b", { class: "mark" }, " ", c.mark))];
  return el("td", { "data-env": c.env }, c.state === "set"
    ? el("a", { href: link("env", c.env, row.path), "aria-label": `${c.env}: ${text} ${c.mark ?? ""}, ${told(c)}`, onpointermove: tell, onpointerleave: unhint, onfocus: tell, onblur: unhint }, inside)
    : el("span", { class: "hung", title: c.state === "default" ? "default of the schema" : null }, inside));
}

const row = (r) => el("tr", {},
  el("th", { scope: "row" }, r.rule ? el("a", { href: link("schema", r.rule) }, r.path) : [r.path, " ", el("small", {}, "no rule")]),
  r.cells.map((c) => cell(r, c)));

const legend = () => el("ul", { class: "legend", "aria-label": "Flags" }, [
  [{ state: "set", group: 1 }, "one value"], [{ state: "set", group: 2 }, "another value"], [{ state: "set", group: 3 }, "a third"], [{ state: "default", group: 1 }, "default of the schema"],
  [{ state: "unset" }, "not set"], [{ state: "set", group: 1, level: "warn" }, "warning"], [{ state: "set", level: "bad" }, "wrong"],
].map(([c, text]) => el("li", {}, flag(c), text)));

export async function boardPage(main) {
  const rows = await get("board");
  const { envs, levels } = port.state;
  const body = el("tbody"), none = el("p", { class: "soft", hidden: true }, "No setting is left with this filter.");
  const fill = () => {
    const q = kept.text.toLowerCase();
    const left = rows.filter((r) => views[kept.view][1](r) && (r.path.toLowerCase().includes(q) || r.cells.some((c) => c.text?.toLowerCase().includes(q))));
    show(body, left.map(row));
    none.hidden = left.length > 0;
    table.hidden = left.length === 0;
  };
  const table = el("table", { class: "board" },
    el("thead", {}, el("tr", {}, el("th", { scope: "col" }, "Setting"), envs.map((e) => el("th", { scope: "col" }, el("a", { href: link("env", e.name) }, e.name), e.live && [" ", el("small", {}, "live")])))), body);
  const apart = rows.filter((r) => r.state !== "same").length;
  const pick = el("select", { id: "view", onchange: (e) => { kept.view = e.target.value; fill(); } }, Object.entries(views).map(([id, [title]]) => el("option", { value: id, selected: id === kept.view }, title)));
  show(main,
    el("h1", {}, levels.bad ? `${plural(levels.bad, "mistake")} in ${plural(envs.length, "environment")}` : `${plural(envs.length, "environment")}, nothing wrong`),
    el("p", { class: "lead" }, `${plural(rows.length, "setting")}, of which ${apart} ${apart === 1 ? "is" : "are"} not the same everywhere. `, (levels.bad || levels.warn) ? el("a", { href: "#/findings" }, "Read the findings") : null),
    el("div", { class: "bar" }, field("Show", pick), field("Find", el("input", { type: "search", id: "find", value: kept.text, placeholder: "name or value", oninput: (e) => { kept.text = e.target.value; fill(); } }))),
    legend(), table, none);
  fill();
}
