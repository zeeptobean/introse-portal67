import { marked, type Token } from "marked";

/** Single newlines stay visible because existing announcements rely on them. */
export function parse(source: string): Token[] {
  return marked.lexer(source, { gfm: true, breaks: true });
}

/** Allows web, mail and in-portal links. Anything else, such as javascript:, is dropped. */
export function safeHref(href: string): string | undefined {
  try {
    const { protocol } = new URL(href, "https://portal67.invalid");
    return ["http:", "https:", "mailto:"].includes(protocol) ? href : undefined;
  } catch {
    return undefined;
  }
}
