import { api } from "#lib/api/client";
import { sleep } from "./registration";

export type EnrollmentAttempt = {
  sectionId: string;
  key: string;
  operationId?: string;
};

type Outcome =
  | { status: "confirmed" }
  | { status: "full" }
  | { status: "rejected"; message: string }
  | { status: "unknown" };

function refused(code?: string | null, message?: string): Outcome {
  if (code === "SECTION_CAPACITY_EXCEEDED") return { status: "full" };
  return { status: "rejected", message: message ?? code ?? "Registration refused." };
}

// Keep the same key until the command is resolved. Once accepted, only poll its operation.
export async function settleEnrollment(attempt: EnrollmentAttempt): Promise<Outcome> {
  try {
    if (!attempt.operationId) {
      const { response, data, error } = await api.POST("/api/registration/sections/register", {
        body: { section_id: attempt.sectionId, idempotency_key: attempt.key },
      });
      if (!data) {
        if ([400, 403, 404, 409].includes(response.status)) {
          return refused(error && "code" in error ? error.code : undefined, error?.error);
        }
        return { status: "unknown" };
      }
      if (data.status === "COMMITTED") return { status: "confirmed" };
      if (data.status === "REJECTED") return refused(data.error_code);
      attempt.operationId = data.operation_id;
    }
    if (!attempt.operationId) return { status: "unknown" };

    for (let i = 0; i < 15; i++) {
      await sleep(700);
      const { data } = await api.GET("/api/registration/operations/{id}", {
        params: { path: { id: attempt.operationId } },
      });
      if (!data) break;
      if (data.status === "COMMITTED") return { status: "confirmed" };
      if (data.status === "REJECTED") return refused(data.error_code);
    }
  } catch {
    // A lost response does not tell us whether the server accepted the command.
  }
  return { status: "unknown" };
}
