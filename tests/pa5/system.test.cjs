const { test, before, after } = require("node:test");
const assert = require("node:assert/strict");
const { chromium } = require("playwright-core");
const path = require("node:path");

let browser;
before(async () => {
  assert.ok(process.env.PA5_PASSWORD && process.env.PA5_RESULTS);
  browser = await chromium.launch({ channel: process.env.PA5_CHANNEL || "msedge" });
});
after(async () => browser?.close());

function scenario(name, check) {
  test(name, async t => {
    const page = await browser.newPage({ baseURL: "http://127.0.0.1:3000" });
    page.setDefaultTimeout(12000);
    t.after(async () => {
      try {
        await page.screenshot({path:path.join(process.env.PA5_RESULTS,name+".png"),mask:[page.locator("input[type=password]")]});
      } finally { await page.context().close(); }
    });
    await check(page);
  });
}

async function login(page, valid=true) {
  await page.goto("/login",{waitUntil:"networkidle"});
  await page.locator("input[type=text]").fill("24120001");
  await page.locator("input[type=password]").fill(valid ? process.env.PA5_PASSWORD : "incorrect-fixture");
  const response = page.waitForResponse(r=>r.url().endsWith("/api/auth/login") && r.request().method()==="POST");
  await page.locator("button[type=submit]").click();
  assert.equal((await response).status(),valid ? 200 : 401);
  if (valid) await page.waitForURL("**/dashboard");
}

scenario("UC-01-main", async page => {
  await login(page);
  await page.getByRole("heading",{name:"Today", exact:true}).waitFor();
  await page.getByText("Credits earned",{exact:true}).first().waitFor();
});
scenario("UC-01-invalid-password", async page => {
  await login(page,false);
  await page.locator('[role="alert"]').filter({hasText:/\S/}).first().waitFor();
  assert.equal(new URL(page.url()).pathname,"/login");
  assert.equal(await page.evaluate(()=>localStorage.getItem("access_token")),null);
});

for (const match of [true,false]) {
  scenario(match ? "UC-02-main" : "UC-02-no-results",async page => {
    await login(page);
    await page.goto("/register",{waitUntil:"networkidle"});
    const row = page.locator("tbody tr").filter({hasText:"CSC13002"});
    await row.first().waitFor();
    await page.locator('input[type="search"]').first().fill(match ? "CSC13002" : "PA5-NONEXISTENT-999");
    if (match) {
      const results = page.locator("table").filter({has:page.getByText("Seats",{exact:true})}).locator("tbody tr");
      await results.first().waitFor();
      assert.ok((await results.allInnerTexts()).every(text=>text.includes("CSC13002")));
      assert.match(await row.first().innerText(),/\d+ of \d+/);
    } else {
      await page.getByText("No results",{exact:true}).first().waitFor();
      assert.equal(await row.count(),0);
    }
  });
}
