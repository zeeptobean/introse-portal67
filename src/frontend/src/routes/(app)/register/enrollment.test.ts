import { beforeEach, expect, it, vi } from "vite-plus/test";
import { settleEnrollment } from "./enrollment";

const api = vi.hoisted(() => ({ POST: vi.fn(), GET: vi.fn() }));
vi.mock("#lib/api/client", () => ({ api }));
vi.mock("./registration", () => ({ sleep: async () => {} }));
const pending = { data: { status: "PENDING", operation_id: "op" } };
const committed = { data: { status: "COMMITTED", operation_id: "op" } };
const attempt = () => ({ sectionId: "10", key: "key" });

beforeEach(() => {
  api.POST.mockReset().mockResolvedValue(pending);
  api.GET.mockReset().mockResolvedValue(pending);
});

it("keeps a timed-out operation and checks it without a second registration", async () => {
  const current = attempt();
  expect(await settleEnrollment(current)).toEqual({ status: "unknown" });
  expect(api.GET).toHaveBeenCalledTimes(15);
  api.GET.mockResolvedValueOnce(committed);
  expect(await settleEnrollment(current)).toEqual({ status: "confirmed" });
  expect(api.GET).toHaveBeenLastCalledWith("/api/registration/operations/{id}", {
    params: { path: { id: "op" } },
  });
  expect(api.POST).toHaveBeenCalledTimes(1);
});

it("does not confirm on a failed poll or a rejection", async () => {
  const current = attempt();
  api.GET.mockResolvedValueOnce({ error: { error: "offline" } }).mockResolvedValueOnce({
    data: { status: "REJECTED", error_code: "FULL" },
  });
  expect(await settleEnrollment(current)).toEqual({ status: "unknown" });
  expect(await settleEnrollment(current)).toEqual({ status: "rejected", message: "FULL" });
});

it("replays the same command after a lost response", async () => {
  api.POST.mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce(committed);
  const current = attempt();
  expect(await settleEnrollment(current)).toEqual({ status: "unknown" });
  expect(await settleEnrollment(current)).toEqual({ status: "confirmed" });
  expect(api.POST.mock.calls[0]).toEqual(api.POST.mock.calls[1]);
  expect(api.GET).not.toHaveBeenCalled();
});

it("distinguishes a full class on immediate and queued refusal", async () => {
  api.POST.mockResolvedValueOnce({
    response: { status: 409 },
    error: { code: "SECTION_CAPACITY_EXCEEDED", error: "Unavailable" },
  });
  expect(await settleEnrollment(attempt())).toEqual({ status: "full" });
  api.GET.mockResolvedValueOnce({
    data: { status: "REJECTED", error_code: "SECTION_CAPACITY_EXCEEDED" },
  });
  expect(await settleEnrollment(attempt())).toEqual({ status: "full" });
});
