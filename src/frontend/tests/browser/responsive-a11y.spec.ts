import { test, expect, type Page } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

const VIEWPORTS = [
  { name: "mobile", width: 375, height: 812, a11y: true },
  { name: "tablet", width: 768, height: 1024, a11y: false },
  { name: "desktop", width: 1280, height: 800, a11y: true },
];

async function checkResponsiveAndA11y(page: Page, route: string) {
  await page.goto(route);
  for (const vp of VIEWPORTS) {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow, `horizontal overflow on ${route} at ${vp.name}`).toBe(false);
    if (vp.a11y) {
      const a11y = await new AxeBuilder({ page })
        .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
        .analyze();
      expect(a11y.violations, `WCAG violations on ${route} at ${vp.name}`).toEqual([]);
    }
  }
}

test("sign-in and student portal render without horizontal overflow and pass WCAG 2.1 AA", async ({
  page,
}) => {
  await checkResponsiveAndA11y(page, "/sign-in");

  await page.getByLabel("Student or staff ID", { exact: true }).fill("24120001");
  await page.getByLabel("Password", { exact: true }).fill("portal67");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/student(?:\/|$)/);

  for (const route of ["/student", "/student/registration", "/student/results"]) {
    await checkResponsiveAndA11y(page, route);
  }
});
