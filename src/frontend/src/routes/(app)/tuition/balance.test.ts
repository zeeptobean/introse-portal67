import { expect, it } from "vite-plus/test";
import { tuitionBalance } from "./balance";

it.each([
  [125000, "Amount due", "125,000 ₫"],
  [0, "Nothing due", "0 ₫"],
  [-25000, "Credit", "25,000 ₫"],
] as const)("explains a signed balance of %i without relying on color", (value, label, amount) => {
  expect(tuitionBalance(value)).toMatchObject({ label, amount });
});
