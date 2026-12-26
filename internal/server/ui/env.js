// One environment: its files in order and what comes out of them.
import { el, show, plural } from "./dom.js";
import { get } from "./api.js";
import { port } from "./app.js";
import { place } from "./findings.js";

const layer = (f, i) => el("li", {},
  el("span", { class: "nr" }, i + 1), el("code", {}, f.name), " ",
  f.error ? el("span", { class: "red" }, f.error) : f.missing ? el("span", { class: f.optional ? "soft" : "red" }, f.optional ? "not there, which is fine" : "missing") : el("span", { class: "soft" }, `${plural(f.values, "value")} that count`));

const line = (v, aim) => el("tr", { class: v.path === aim ? "aim" : null },
  el("th", { scope: "row" }, v.path),
  el("td", {}, v.text === "" ? el("span", { class: "soft" }, "empty") : v.text, v.hides?.map((h) => el("div", { class: "soft" }, "hides ", el("s", {}, h.text || "empty"), " of ", el("code", {}, place(h))))),
  el("td", { class: "soft" }, v.kind), el("td", {}, el("code", {}, place(v))));

export async function envPage(main, name, aim) {
  const { envs } = port.state;
  const e = await get("env", { name: name || envs[0]?.name });
  show(main,
    el("p", { class: "tabs" }, envs.map((x) => el("a", { href: "#/env/" + encodeURIComponent(x.name), "aria-current": x.name === e.name ? "true" : null }, x.name))),
    el("h1", {}, e.name),
    el("p", { class: "lead" }, e.live ? "A live environment: short secrets and addresses of the machine itself are reported." : "Not a live environment.", " Later files lie over earlier ones."),
    el("ol", { class: "layers" }, e.files.map(layer)),
    e.values.length === 0 ? el("p", {}, "Nothing is set here.") : el("div", { class: "scroll" }, el("table", { class: "list" },
      el("thead", {}, el("tr", {}, ["Setting", "Value", "Kind", "From"].map((t) => el("th", { scope: "col" }, t)))),
      el("tbody", {}, e.values.map((v) => line(v, aim))))));
}
