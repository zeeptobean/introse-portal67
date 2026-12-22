// Run against Portal67's local seeded gateway with PA5_PASSWORD set.
import assert from "node:assert/strict";
import { after, before, test } from "node:test";

const sessions = [];
let student;

async function request(path, token, body, method = body ? "POST" : "GET") {
  const response = await fetch("http://127.0.0.1:8080/api/" + path, {
    method,
    redirect: "error",
    headers: {
      ...(body && { "Content-Type": "application/json" }),
      ...(token && { Authorization: "Bearer " + token }),
    },
    body: body && JSON.stringify(body),
    signal: AbortSignal.timeout(10000),
  });
  return response;
}

async function login(identifier) {
  const response = await request("auth/login", null, {
    identifier, password: process.env.PA5_PASSWORD,
  });
  assert.equal(response.status, 200);
  const session = await response.json();
  sessions.push(session);
  return session;
}

before(async () => {
  assert.ok(process.env.PA5_PASSWORD, "Set PA5_PASSWORD to the local seed password");
  student = await login("24120001");
});

after(async () => {
  for (const session of sessions) {
    const res = await request("auth/logout", session.access_token, {
      refresh_token: session.refresh_token,
    });
    assert.ok(res.ok, "logout failed");
  }
});

test("TC-01 checks all three seeded roles and their current user", async () => {
  for (const [session, role] of [
    [student, "STUDENT"], [await login("GV0001"), "LECTURER"], [await login("NV0001"), "AFFAIRS_STAFF"],
  ]) {
    assert.equal(session.user.role, role);
    const me = await request("auth/me", session.access_token);
    assert.equal(me.status, 200);
    assert.equal((await me.json()).id, session.user.id);
  }
});

test("TC-02 normalizes institutional IDs under FR-01", async () => {
  assert.equal((await login("  24120001  ")).user.id, student.user.id);
  assert.equal((await login(" gv0001 ")).user.institutional_id, "GV0001");
});

// The PA04 email expectation extends FR-01. Report the mismatch separately.
test("TC-02 accepts the case-normalized student email in PA04", async () => {
  assert.equal((await login("  STUDENT1@PORTAL67.TEST  ")).user.id, student.user.id);
});

test("TC-04 returns the same sign-in error for both invalid fixtures", async () => {
  const messages = [];
  for (const identifier of ["24120001", "PA5_UNKNOWN"]) {
    const res = await request("auth/login", null, { identifier, password: "invalid-fixture" });
    assert.equal(res.status, 401);
    const { error } = await res.json();
    assert.ok(error);
    messages.push(error);
  }
  assert.equal(messages[0], messages[1]);
});

test("TC-06 protects student results and the staff review queue", async () => {
  assert.equal((await request("grades/me/results")).status, 401);
  assert.equal((await request("affairs/requests/queue", student.access_token)).status, 403);
});

test("TC-08 filters the seeded course catalog and returns meeting details", async () => {
  const res = await request("registration/sections?q=CSC13002&kind=course", student.access_token);
  assert.equal(res.status, 200);
  const sections = await res.json();
  assert.ok(sections.length > 0);
  assert.ok(sections.every(s => s.course.code === "CSC13002" && s.course.kind === "course"));
  assert.ok(sections.some(s => s.schedules.some(m => m.classroom.room_code && m.start_period > 0)));
});

for (const [id, status, title] of [
  ["GV0001", 403, "TC-10 rejects a lecturer before section lookup"],
  ["24120001", 404, "TC-11 rejects a nonexistent section for a student"],
]) {
  test(title, async () => {
    const session = id === "24120001" ? student : await login(id);
    const res = await request("registration/sections/register", session.access_token, {
      section_id: "9223372036854775807", idempotency_key: crypto.randomUUID(),
    });
    assert.equal(res.status, status);
  });
}

test("TC-26 lists the student's requests and retrieves their history", async () => {
  const list = await request("affairs/requests/mine", student.access_token);
  assert.equal(list.status, 200);
  const rows = await list.json();
  assert.ok(rows.length > 0);
  const detail = await request("affairs/requests/" + rows[0].id, student.access_token);
  assert.equal(detail.status, 200);
  const item = await detail.json();
  assert.equal(item.status, rows[0].status);
  assert.equal(item.student.id, student.user.id);
  assert.ok(item.history.length > 0);
});

test("F04 shows both sides of the seeded examination conflict", async () => {
  const res = await request("registration/me/exams", student.access_token);
  assert.equal(res.status, 200);
  const exams = await res.json();
  const a = exams.find(e => e.course_code === "CSC13002");
  const b = exams.find(e => e.course_code === "MTH00003");
  assert.ok(a.conflicts_with.includes(b.id));
  assert.ok(b.conflicts_with.includes(a.id));
});

async function readStudent(path) {
  const res = await request(path, student.access_token);
  assert.equal(res.status, 200, path);
  return res.json();
}

for (const path of [
  "auth/me", "registration/me/timetable", "registration/me/exams",
  "affairs/me/tuition", "affairs/requests/mine", "academic/lecturer/sections",
  "affairs/requests/queue", "admin/accounts",
]) {
  test("TC-06 anonymous access is rejected for " + path, async () => {
    assert.equal((await request(path)).status, 401);
  });
}

for (const path of ["academic/lecturer/sections", "admin/accounts", "grades/sheets/submitted"]) {
  test("TC-06 student cannot access " + path, async () => {
    assert.equal((await request(path, student.access_token)).status, 403);
  });
}

test("TC-07 Today can load announcements and pending request sources", async () => {
  for (const path of ["affairs/announcements", "affairs/requests/mine"]) {
    const rows = await readStudent(path);
    assert.ok(Array.isArray(rows));
    assert.equal(new Set(rows.map(row => row.id)).size, rows.length);
  }
});

test("TC-22 grade report exposes earned credits and optional four-point GPA", async () => {
  const report = await readStudent("grades/me/results");
  assert.ok(Array.isArray(report.terms));
  for (const row of [report, ...report.terms]) {
    assert.ok(Number.isInteger(row.earned_credits) && row.earned_credits >= 0);
  }
  const gpa = report.cumulative_gpa;
  assert.ok(gpa === null || (Number.isFinite(gpa) && gpa >= 0 && gpa <= 4));
});

test("TC-30/31 tuition excludes voids and reconciles term and student totals", async () => {
  const bill = await readStudent("affairs/me/tuition");
  assert.equal(bill.student.id, student.user.id);
  assert.ok(bill.terms.length > 0);
  let charged = 0, paid = 0, voids = 0;
  for (const term of bill.terms) {
    const fees = term.charges.reduce((sum, row) => sum + row.amount_vnd, 0);
    let payments = 0;
    for (const payment of term.payments) {
      assert.ok(["recorded", "voided"].includes(payment.status));
      if (payment.status === "recorded") payments += payment.amount_vnd;
      else voids++;
    }
    assert.equal(term.charged_vnd, fees);
    assert.equal(term.paid_vnd, payments);
    assert.equal(term.balance_vnd, fees - payments);
    charged += fees;
    paid += payments;
  }
  assert.ok(voids > 0, "Seed a voided payment to exercise this case");
  assert.equal(bill.charged_vnd, charged);
  assert.equal(bill.paid_vnd, paid);
  assert.equal(bill.balance_vnd, charged - paid);
});

// These writes run only on the disposable stack launched by run-all.
if (process.env.PA5_DEMO_WRITES === "1") {
  test("TC-33 staff publishes an announcement for the student dashboard", async () => {
    const staff = await login("NV0001");
    const title = "PA5 " + process.env.PA5_RUN_ID;
    const res = await request("affairs/announcements", staff.access_token, {
      title, body_markdown: "**Regression check**", audience_type: "GLOBAL",
    });
    assert.equal(res.status, 201);
    const posts = await readStudent("affairs/announcements");
    assert.equal(posts.filter(p => p.title === title).length, 1);
  });

  test("TC-25/27/32/42 request, clarification, approval and notification", async () => {
    const staff = await login("NV0001");
    const base = "affairs/requests";
    const created = await request(base, student.access_token, {
      request_type_code: "OFFICIAL_TRANSCRIPT", purpose: "PA5 " + crypto.randomUUID(),
      idempotency_key: crypto.randomUUID(),
    });
    assert.equal(created.status, 201);
    const { id } = await created.json();
    const path = base + "/" + id;
    const review = async (status, version) => {
      const res = await request(path, staff.access_token, { status, version, reason: "PA5 verification" }, "PATCH");
      assert.equal(res.status, 200, status);
    };
    await review("UNDER_REVIEW", 1);
    await review("REQUIRES_INFORMATION", 2);
    const revision = await request(path, student.access_token, { purpose: "Updated evidence", version: 3 }, "PUT");
    assert.equal(revision.status, 200);
    await review("UNDER_REVIEW", 4);
    await review("APPROVED", 5);
    await review("COMPLETED", 6);
    const item = await readStudent(path);
    assert.equal(item.status, "COMPLETED");
    assert.equal(item.history.length, 7);
    const deadline = Date.now() + 30000;
    while (Date.now() < deadline) {
      const rows = await readStudent("affairs/notifications/mine");
      const hits = rows.filter(n => n.subject_id === String(id) && n.kind === "affairs.document_request.status_changed");
      if (hits.length) {
        assert.equal(new Set(hits.map(n => n.event_id)).size, hits.length);
        const mark = "affairs/notifications/" + hits[0].event_id + "/read";
        const res = await request(mark, student.access_token, undefined, "PATCH");
        assert.equal(res.status, 200);
        assert.ok((await res.json()).read_at);
        return;
      }
      await new Promise(resolve => setTimeout(resolve, 1000));
    }
    assert.fail("Missing notification for request " + id);
  });
}
