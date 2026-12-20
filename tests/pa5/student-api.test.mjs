// Run against Portal67's local seeded gateway with PA5_PASSWORD set.
import assert from "node:assert/strict";
import { after, before, test } from "node:test";

const sessions = [];
let student;

async function request(path, token, body) {
  const response = await fetch("http://127.0.0.1:8080/api/" + path, {
    method: body ? "POST" : "GET",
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
