import { afterEach, expect, it, vi } from "vite-plus/test";
import { uuid } from "./uuid";

const v4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
afterEach(() => {
  vi.unstubAllGlobals();
});
it("creates distinct v4 keys without crypto.randomUUID, as on plain HTTP", () => {
  const source = crypto;
  vi.stubGlobal("crypto", {
    getRandomValues: (bytes: Uint8Array<ArrayBuffer>) => source.getRandomValues(bytes),
  });
  const keys = Array.from({ length: 50 }, uuid);
  for (const key of keys) expect(key).toMatch(v4);
  expect(new Set(keys).size).toBe(50);
});
it("creates a v4 key in secure contexts", () => {
  expect(uuid()).toMatch(v4);
});
