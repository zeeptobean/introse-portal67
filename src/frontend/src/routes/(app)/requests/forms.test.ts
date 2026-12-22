import { it, expect } from "vite-plus/test";
import { formFor, minimumExpiry, cleanFields, decisionLabel, pickupStatus } from "./forms";
import { REQUEST_TYPES } from "#lib/requests";
it("defines all fourteen request forms and incorporates configured evidence", () => {
  expect(REQUEST_TYPES.every((t) => formFor(t).fields.length)).toBe(true);
  const form = formFor("OTHER", [
    {
      code: "OTHER",
      name: "Other",
      category: "Other",
      required_evidence: { fields: ["issue_date"], attachment: true },
    },
  ]);
  expect(form.attachment).toBeTruthy();
  expect(form.fields).toContainEqual({
    name: "issue_date",
    label: "Issue date",
    type: "date",
    required: true,
  });
  expect(formFor("EXAM_POSTPONEMENT").fields.map((f) => f.name)).toContain("exam_date");
  expect(formFor("IT_CERTIFICATE").attachment).toBeTruthy();
});
it("trims evidence without sending empty optional values", () => {
  expect(cleanFields({ issue_date: " 2026-02-10 ", copies: 2, expiry_date: " " })).toEqual({
    issue_date: "2026-02-10",
    copies: "2",
  });
});
it("distinguishes certificate verification from scheduled collection", () => {
  expect(decisionLabel("ENGLISH_CERTIFICATE", "APPROVED")).toBe("Verify and record");
  const r = {
    request_type_code: "OFFICIAL_TRANSCRIPT",
    status: "APPROVED",
    pickup_date: "2026-12-22",
  } as const;
  expect(pickupStatus(r, "2026-12-21")).toContain("scheduled");
  expect(pickupStatus(r, "2026-12-22")).toContain("Ready");
  expect(pickupStatus({ ...r, status: "COMPLETED" }, "2026-12-23")).toBe("");
});

it("requires expiry strictly after issue and preserves date and semester strings", () => {
  expect(minimumExpiry("2028-02-29")).toBe("2028-03-01");
  expect(minimumExpiry("2026-02-31")).toBeUndefined();
  expect(minimumExpiry("2026-02-29")).toBeUndefined();
  expect(minimumExpiry("2026-04-31")).toBeUndefined();
  expect(minimumExpiry("2026-12-31")).toBe("2027-01-01");
  expect(minimumExpiry("")).toBeUndefined();
  expect(minimumExpiry(undefined)).toBeUndefined();
  expect(cleanFields({ semester: "001", amount_vnd: 500, requested_date: "2026-12-31" })).toEqual({
    semester: "001",
    amount_vnd: "500",
    requested_date: "2026-12-31",
  });
});
