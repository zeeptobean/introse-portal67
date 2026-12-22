import type { Schemas } from "../staff";
type Sheet = Schemas["GradeSheet"];
/** Weight is a percentage. Scored components keep their name because the API refuses removal. */
export type Row = { name: string; weight: number | null | undefined; scored: boolean };
export const MAX_COMPONENTS = 25;

export function blankRow(): Row {
  return { name: "", weight: undefined, scored: false };
}
export function rowsOf(sheet?: Pick<Sheet, "components" | "scores">): Row[] {
  if (!sheet?.components.length) return [blankRow(), blankRow()];
  const scored = new Set(sheet.scores.map((s) => s.component));
  return sheet.components.map((c) => ({
    name: c.name,
    weight: c.weight_basis_points / 100,
    scored: scored.has(c.name),
  }));
}
function basisPoints(weight: Row["weight"]) {
  return Math.round((weight ?? 0) * 100);
}
export function totalPercent(rows: Row[]) {
  return rows.reduce((sum, row) => sum + basisPoints(row.weight), 0) / 100;
}
export function toComponents(rows: Row[]): Schemas["GradeComponent"][] {
  if (!rows.length || rows.length > MAX_COMPONENTS)
    throw new Error("Use between 1 and " + MAX_COMPONENTS + " components.");
  const components = rows.map((row) => {
    const name = row.name.trim();
    const points = basisPoints(row.weight);
    if (!name) throw new Error("Name every component.");
    if (points < 1 || points > 10000 || Math.abs((row.weight ?? 0) * 100 - points) > 1e-6)
      throw new Error("Enter a weight from 0.01% to 100% for " + name + ", with up to 2 decimals.");
    return { name, weight_basis_points: points };
  });
  if (new Set(components.map((c) => c.name)).size !== components.length)
    throw new Error("Each component needs a different name.");
  if (totalPercent(rows) !== 100)
    throw new Error("Weights total " + totalPercent(rows) + "%. They must total 100%.");
  return components;
}
