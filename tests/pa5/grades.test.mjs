import test from "node:test";
import assert from "node:assert/strict";
import { submissionProblem } from "../../src/frontend/src/routes/(app)/lecturer/lecturer.ts";

const roster = [{ enrollment_id: "1", full_name: "Demo Student" }];
function check(raw, saved = Number(raw), weight = 10000, students = roster) {
  return submissionProblem({
    components: [{ name: "Final", weight_basis_points: weight }],
    scores: [{ enrollment_id: "1", component: "Final", score: saved }],
  }, students, { "1": { Final: raw } });
}

for (const value of ["0.0", "8.2", "10.0"]) {
  test("TC-19 accepts saved score " + value, () => assert.equal(check(value), ""));
}
for (const value of ["", " ", "NaN", "Infinity", "-0.1", "8.25", "10.1"]) {
  test("TC-19 blocks submission of " + JSON.stringify(value), () => {
    assert.match(check(value), /Enter a score/);
  });
}
test("TC-23 requires saved changes, complete weights and a roster", () => {
  assert.match(check("8.2", 8), /Save/);
  for (const weight of [9999, 10001]) assert.match(check("8", 8, weight), /100%/);
  assert.match(check("8", 8, 10000, []), /no students/);
});
test("TC-23 one missing score blocks the whole roster", () => {
  const students = [...roster, { enrollment_id: "2", full_name: "Second Student" }];
  assert.match(check("8", 8, 10000, students), /Second Student/);
});
