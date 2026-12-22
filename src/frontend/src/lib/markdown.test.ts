import { render } from "svelte/server";
import { expect, it } from "vite-plus/test";
import Markdown from "./Markdown.svelte";
import { safeHref } from "./markdown";

function html(source: string) {
  return render(Markdown, { props: { source } }).body.replace(/<!--.*?-->/g, "");
}
it("renders the formatting staff use in announcements", () => {
  const out = html(
    "# Notice\n\n**Bold** and *soft* `code`\nnext line\n\n- one\n- two\n\n3. three\n\n[Portal](https://example.com)",
  );
  expect(out).toMatch(/<h4[^>]*>\s*Notice\s*<\/h4>/);
  expect(out).toContain("<strong>Bold</strong>");
  expect(out).toContain("<em>soft</em>");
  expect(out).toMatch(/<code[^>]*>code<\/code>/);
  expect(out).toContain("<br");
  expect(out).toMatch(/<ul[^>]*>.*one.*two.*<\/ul>/s);
  expect(out).toMatch(/<ol[^>]*start="3"/);
  expect(out).toContain('href="https://example.com"');
});
it("renders tables", () => {
  const out = html("| Room | Seats |\n| --- | --- |\n| B204 | 60 |");
  expect(out).toMatch(/<th[^>]*>Room<\/th>/);
  expect(out).toMatch(/<td[^>]*>B204<\/td>/);
});
it("shows raw HTML as text and never emits unsafe links", () => {
  const out = html(
    "<script>alert(1)</script>\n\nHi <img src=x onerror=alert(1)>\n\n[bad](javascript:alert(1)) ![logo](https://example.com/a.png)",
  );
  expect(out).not.toMatch(/<script|<img/);
  expect(out).toContain("&lt;script");
  expect(out).not.toContain("href=");
  expect(out).toContain("bad");
  expect(out).toContain("logo");
});
it("does not double escape text", () => {
  expect(html("Q&A: 1 < 2 \\*")).toMatch(/Q&amp;A: 1 &lt; 2 \*/);
  expect(html("`a<b`")).toContain("a&lt;b</code>");
});
it("filters link schemes", () => {
  expect(safeHref("/register")).toBe("/register");
  expect(safeHref("mailto:a@example.com")).toBe("mailto:a@example.com");
  expect(safeHref(" JaVaScRiPt:alert(1)")).toBeUndefined();
  expect(safeHref("java\nscript:alert(1)")).toBeUndefined();
  expect(safeHref("data:text/html,x")).toBeUndefined();
});
