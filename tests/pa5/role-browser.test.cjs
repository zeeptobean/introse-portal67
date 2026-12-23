// Use a disposable seeded gateway and a local frontend built against it.
const { test, before, after } = require("node:test");
const assert = require("node:assert/strict");
const { chromium } = require("playwright-core");
const fs = require("node:fs");
const output = process.env.PA5_RESULTS;
const axe = require("axe-core");
if (output) fs.mkdirSync(output, { recursive: true });

let browser;
before(async () => {
  assert.ok(process.env.PA5_PASSWORD, "Set PA5_PASSWORD for the local demo accounts");
  browser = await chromium.launch({ channel: process.env.PA5_CHANNEL || "msedge" });
});
after(async () => browser?.close());

const roles = [
  ["student", "24120001", ["/dashboard", "/schedule", "/exams", "/grades", "/requests", "/tuition", "/register"]],
  ["lecturer", "GV0001", ["/lecturer"]],
  ["staff", "NV0001", ["/work", "/requests/manage", "/tuition/manage"]],
  ["academic staff", "NV0002", ["/work", "/sections", "/windows", "/grades/manage"]],
];
for (const [role, id, routes] of roles) {
  test(role + " sign-in, landing page and responsive navigation", async (t) => {
    const page = await browser.newPage({ baseURL: "http://127.0.0.1:3000" });
    const events = [];
    page.on("response", r => {
      const url = new URL(r.url());
      if (url.pathname.startsWith("/api/")) events.push([Date.now(), r.request().method(), url.pathname, r.status()]);
    });
    async function capture(name) {
      if (!output) return;
      fs.writeFileSync(output + "/" + name + ".network.json", JSON.stringify(events));
      await page.screenshot({ path: output + "/" + name + ".png", fullPage: true,
        mask: [page.locator("input")] });
    }
    t.after(() => page.context().close());
    page.setDefaultTimeout(10000);
    await page.goto("/login", { waitUntil: "networkidle" });
    if (role === "student") {
      await page.getByRole("button", { name: "Show password" }).click();
      await page.getByRole("button", { name: "Hide password" }).click();
    }
    await page.locator('input[type="text"]').fill(id);
    await page.locator('input[type="password"]').fill(process.env.PA5_PASSWORD);
    await page.locator('button[type="submit"]').click();
    try {
      await page.waitForURL("**" + routes[0]);
      // Finish the initial grade request before the reload installs its response listener.
      if (role === "student") await page.getByText("Credits earned", { exact: true }).waitFor();
    } catch (error) {
      await capture(role + "-login-failed");
      throw error;
    }
    for (const path of routes) {
      await t.test(path, async (route) => {
        const name = role + path.replaceAll("/", "-");
        events.length = 0;
        route.after(() => capture(name));
        await page.setViewportSize({ width: 1280, height: 850 });
        const results = path === "/dashboard" ? page.waitForResponse(
          r => new URL(r.url()).pathname === "/api/grades/me/results"
        ).then(r => r.json()).catch(() => null) : null;
        const response = await page.goto(path, { waitUntil: "networkidle" });
        assert.equal(response.status(), 200);
        assert.equal(new URL(page.url()).pathname, path);
        const body = await page.locator("body").innerText();
        assert.ok(body.trim().length > 0, "The page is blank");
        assert.equal(await page.locator('input[type="password"]').count(), 0);
        assert.doesNotMatch(body, /Internal Server Error|Dashboard content coming soon|Access denied/i);
        if (path === "/dashboard") {
          for (const label of ["Today", "Announcements", "Pending requests", "Full schedule", "Cumulative GPA", "Credits earned"]) {
            assert.ok(body.includes(label), label);
          }
        }
        if (results) {
          if (process.env.PA5_RUN_ID) assert.ok(body.includes("PA5 " + process.env.PA5_RUN_ID), "Student cannot see the new announcement");
          const report = await results;
          assert.ok(report, "Today did not load the grade report");
          const text = body.replace(/\s+/g, " ");
          assert.ok(text.includes("Credits earned " + report.earned_credits));
          if (report.cumulative_gpa != null) assert.ok(text.includes(report.cumulative_gpa.toFixed(2) + " on the 4-point scale"));
        }
        if (path === "/exams") {
          assert.match(body, /CSC13002/);
          assert.match(body, /MTH00003/);
          assert.match(body, /Conflicts with/i);
        }
        await route.test("TC-34 keyboard and axe", async () => {
          await page.keyboard.press("Tab");
          assert.ok(await page.evaluate(() => document.activeElement !== document.body));
          await page.addScriptTag({ content: axe.source });
          const violations = await page.evaluate(async () => {
            const audit = await window.axe.run({ runOnly: { type: "tag", values: ["wcag2a","wcag2aa","wcag21a","wcag21aa"] } });
            return audit.violations.map(v => ({ rule: v.id, impact: v.impact, targets: v.nodes.map(n => n.target) }));
          });
          if (output) fs.writeFileSync(output + "/" + name + ".axe.json", JSON.stringify(violations));
          assert.deepEqual(violations.map(v => v.rule), []);
        });
        for (const width of [375, 768, 1280]) {
          await page.setViewportSize({ width, height: 850 });
          await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
          const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
          assert.ok(overflow <= 0, width + "px viewport overflows by " + overflow);
        }
      });
    }
    if (role === "student") {
      await t.test("notification name includes the visible unread count", async () => {
        let count = 0;
        await page.route("**/api/notifications/mine", route => route.fulfill({
          json: Array.from({ length: count }, (_, i) => ({
            event_id: String(i), message: "Demo", occurred_at: "2026-01-01T12:00:00Z",
          })),
        }));
        const selector = "[data-notifications] summary";
        const bell = page.locator(selector);
        // Chromium exposes summary as a disclosure triangle, omitted from Playwright's ARIA snapshot.
        const session = await page.context().newCDPSession(page);
        for (const [unread, badge] of [[0, ""], [1, "1"], [99, "99"], [100, "99+"]]) {
          count = unread;
          await page.reload({ waitUntil: "networkidle" });
          assert.equal((await bell.innerText()).trim(), badge);
          const name = badge ? `Notifications, ${badge} unread` : "Notifications";
          const { root } = await session.send("DOM.getDocument");
          const { nodeId } = await session.send("DOM.querySelector", { nodeId: root.nodeId, selector });
          const { nodes } = await session.send("Accessibility.getPartialAXTree", { nodeId, fetchRelatives: false });
          assert.equal(nodes[0].name.value, name);
          await page.addScriptTag({ content: axe.source });
          const failures = await bell.evaluate(async element => {
            const audit = await window.axe.run(element, {
              runOnly: { type: "rule", values: ["svg-img-alt", "label-content-name-mismatch"] },
            });
            return audit.violations.flatMap(v => v.nodes.map(n => n.failureSummary));
          });
          assert.deepEqual(failures, []);
          await bell.press("Enter");
          await page.getByRole("heading", { name: "Notifications" }).waitFor();
          await bell.press("Enter");
        }
      });
    }
    if (role === "lecturer") {
      await t.test("teaching conflicts and empty gradebooks", async () => {
        const gradebook = code => page.getByRole("link", {
          name: "Open gradebook for " + code + " section 01 · 2026-2",
        });
        const warning = code => page.getByText(
          "Conflicts with " + code + " section 01 on Mon, periods 3–5.", { exact: true }
        );
        await warning("CSC10003").waitFor();
        await warning("CSC13002").waitFor();
        const other = await gradebook("CSC13002").getAttribute("href");
        const course = page.getByRole("combobox", { name: "Course", exact: true });
        const option = course.locator("option").filter({ hasText: "CSC10003" });
        await course.selectOption(await option.getAttribute("value"));
        await gradebook("CSC13002").waitFor({ state: "detached" });
        await warning("CSC13002").waitFor();
        await gradebook("CSC10003").click();
        const empty = page.getByText("No students enrolled in this section.", { exact: true });
        await empty.waitFor();
        const save = page.getByRole("button", { name: "Save scores" });
        assert.ok(await save.isDisabled());
        await page.getByRole("button", { name: "Show grade history" }).click();
        await page.getByRole("heading", { name: "Grade history" }).waitFor();
        // Exercise both roster variants even if the demo section has no grading rubric.
        const sheet = "**/api/grades/sections/*/sheet";
        const rubric = { components: [{ name: "Final", weight_basis_points: 10000 }], scores: [], version: 1 };
        await page.route(sheet, route => route.fulfill({ json: { ...rubric, status: "DRAFT" } }));
        await page.reload({ waitUntil: "networkidle" });
        await empty.waitFor();
        assert.ok(await save.isDisabled());
        assert.ok(await page.getByRole("button", { name: "Submit grade sheet" }).isDisabled());
        await page.unroute(sheet);
        await page.getByRole("combobox", { name: "Switch section" }).selectOption(other.split("/").at(-1));
        await page.waitForURL("**" + other);
        await page.getByRole("heading", { name: "CSC13002 · 01" }).waitFor();
        assert.ok(await save.isEnabled());
        const score = page.getByRole("spinbutton").first();
        assert.ok(await score.isEnabled());
        await page.route(sheet, route => route.fulfill({ json: { ...rubric, status: "SUBMITTED" } }));
        await page.reload({ waitUntil: "networkidle" });
        await page.getByText("SUBMITTED", { exact: true }).waitFor();
        assert.ok(await score.isDisabled());
        assert.ok(await save.isDisabled());
      });
    }
  });
}
