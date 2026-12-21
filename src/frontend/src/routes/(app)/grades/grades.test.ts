import { expect, it } from "vite-plus/test";
import { sectionFor, scoreText, gpaText, weightText } from "./grades";
it("distinguishes zero from an unpublished grade", () => {
  expect(scoreText(0)).toBe("0.0");
  expect(scoreText(null)).toBe("Not graded");
  expect(scoreText(10)).toBe("10.0");
});
it("retains the precision of the GPA provided by the server", () => {
  expect(gpaText(3.5)).toBe("3.50");
  expect(gpaText(0)).toBe("0.00");
});
it("distinguishes missing conversions from an ungraded semester", () => {
  expect(gpaText(null, true)).toBe("Unavailable");
  expect(gpaText(null)).toBe("Not graded");
});
it("formats non-integer rubric weights", () => {
  expect(weightText(1250)).toBe("12.5%");
  expect(weightText(3333)).toBe("33.33%");
});
it("maps the exact enrollment to its section even for large ids", () => {
  const rows = [
    { id: "9007199254740992", section_id: "1" },
    { id: "9007199254740993", section_id: "2" },
  ];
  expect(sectionFor("9007199254740993", rows)).toBe("2");
  expect(sectionFor("8", rows)).toBeUndefined();
});
