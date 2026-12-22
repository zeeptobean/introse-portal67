<!-- src/routes/staff/requests/+page.svelte -->
<script lang="ts">
  import { untrack } from "svelte";
  import Toast from "#lib/Toast.svelte";
  import Panel from "#lib/Panel.svelte";
  import Editor from "../../(staff)/Editor.svelte";
  import { page } from "$app/state";
  import RevisionEvidence from "../RevisionEvidence.svelte";
  import { api } from "#lib/api/client";
  import StatusBadge from "../../requests/StatusBadge.svelte";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import {
    REQUEST_TYPES,
    REQUEST_STATUSES,
    REQUEST_TYPE_LABELS,
    STATUS_LABELS,
    type RequestStatus,
    type StudentRequest,
  } from "#lib/requests.js";

  import { dateKey } from "#lib/academics/calendar";
  import { decisionLabel, pickupStatus, isCertificate, requiresPickup } from "../forms";
  let pickup = $state(""),
    verified = $state(false),
    typeFilter = $state("all");
  const today = dateKey(new Date());
  let requests = $state<StudentRequest[]>([]);
  let loading = $state(true);
  let loadError = $state("");

  let scope = $state<"queue" | "all">("queue");
  let statusFilter = $state<RequestStatus | "all">("all");
  let query = $state("");

  // --- detail / review modal ---
  let detailId = $state<string | null>(null);
  let detail = $state<StudentRequest | null>(null);
  let detailLoading = $state(false);
  let detailError = $state("");
  let nextStatus = $state<RequestStatus | "">("");
  let confirming = $state(false);
  const needsConfirmation = $derived(
    nextStatus === "REJECTED" || nextStatus === "REQUIRES_INFORMATION",
  );
  let outcome = $state("");
  let reason = $state("");
  let actionError = $state("");
  let actionPending = $state(false);

  const NEXT_STATUSES: Partial<Record<RequestStatus, readonly RequestStatus[]>> = {
    SUBMITTED: ["UNDER_REVIEW"],
    UNDER_REVIEW: ["REQUIRES_INFORMATION", "APPROVED", "REJECTED"],
    APPROVED: ["COMPLETED"],
  };

  const REASON_REQUIRED: readonly RequestStatus[] = [
    "REQUIRES_INFORMATION",
    "APPROVED",
    "REJECTED",
  ];

  async function loadRequests() {
    loading = true;
    loadError = "";

    const { data, error } =
      scope === "queue"
        ? await api.GET("/api/affairs/requests/queue")
        : await api.GET("/api/affairs/requests", {
            params: { query: statusFilter === "all" ? {} : { status: statusFilter } },
          });

    if (error || !data) {
      loadError = apiErrorMessage(error, "Could not load requests.");
      requests = [];
    } else {
      requests = data;
    }
    loading = false;
  }

  $effect(() => {
    void loadRequests();
  });

  // Follow work queue and notification links, including while this page is open.
  $effect(() => {
    const review = page.url.searchParams.get("review");
    if (review) untrack(() => void openDetail(review));
  });

  const filtered = $derived(
    requests.filter((r) => {
      if (typeFilter !== "all" && r.request_type_code !== typeFilter) return false;
      const q = query.trim().toLowerCase();
      if (!q) return true;
      return (
        r.purpose.toLowerCase().includes(q) ||
        (r.tracking_code ?? "").toLowerCase().includes(q) ||
        r.student.full_name.toLowerCase().includes(q)
      );
    }),
  );

  const availableNext = $derived(detail ? (NEXT_STATUSES[detail.status] ?? []) : []);
  const reasonRequired = $derived(
    nextStatus !== "" && REASON_REQUIRED.includes(nextStatus as RequestStatus),
  );

  async function openDetail(id: string) {
    confirming = false;
    outcome = "";
    detailId = id;
    detail = null;
    nextStatus = "";
    reason = "";
    actionError = "";
    detailError = "";
    await loadDetail();
  }

  async function loadDetail() {
    if (!detailId) return;
    const id = detailId;
    detailLoading = true;
    detailError = "";
    try {
      const { data, error } = await api.GET("/api/affairs/requests/{id}", {
        params: { path: { id: detailId } },
      });
      if (detailId !== id) return;
      if (error || !data) {
        detailError = apiErrorMessage(error, "Could not load the request.");
      } else {
        detail = data;
        pickup = today;
        verified = false;
        nextStatus = "";
        reason = "";
      }
    } catch {
      if (detailId === id) detailError = "Could not load the request.";
    } finally {
      if (detailId === id) detailLoading = false;
    }
  }

  function closeDetail() {
    if (actionPending) return;
    detailId = null;
    detail = null;
    actionError = "";
  }

  function startDecision(e: SubmitEvent) {
    e.preventDefault();
    if (needsConfirmation) confirming = true;
    else void applyReview();
  }

  async function applyReview() {
    if (needsConfirmation && !confirming) return;
    if (!detail || !nextStatus || actionPending) return;
    if (nextStatus === "APPROVED" && isCertificate(detail.request_type_code) && !verified) return;
    if (nextStatus === "COMPLETED" && detail.pickup_date && detail.pickup_date > today) {
      actionError = "This request is not ready for collection yet.";
      return;
    }

    const trimmed = reason.trim();
    if (REASON_REQUIRED.includes(nextStatus as RequestStatus) && !trimmed) {
      actionError = "A reason is required for this decision.";
      return;
    }

    actionPending = true;
    actionError = "";

    try {
      const { data, error } = await api.PATCH("/api/affairs/requests/{id}", {
        params: { path: { id: detail.id } },
        body: {
          status: nextStatus as RequestStatus,
          version: detail.version,
          ...(nextStatus === "APPROVED" && requiresPickup(detail.request_type_code)
            ? { pickup_date: pickup }
            : {}),
          ...(trimmed ? { reason: trimmed } : {}),
        },
      });

      if (error || !data) {
        actionError = apiErrorMessage(error, "Could not apply the decision.");
        // A conflict means the request moved on; re-read it so the reviewer sees current state.
        if (error && typeof error === "object" && "version" in error) {
          confirming = false;
          void loadDetail();
        }
        return;
      }

      confirming = false;
      outcome = "Decision saved · " + STATUS_LABELS[data.status];
      if (isCertificate(data.request_type_code)) {
        if (data.status === "APPROVED") outcome = "Certificate verified.";
        if (data.status === "REJECTED")
          outcome = "Certificate rejected. The student can see your feedback.";
      }
      detail = data;
      pickup = today;
      verified = false;
      nextStatus = "";
      reason = "";
      void loadRequests();
    } catch {
      actionError = "Unable to confirm the decision. Refresh the request before retrying.";
    } finally {
      actionPending = false;
    }
  }
</script>

<svelte:head>
  <title>Manage requests | Portal67</title>
</svelte:head>

<div class="mb-6 flex items-start justify-between gap-4">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Manage requests</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      Review student document requests, ask for missing information and record decisions.
    </p>
  </div>
  <button
    onclick={loadRequests}
    disabled={loading}
    class="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60"
  >
    {loading ? "Refreshing…" : "Refresh"}
  </button>
</div>

<div class="mb-4 flex flex-wrap items-center gap-3">
  <div class="flex rounded-md border border-slate-300 bg-white p-0.5 text-sm">
    <button
      onclick={() => (scope = "queue")}
      class="rounded px-3 py-1.5 font-medium {scope === 'queue'
        ? 'bg-brand-950 text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
    >
      Waiting queue
    </button>
    <button
      onclick={() => (scope = "all")}
      class="rounded px-3 py-1.5 font-medium {scope === 'all'
        ? 'bg-brand-950 text-white'
        : 'text-slate-600 hover:bg-slate-100'}"
    >
      All requests
    </button>
  </div>

  {#if scope === "all"}
    <select
      bind:value={statusFilter}
      class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
    >
      <option value="all">All statuses</option>
      {#each REQUEST_STATUSES as status (status)}
        <option value={status}>{STATUS_LABELS[status]}</option>
      {/each}
    </select>
  {/if}

  <select
    aria-label="Filter by request type"
    class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
    bind:value={typeFilter}
  >
    <option value="all">All request types</option>
    {#each REQUEST_TYPES as code}<option value={code}>{REQUEST_TYPE_LABELS[code]}</option>{/each}
  </select>
  <input
    type="search"
    bind:value={query}
    placeholder="Search reference, student or purpose…"
    class="w-72 rounded-md border border-slate-300 px-3 py-2 text-sm"
  />
</div>

<div class="overflow-x-auto rounded-md border border-slate-200 bg-white shadow-sm">
  <table class="w-full text-left text-sm">
    <thead class="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
      <tr>
        <th class="px-4 py-3 font-medium">Reference</th>
        <th class="px-4 py-3">Student</th>
        <th class="px-4 py-3">Request type</th>
        <th class="px-4 py-3">Submitted</th>
        <th class="px-4 py-3">Status</th>
        <th class="px-4 py-3"></th>
      </tr>
    </thead>
    <tbody class="divide-y divide-slate-100">
      {#if loading}
        <tr><td colspan="6" class="px-4 py-10 text-center text-slate-500">Loading…</td></tr>
      {:else if loadError}
        <tr>
          <td colspan="6" class="px-4 py-10 text-centered text-center text-slate-600">
            {loadError}
            <button onclick={loadRequests} class="ml-2 font-medium text-sky-700 hover:underline">
              Retry
            </button>
          </td>
        </tr>
      {:else}
        {#each filtered as r (r.id)}
          <tr class="hover:bg-slate-50">
            <td class="px-4 py-3 font-medium text-brand-950">{r.tracking_code ?? `#${r.id}`}</td>
            <td class="px-4 py-3 text-slate-700">{r.student.full_name}</td>
            <td class="px-4 py-3 text-slate-600">
              {REQUEST_TYPE_LABELS[r.request_type_code]}
            </td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">
              {formatDateTime(r.submitted_at)}
            </td>
            <td class="px-4 py-3">
              <StatusBadge status={r.status} />
              <p class="text-xs text-emerald-800">{pickupStatus(r, today)}</p>
            </td>
            <td class="px-4 py-3 text-right">
              <button
                onclick={() => openDetail(r.id)}
                class="font-medium text-sky-700 hover:underline"
              >
                Review
              </button>
            </td>
          </tr>
        {:else}
          <tr>
            <td colspan="6" class="px-4 py-10 text-center text-slate-500">No requests found.</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

{#if detailId}
  <Panel
    drawer
    title={"Review request " + (detail?.tracking_code ?? "")}
    busy={actionPending}
    onclose={closeDetail}
  >
    <div class="space-y-5 text-sm">
      {#if detailLoading}
        <p class="py-8 text-center text-slate-500">Loading…</p>
      {:else if detailError}
        <div class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
          {detailError}
          <button onclick={loadDetail} class="ml-2 font-medium underline">Retry</button>
        </div>
      {:else if detail}
        <dl class="grid grid-cols-2 gap-x-4 gap-y-2">
          <div>
            <dt class="text-xs uppercase text-slate-500">Student</dt>
            <dd class="text-brand-950">
              {detail.student.full_name} ({detail.student.institutional_id ?? "—"})
            </dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-400 text-slate-500">Type</dt>
            <dd>{REQUEST_TYPE_LABELS[detail.request_type_code]}</dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-500">Status</dt>
            <dd><StatusBadge status={detail.status} /> · v{detail.version}</dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-400 text-slate-500">Updated</dt>
            <dd>{formatDateTime(detail.updated_at)}</dd>
          </div>
        </dl>

        <div>
          <h3 class="mb-1 font-medium text-slate-700">Purpose</h3>
          <p class="whitespace-pre-wrap text-slate-600">{detail.purpose}</p>
        </div>

        {#if detail.staff_reason}
          <div class="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-amber-800">
            Latest staff note: {detail.staff_reason}
          </div>
        {/if}

        {#if detail.revisions?.length}
          <div>
            <h3 class="mb-1 font-medium text-slate-700">Revisions</h3>
            <ol class="space-y-2">
              {#each detail.revisions as rev (rev.revision_number)}
                <li class="rounded-md border border-slate-200 px-3 py-2">
                  <p class="text-xs text-slate-400 text-slate-500">
                    Revision {rev.revision_number} · {formatDateTime(rev.submitted_at)}
                  </p>
                  <p class="whitespace-pre-wrap">{rev.purpose}</p>
                  <RevisionEvidence requestId={detail.id} revision={rev} />
                </li>
              {/each}
            </ol>
          </div>
        {/if}

        {#if detail.history?.length}
          <div>
            <h3 class="mb-1 font-medium text-slate-700">History</h3>
            <ul class="space-y-1">
              {#each detail.history as event (event.id)}
                <li class="text-xs text-slate-500">
                  {formatDateTime(event.created_at)} — {event.actor.full_name}
                  {event.from_status ? `${STATUS_LABELS[event.from_status]} → ` : ""}{STATUS_LABELS[
                    event.to_status
                  ]}
                  {event.reason ? `(${event.reason})` : ""}
                </li>
              {/each}
            </ul>
          </div>
        {/if}

        {#if pickupStatus(detail, today)}<p class="font-medium text-emerald-800">
            {pickupStatus(detail, today)}
          </p>{/if}
        {#if outcome}<Toast message={outcome} onclose={() => (outcome = "")} />{/if}
        {#if availableNext.length}
          <form onsubmit={startDecision} class="space-y-3 border-t border-slate-200 pt-4">
            <label class="block">
              <span class="mb-1 block font-medium text-slate-700">Decision</span>
              <select
                bind:value={nextStatus}
                disabled={actionPending}
                onchange={() => {
                  actionError = "";
                  reason = "";
                  outcome = "";
                }}
                required
                class="w-full rounded-md border border-slate-300 px-3 py-2"
              >
                <option value="" disabled>Choose a next status…</option>
                {#each availableNext as status (status)}
                  <option value={status}>
                    {decisionLabel(detail.request_type_code, status) || STATUS_LABELS[status]}
                  </option>
                {/each}
              </select>
            </label>

            {#if nextStatus === "APPROVED" && requiresPickup(detail.request_type_code)}
              <label class="block">
                Pickup date
                <input
                  type="date"
                  required
                  min={today}
                  bind:value={pickup}
                  class="ml-3 rounded border border-slate-300 p-2"
                />
              </label>
              <p class="text-xs text-slate-600">
                Choose today to mark ready for pickup, or schedule a later collection date.
              </p>
            {:else if nextStatus === "APPROVED" && isCertificate(detail.request_type_code)}
              <label class="flex items-center gap-2">
                <input required type="checkbox" bind:checked={verified} />
                I checked the certificate details and supporting evidence.
              </label>
            {/if}
            {#if reasonRequired && !needsConfirmation}
              <label class="block">
                <span class="mb-1 block font-medium text-slate-700">Reason</span>
                <textarea
                  bind:value={reason}
                  required
                  maxlength="1000"
                  rows="3"
                  placeholder="Explain the decision or ask for missing information…"
                  class="w-full rounded-md border border-slate-300 px-3 py-2"></textarea>
              </label>
            {/if}

            {#if actionError && !confirming}
              <p class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
                {actionError}
              </p>
            {/if}

            <div class="flex justify-end">
              <button
                type="submit"
                disabled={actionPending || !nextStatus}
                class="rounded-md bg-brand-950 px-4 py-2 font-semibold text-white hover:bg-brand-800 disabled:opacity-60"
              >
                {actionPending
                  ? "Saving…"
                  : (nextStatus && decisionLabel(detail.request_type_code, nextStatus)) ||
                    "Apply decision"}
              </button>
            </div>
          </form>
        {:else}
          <p class="rounded-md bg-slate-50 px-3 py-2 text-slate-500">
            This request is {STATUS_LABELS[detail.status].toLowerCase()} and needs no further action.
          </p>
        {/if}
      {/if}
    </div>
    {#if confirming && detail && needsConfirmation}
      {@const reject = nextStatus === "REJECTED"}
      <Editor
        title={reject ? "Reject this request?" : "Ask for more information"}
        description={[detail.tracking_code, detail.student.full_name].join(" · ")}
        submit={reject ? "Reject request" : "Send to student"}
        danger={reject}
        busy={actionPending}
        error={actionError}
        onsave={applyReview}
        onclose={() => {
          confirming = false;
          actionError = "";
        }}
      >
        {#if reject}
          <div class="rounded-lg bg-red-50 p-4 text-red-900">
            <strong>The student sees this reason</strong>
            <p class="mt-1">A rejected request stays in the history and cannot be reopened.</p>
          </div>
        {/if}
        <label>
          {reject ? "Reason, required" : "What does the student need to provide?"}
          <textarea
            required
            maxlength="1000"
            bind:value={reason}
            rows="4"
            class="mt-2 block w-full rounded-md border border-slate-300 p-3"></textarea>
        </label>
      </Editor>
    {/if}
  </Panel>
{/if}
