import type { components } from "./api";

declare global {
  namespace App {
    interface Locals {
      user?: components["schemas"]["User"];
    }
  }
}
export {};