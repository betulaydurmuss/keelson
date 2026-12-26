// Facts about the project and the program.
import { el, show, plural, day } from "./dom.js";
import { port } from "./app.js";

const fact = (k, ...v) => [el("dt", {}, k), el("dd", {}, v)];

export function aboutPage(main) {
  const { state } = port;
  show(main,
    el("h1", {}, "About"),
    el("p", { class: "lead" }, "keelson reads the settings of all environments, checks them against one schema and shows where they drift apart. It changes no file and sends nothing."),
    el("dl", { class: "facts" }, fact("Project", state.name), fact("Schema", state.schema), fact("Environments", state.envs.map((e) => e.name + (e.live ? " (live)" : "")).join(", ")),
      fact("Read", `${plural(state.count, "time")}, last on ${day(state.read)} at ${new Date(state.read).toLocaleTimeString("en-GB")}`), fact("Version", port.version)),
    el("h2", {}, "Secrets"),
    el("p", {}, "Values of settings that are secret by their rule or by their name, and passwords in addresses, are replaced before they leave the server. Letters tell whether two hidden values of a setting are equal."),
    el("h2", {}, "In a pipeline"),
    el("pre", {}, "keelson check -strict\nkeelson check -env prod -stdin env < rendered.env\nkeelson drift -format markdown >> summary.md"));
}
