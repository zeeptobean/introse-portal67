import { test, expect } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

const VIEWPORTS = [
  { name: "mobile", width: 375, height: 812 },
  { name: "tablet", width: 768, height: 1024 },
  { name: "desktop", width: 1280, height: 800 },
];

test("sign-in and student portal render without horizontal overflow and pass WCAG 2.1 AA", async ({
  page,
}) => {
  await page.goto("/sign-in");
  for (const vp of VIEWPORTS) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow, `horizontal overflow on /sign-in at ${vp.name}`).toBe(false);
  }
  const signInA11y = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
    .analyze();
  expect(signInA11y.violations).toEqual([]);

  await page.getByLabel("Email", { exact: true }).fill("student1@portal67.test");
  await page.getByLabel("Password", { exact: true }).fill("portal67");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/student(?:\/|$)/);

  for (const route of ["/student", "/student/registration", "/student/results"]) {
    await page.goto(route);
    for (const vp of VIEWPORTS) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth > window.innerWidth,
      );
      expect(overflow, `horizontal overflow on ${route} at ${vp.name}`).toBe(false);
    }
    const a11y = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
      .analyze();
    expect(a11y.violations, `WCAG violations on ${route}`).toEqual([]);
  }
});
