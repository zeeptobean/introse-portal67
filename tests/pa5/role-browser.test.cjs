// Use a disposable seeded gateway and a local frontend built against it.
const { test, before, after } = require("node:test");
const assert = require("node:assert/strict");
const { chromium } = require("playwright-core");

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
    t.after(() => page.context().close());
    page.setDefaultTimeout(10000);
    await page.goto("/login", { waitUntil: "networkidle" });
    await page.locator('input[type="text"]').fill(id);
    await page.locator('input[type="password"]').fill(process.env.PA5_PASSWORD);
    await page.locator('button[type="submit"]').click();
    await page.waitForURL("**" + routes[0]);
    for (const path of routes) {
      await t.test(path, async () => {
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
        if (path === "/exams") assert.match(body, /CSC13002/);
        for (const width of [375, 768, 1280]) {
          await page.setViewportSize({ width, height: 850 });
          await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
          const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
          assert.ok(overflow <= 0, width + "px viewport overflows by " + overflow);
        }
      });
    }
  });
}
