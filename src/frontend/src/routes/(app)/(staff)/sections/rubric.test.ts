import { expect, it } from "vite-plus/test";
import { rowsOf, toComponents, totalPercent, type Row } from "./rubric";

function row(name: string, weight?: number): Row {
  return { name, weight, scored: false };
}
it("converts percentages to basis points", () => {
  const rows = [row(" Midterm ", 33.33), row("Lab", 16.67), row("Final", 50)];
  expect(totalPercent(rows)).toBe(100);
  expect(toComponents(rows)).toEqual([
    { name: "Midterm", weight_basis_points: 3333 },
    { name: "Lab", weight_basis_points: 1667 },
    { name: "Final", weight_basis_points: 5000 },
  ]);
});
it("rejects weights that do not total 100%", () => {
  expect(() => toComponents([row("Midterm", 40), row("Final", 50)])).toThrow(/total 90%/);
  expect(() => toComponents([row("Midterm", 50), row("Final", 60)])).toThrow(/total 110%/);
});
it("rejects blank or repeated names and invalid weights", () => {
  expect(() => toComponents([])).toThrow(/between/);
  expect(() => toComponents([row(" ", 100)])).toThrow(/Name/);
  expect(() => toComponents([row("Final", 50), row("Final ", 50)])).toThrow(/different/);
  for (const weight of [undefined, 0, -1, 101, 33.333])
    expect(() => toComponents([row("Final", weight)])).toThrow(/weight/);
});
it("locks only components that already have scores", () => {
  const rows = rowsOf({
    components: [
      { name: "Final", weight_basis_points: 6000 },
      { name: "Lab", weight_basis_points: 4000 },
    ],
    scores: [{ enrollment_id: "1", component: "Lab", score: 8 }],
  });
  expect(rows).toEqual([
    { name: "Final", weight: 60, scored: false },
    { name: "Lab", weight: 40, scored: true },
  ]);
  expect(rowsOf()).toHaveLength(2);
});
