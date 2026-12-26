// Signal flags. Cells of a row with the same flag have the same value; the
// field turns yellow for a warning, and red and yellow for a mistake.
import { svg } from "./dom.js";

const W = 34, H = 22;
const box = (x, y, w, h, c) => svg("rect", { x, y, width: w, height: h, class: c });

// Shapes in navy for the first, second, third ... value of a row.
const shapes = [
  () => [],
  () => [box(W / 2, 0, W / 2, H, "navy")],
  () => [box(0, 0, W, H, "navy"), box(W / 2 - 6, H / 2 - 4, 12, 8, "field")],
  () => [box(0, H / 3, W, H / 3, "navy")],
  () => [box(0, 0, W / 2, H / 2, "navy"), box(W / 2, H / 2, W / 2, H / 2, "navy")],
  () => [box(0, 0, W, H, "navy"), svg("path", { d: `M0 0L${W} ${H}M${W} 0L0 ${H}`, class: "cross" })],
];

export function flag(cell) {
  const kind = cell.level === "bad" ? "bad" : cell.level === "warn" ? "warn" : "";
  const parts = [];
  if (cell.state === "outside") return svg("svg", { viewBox: `0 0 ${W} ${H}`, class: "flag", "aria-hidden": "true" });
  if (cell.state === "unset") parts.push(box(1, 1, W - 2, H - 2, "unset"));
  else {
    parts.push(box(0, 0, W, H, "field"));
    if (kind === "bad") parts.push(svg("path", { d: `M${W} 0V${H}H0z`, class: "red" }));
    else parts.push(...shapes[Math.min((cell.group ?? 1) - 1, shapes.length - 1)]());
    parts.push(box(0.5, 0.5, W - 1, H - 1, cell.state === "default" ? "edge loose" : "edge"));
  }
  if (cell.state === "unset" && kind === "bad") parts.push(svg("path", { d: `M${W} 0V${H}H0z`, class: "red" }));
  return svg("svg", { viewBox: `0 0 ${W} ${H}`, class: "flag " + kind, "aria-hidden": "true" }, parts);
}

// told says in words what a flag shows.
export function told(cell) {
  const wrong = cell.level === "bad" ? ", wrong" : cell.level === "warn" ? ", with a warning" : "";
  return ({ unset: "not set", outside: "does not belong here", default: "default of the schema" }[cell.state] ?? "set") + wrong;
}

export const words = { bad: "wrong", warn: "warning", info: "note" };
