import { expect, it } from "vite-plus/test";
import { accountProfile, numericId, checkPassword, checkWrite } from "./admin";
const policy = { min_password_length: 12, require_digit: true, identifier_limit: 5, ip_limit: 30 };

it("only sends the cohort and track for students", () => {
  expect(accountProfile("  An ", " an@example.test ", "STUDENT", "PROJECT_BASED", 2026)).toEqual({
    full_name: "An",
    email: "an@example.test",
    role: "STUDENT",
    program_track: "PROJECT_BASED",
    cohort: 2026,
  });
  expect(accountProfile("An", "an@example.test", "LECTURER", "STANDARD", 2026)).toEqual({
    full_name: "An",
    email: "an@example.test",
    role: "LECTURER",
  });
});
it.each([1999, 2101, 2025.5, undefined])("rejects invalid cohort %s", (year) => {
  expect(() => accountProfile("An", "an@example.test", "STUDENT", "STANDARD", year)).toThrow(
    /cohort/,
  );
});
it("matches the password policy for trimmed code points, digits and UTF-8 bytes", () => {
  const valid = "a".repeat(11) + "1";
  const same = (value: string) => checkPassword(value, value, policy);
  expect(() => same(valid)).not.toThrow();
  expect(() => same(" ".repeat(12) + "1")).toThrow();
  expect(() => same("a".repeat(12))).toThrow(/digit/);
  expect(() => same("🌍".repeat(6) + "1")).toThrow();
  expect(() => same("🌍".repeat(256) + "1")).toThrow();
  expect(() => checkPassword(valid, "", policy)).toThrow(/match/);
});
it.each(["0", "-1", "1.5", "1e3", "9007199254740993"])(
  "rejects unsafe account or actor ID %s",
  (id) => {
    expect(() => numericId(id)).toThrow();
  },
);
it("handles successful writes without a body and surfaces backend errors", () => {
  expect(() => checkWrite({ response: new Response(null, { status: 201 }) })).not.toThrow();
  expect(() =>
    checkWrite({
      response: new Response(null, { status: 409 }),
      error: { error: "account has changed" },
    }),
  ).toThrow("account has changed");
});
