<script lang="ts">
  import { STATUS_LABELS, type RequestStatus } from "#lib/requests.js";

  let { status }: { status: RequestStatus } = $props();

  const classes: Record<RequestStatus, string> = {
    SUBMITTED: "bg-sky-50 text-sky-700 ring-sky-200",
    UNDER_REVIEW: "bg-indigo-50 text-indigo-700 ring-indigo-200",
    REQUIRES_INFORMATION: "bg-amber-50 text-amber-800 ring-amber-200",
    APPROVED: "bg-emerald-50 text-emerald-700 ring-emerald-200",
    COMPLETED: "bg-teal-50 text-teal-700 ring-teal-200",
    REJECTED: "bg-rose-50 text-rose-700 ring-rose-200",
  };
</script>

<span
  class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset {classes[
    status
  ]}"
>
  {STATUS_LABELS[status]}
</span>
