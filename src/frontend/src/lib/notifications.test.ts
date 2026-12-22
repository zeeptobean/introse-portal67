import { expect, it } from "vite-plus/test";
import { notificationHref } from "./notifications";

it.each([
  ["registration.window.opened", "/register"],
  ["grades.grade_sheet.finalized", "/grades"],
  ["grades.grade_sheet.submitted", "/grades/manage/7"],
  ["grades.grade_sheet.returned", "/lecturer/sections/7"],
  ["affairs.document_request.submitted", "/requests/manage?review=7"],
  ["affairs.document_request.status_changed", "/requests/7"],
  ["affairs.tuition.payment.voided", "/tuition"],
])("opens the record behind %s", (kind, href) => {
  expect(notificationHref(kind, "7")).toBe(href);
});
it("has no destination for kinds without a page", () => {
  expect(notificationHref("grades.grade.orphaned", "7")).toBeUndefined();
  expect(notificationHref("unknown", "7")).toBeUndefined();
});
it("escapes the subject", () => {
  expect(notificationHref("affairs.document_request.decided", "../a?b")).toBe(
    "/requests/..%2Fa%3Fb",
  );
});
