# Portal67 test design (PA4)

**Status:** Planned. These tables define partitions and rules; no result has been observed.<br>
**Sources:** [PA2 §6 and business rules](../../pa/PA2/T02-PA2.pdf), [PA3 design](../../pa/PA3/T02-PA3.pdf), [seed data](test-data.md).

## Equivalence partitions and boundary values

Use campus time (Asia/Ho_Chi_Minh). Convert UTC fixtures before comparing times. Vary one input per run.

| Input | Accepted | Rejected or special case | Cases |
|---|---|---|---|
| Login | Trim and normalize case. Allow attempts 5 per identifier and 30 per IP in 15 minutes | Attempts 6 and 31 return 429. Repeat after reset | TC-01–05 |
| Seats | 0, 38 or 39 taken of 40 | 40/40 full. Race 1, 2 and 50 requests for one seat and 50 for zero | TC-09, TC-14–15 |
| Registration | Matching OPEN window from opening inclusive until closing exclusive | Before opening, at closing or suspended. Drop ends at drop_deadline exclusive. Compare each instant with one second earlier | TC-12, TC-28 |
| Meetings | 07:30–09:10 followed by 09:10, or no common meeting date | 09:09, identical or nested times trigger an advisory | TC-16, TC-18 |
| Scores | 0.0, 0.1, 9.9, 10.0 | −0.1, 10.1, 8.25, nonnumeric, empty batch or repeated enrollment | TC-19–21 |
| Letter and points | F=0, D=1, C=2, B=3, A=3.5, A+=4 | Compare 4, 5, 6.5, 8 and 9 against 0.01 below each in the conversion unit. Zero graded credits gives unavailable. 3.125 rounds to 3.13 | TC-22 |
| Grade sheet | Complete Draft, primary lecturer, weights 100% | Missing score, TA, 99% or 101%. Staff can return Submitted to Draft with a comment or finalize | TC-23–24 |
| Requests | 14 types, trimmed purpose and comment of 1 or 1000 Unicode characters | Unknown type, blank or 1001 characters. Reject stale version | TC-25–27, TC-42 |
| Setup | Credits and capacity ≥1, end after start, opening before closing | Try 0 and 1, equal times and +1 minute. Lower capacity from 31 to 29 with 30 active. Retain students and block new seats until below limit | TC-28–29 |
| Tuition | Integer 1–1000000000 VND, date up to 60 s ahead | Try 0, maximum +1, +59/+61 s, description lengths 0/1/200/201. Exclude voided payments | TC-30–31 |

## Decision tables

Read each row from left to right. Each numbered rule is a separate run with all preceding checks satisfied. See [case specifications](test-cases.md#case-specifications) for response details.

| PA04 table | Rules in evaluation order | Cases in rule order |
|---|---|---|
| DT-1 Register | R1 inactive/wrong role, R2 missing section, R3 window closed, R4 same section, R5 same course, R6 full, R7 clash, R8 eligible | TC-10, TC-11, TC-12, TC-13 twice, TC-14, TC-16, TC-09 |
| DT-2 Drop | R1 other owner, R2 outside window, R3 already dropped, R4 graded, R5 active and ungraded | TC-17, TC-12, TC-17 for R3–R5 |
| DT-3 Save grades | R1 wrong role, R2 invalid batch, R3 missing section, R4 unassigned, R5 locked, R6 inactive enrollment, R7 save changes once | TC-20, TC-19, TC-20 for R3–R6, TC-21 |
| DT-4 Decide request | R1 wrong role 403, R2 invalid decision 400, R3 invalid comment 400, R4 missing 404, R5 stale 409, R6 valid 200 | TC-27 |
| DT-5 Login | R1 throttled 429, R2 unknown and R3 wrong password share 401, R4 inactive 403, R5 active 200 | TC-03, TC-04 twice, TC-05, TC-01 |
| DT-6 Payment | R1 wrong role 403, R2 empty and R3 invalid 400, R4 missing 404, R5 voided 409, R6 update 200, R7 void 200 and recompute | TC-31 |
| DT-7 Access | R1 own data, R2 foreign request, R3 foreign drop, R4 staff route, R5 student grade edit, R6 unassigned lecturer, R7 lecturer registration, R8 staff queue, R9 staff grade edit, R10 no valid session | TC-06 |

## Conflicting expectations in PA04

Use §4.2 for the working expectations below, then §4.1 where no detailed case exists. Confirm disputed outcomes with the BA before acceptance.

- TC-09 and TC-16 specify 202 followed by COMMITTED and a nonblocking warning. DT-1 lists 201 and a blocking 409.
- TC-06 and TC-17 specify 403 for foreign records. DT-2 and DT-7 list 404. Never return private content.
- TC-19 accepts one decimal. §3.1 permits two. TC-20 distinguishes 403 for finalized edits from 409 for submitted sheets.
- TC-29 lists weekdays 2–8 while §3.1 lists 1–7. Capture results for 1 and 8 separately.
- TC-25 rejects INVALID_TYPE despite its placement in the valid column. TC-30 uses 200 characters for descriptions while §3.1 also mentions 500.
