<script lang="ts">
  import { campusInterval } from "#lib/academics/calendar";
  import { api } from "#lib/api/client";
  import type { components } from "#lib/api";
  import StatusChip from "../manage/StatusChip.svelte";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import {
    APPEAL_STATUS_LABELS,
    APPEAL_STATUSES,
    APPEAL_REVIEW_STATUSES,
    APPEAL_TONES,
    type GradeAppeal,
    type GradeAppealState,
  } from "../manage/grades-manager";

  type Term = components["schemas"]["Term"];

  let termsError = $state("");
  let appeals = $state<GradeAppeal[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let statusFilter = $state<(typeof APPEAL_STATUSES)[number] | "all">("all");
  let query = $state("");

  // --- appeal window config ---
  let terms = $state<Term[]>([]);
  let windowTermId = $state("");
  let windowOpensAt = $state("");
  let windowClosesAt = $state("");
  let windowStatus = $state<"OPEN" | "CLOSED">("OPEN");
  let windowSaving = $state(false);
  let windowMessage = $state("");
  let windowError = $state("");

  // --- review modal ---
  let detail = $state<GradeAppeal | null>(null);
  let nextStatus = $state<(typeof APPEAL_REVIEW_STATUSES)[number] | "">("");
  const decisions = $derived.by(() => {
    if (detail?.status === "SUBMITTED") return ["UNDER_REVIEW"] as const;
    if (detail?.status === "UNDER_REVIEW") return ["APPROVED", "REJECTED"] as const;
    return [];
  });
  let reason = $state("");
  let actionError = $state("");
  let actionPending = $state(false);

  async function loadAppeals() {
    loading = true;
    loadError = "";
    const { data, error } = await api.GET("/api/grades/appeals");
    if (error || !data) {
      loadError = apiErrorMessage(error, "Could not load grade appeals.");
      appeals = [];
    } else {
      appeals = data;
    }
    loading = false;
  }

  async function loadTerms() {
    termsError = "";
    try {
      const { data, error } = await api.GET("/api/academic/terms");
      terms = data ?? [];
      if (!terms.length) termsError = apiErrorMessage(error, "No semesters available.");
    } catch {
      termsError = "Could not load semesters.";
    }
  }

  $effect(() => {
    void loadAppeals();
    void loadTerms();
  });

  const filtered = $derived(
    appeals.filter((a) => {
      if (statusFilter !== "all" && a.status !== statusFilter) return false;
      const q = query.trim().toLowerCase();
      if (!q) return true;
      return (
        a.component.toLowerCase().includes(q) ||
        a.public_id.toLowerCase().includes(q) ||
        String(a.enrollment_id).includes(q)
      );
    }),
  );

  async function saveWindow(e: SubmitEvent) {
    e.preventDefault();
    windowMessage = "";
    windowError = "";
    if (!windowTermId || !windowOpensAt || !windowClosesAt) {
      windowError = "Term, opening and closing times are required.";
      return;
    }
    if (windowSaving) return;
    windowSaving = true;
    try {
      const { error, response } = await api.PUT("/api/grades/appeal-windows", {
        body: {
          term_id: windowTermId,
          ...campusInterval(windowOpensAt, windowClosesAt),
          status: windowStatus,
        },
      });
      if (error) {
        windowError = apiErrorMessage(error, "Could not save the appeal window.");
        if (response.status === 409) void loadAppeals();
        return;
      }
      windowMessage = "Appeal window saved.";
    } catch (error) {
      windowError = error instanceof Error ? error.message : "Could not save the appeal window.";
    } finally {
      windowSaving = false;
    }
  }

  function openDetail(appeal: GradeAppeal) {
    detail = appeal;
    nextStatus = "";
    reason = "";
    actionError = "";
  }

  function closeDetail() {
    if (actionPending) return;
    detail = null;
    actionError = "";
  }

  async function applyReview(e: SubmitEvent) {
    e.preventDefault();
    const reviewed = detail;
    if (!reviewed || !nextStatus) return;
    const trimmed = reason.trim();
    if (!trimmed) {
      actionError = "A reason is required (the spec requires it for every decision).";
      return;
    }

    actionPending = true;
    actionError = "";
    const { data, error, response } = await api.PATCH("/api/grades/appeals/{id}", {
      params: { path: { id: reviewed.public_id } },
      body: { status: nextStatus, version: reviewed.version, reason: trimmed },
    });
    actionPending = false;

    if (error || !data) {
      actionError = apiErrorMessage(error, "Could not review the appeal.");
      if (response.status === 409) {
        closeDetail();
        void loadAppeals();
      }
      return;
    }

    const state: GradeAppealState = data;
    appeals = appeals.map((a) =>
      a.public_id === reviewed.public_id
        ? { ...a, status: state.status, version: state.version }
        : a,
    );
    closeDetail();
  }
</script>

<svelte:head>
  <title>Grade appeals | Portal67</title>
</svelte:head>

<div class="mb-6 flex items-start justify-between gap-4">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Grade appeals</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      Review student appeals on finalized component scores and configure the appeal window.
    </p>
  </div>
  <button
    onclick={loadAppeals}
    disabled={loading}
    class="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60"
  >
    {loading ? "Refreshing…" : "Refresh"}
  </button>
</div>

<div class="mb-6 rounded-md border border-slate-200 bg-white p-4 shadow-sm">
  <h2 class="text-sm font-semibold text-brand-950">Appeal window</h2>
  <p class="mb-3 text-xs text-slate-500">
    Students can only appeal while the term's window is OPEN. Enter campus time (UTC+7).
  </p>
  {#if termsError}
    <p class="text-sm text-red-700">
      {termsError}
      <button class="underline" onclick={loadTerms}>Retry</button>
    </p>
  {/if}
  <form onsubmit={saveWindow} class="grid grid-cols-1 gap-3 sm:grid-cols-5">
    <label class="block text-xs">
      <span class="mb-1 block font-medium text-slate-600">Term</span>
      <select
        bind:value={windowTermId}
        class="w-full rounded-md border border-slate-300 px-2 py-1.5 text-sm"
      >
        <option value="" disabled>Select term…</option>
        {#each terms as term (term.id)}
          <option value={term.id}>{term.code} — {term.name}</option>
        {/each}
      </select>
    </label>
    <label class="block text-xs">
      <span class="mb-1 block font-medium text-slate-600">Opens</span>
      <input
        type="datetime-local"
        bind:value={windowOpensAt}
        class="w-full rounded-md border border-slate-300 px-2 py-1.5 text-sm"
      />
    </label>
    <label class="block text-xs">
      <span class="mb-1 block font-medium text-slate-600">Closes</span>
      <input
        type="datetime-local"
        bind:value={windowClosesAt}
        class="w-full rounded-md border border-slate-300 px-2 py-1.5 text-sm"
      />
    </label>
    <label class="block text-xs">
      <span class="mb-1 block font-medium text-slate-600">Status</span>
      <select
        bind:value={windowStatus}
        class="w-full rounded-md border border-slate-300 px-2 py-1.5 text-sm"
      >
        <option value="OPEN">Open</option>
        <option value="CLOSED">Closed</option>
      </select>
    </label>
    <div class="flex items-end">
      <button
        type="submit"
        disabled={windowSaving || !terms.length}
        class="w-full rounded-md bg-brand-950 px-3 py-1.5 text-sm font-semibold text-white hover:bg-brand-800 disabled:opacity-60"
      >
        {windowSaving ? "Saving…" : "Save window"}
      </button>
    </div>
  </form>
  {#if windowError}<p class="mt-2 text-xs text-rose-700">{windowError}</p>{/if}
  {#if windowMessage}<p class="mt-2 text-xs text-emerald-700">{windowMessage}</p>{/if}
</div>

<div class="mb-4 flex flex-wrap items-center gap-3">
  <select
    bind:value={statusFilter}
    class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
  >
    <option value="all">All statuses</option>
    {#each APPEAL_STATUSES as status (status)}
      <option value={status}>{APPEAL_STATUS_LABELS[status]}</option>
    {/each}
  </select>
  <input
    type="search"
    bind:value={query}
    placeholder="Search appeal, enrollment or component…"
    class="w-72 rounded-md border border-slate-300 px-3 py-2 text-sm"
  />
</div>

<div class="overflow-hidden rounded-md border border-slate-200 bg-white shadow-sm">
  <table class="w-full text-left text-sm">
    <thead class="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
      <tr>
        <th class="px-4 py-3 font-medium">Appeal</th>
        <th class="px-4 py-3">Enrollment</th>
        <th class="px-4 py-3">Component</th>
        <th class="px-4 py-3">Submitted</th>
        <th class="px-4 py-3">Status</th>
        <th class="px-4 py-3">v</th>
        <th class="px-4 py-3"></th>
      </tr>
    </thead>
    <tbody class="divide-y divide-slate-100">
      {#if loading}
        <tr><td colspan="7" class="px-4 py-10 text-center text-slate-500">Loading…</td></tr>
      {:else if loadError}
        <tr>
          <td colspan="7" class="px-4 py-10 test-center text-slate-600">
            {loadError}
            <button onclick={loadAppeals} class="ml-2 font-medium text-sky-700 hover:underline">
              Retry
            </button>
          </td>
        </tr>
      {:else}
        {#each filtered as appeal (appeal.public_id)}
          <tr class="hover:bg-slate-50">
            <td class="px-4 py-3 font-mono text-xs text-brand-950">
              {appeal.public_id.slice(0, 8)}…
            </td>
            <td class="px-4 py-3">{appeal.enrollment_id}</td>
            <td class="px-4 py-3 text-white text-slate-600">{appeal.component}</td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">
              {formatDateTime(appeal.submitted_at)}
            </td>
            <td class="px-4 py-3">
              <StatusChip
                label={APPEAL_STATUS_LABELS[appeal.status]}
                tone={APPEAL_TONES[appeal.status]}
              />
            </td>
            <td class="px-4 py-3">{appeal.version}</td>
            <td class="px-4 py-3 text-right">
              <button
                onclick={() => openDetail(appeal)}
                class="font-medium text-sky-700 hover:underline"
              >
                Review
              </button>
            </td>
          </tr>
        {:else}
          <tr>
            <td colspan="7" class="px-4 py-10 text-center text-slate-500">No appeals found.</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

{#if detail}
  <div
    class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-slate-900/40 p-4 pt-16"
    role="dialog"
    tabindex="-1"
    aria-modal="true"
    aria-label="Review grade appeal"
    onclick={(e) => {
      if (e.target === e.currentTarget && !actionPending) closeDetail();
    }}
    onkeydown={(e) => e.key === "Escape" && !actionPending && closeDetail()}
  >
    <div class="w-full max-w-xl rounded-lg bg-white shadow-xl">
      <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3">
        <h2 class="text-base font-semibold text-brand-950">Review appeal</h2>
        <button
          onclick={closeDetail}
          disabled={actionPending}
          aria-label="Close"
          class="text-xl text-slate-400 hover:text-slate-600"
        >
          &times;
        </button>
      </div>

      <div class="space-y-4 p-5 text-sm">
        <dl class="grid grid-cols-2 gap-x-4 gap-y-2">
          <div>
            <dt class="text-xs uppercase text-slate-500">Component</dt>
            <dd>{detail.component}</dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-400 text-slate-500">Enrollment</dt>
            <dd>{detail.enrollment_id}</dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-500">Status</dt>
            <dd>
              <StatusChip
                label={APPEAL_STATUS_LABELS[detail.status]}
                tone={APPEAL_TONES[detail.status]}
              /> · v{detail.version}
            </dd>
          </div>
          <div>
            <dt class="text-xs uppercase text-slate-400 text-slate-500">Submitted</dt>
            <dd>{formatDateTime(detail.submitted_at)}</dd>
          </div>
        </dl>

        <div>
          <h3 class="mb-1 font-medium text-slate-700">Student's reason</h3>
          <p class="whitespace-pre-wrap text-slate-600">{detail.reason}</p>
        </div>

        {#if decisions.length}
          <form onsubmit={applyReview} class="space-y-3 border-t border-slate-200 pt-4">
            <label class="block">
              <span class="mb-1 block font-medium text-slate-700">Decision</span>
              <select
                bind:value={nextStatus}
                required
                class="w-full rounded-md border border-slate-300 px-3 py-2"
              >
                <option value="" disabled>Choose a decision…</option>
                {#each decisions as status (status)}
                  <option value={status}>{APPEAL_STATUS_LABELS[status]}</option>
                {/each}
              </select>
            </label>

            <label class="block">
              <span class="mb-1 block font-medium text-slate-700">
                Reason (shown to the student)
              </span>
              <textarea
                bind:value={reason}
                required
                maxlength="1000"
                rows="3"
                class="w-full rounded-md border border-slate-300 px-3 py-2"></textarea>
            </label>

            {#if actionError}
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
                {actionPending ? "Saving…" : "Apply decision"}
              </button>
            </div>
          </form>
        {:else}<p>This appeal has already been reviewed.</p>{/if}
      </div>
    </div>
  </div>
{/if}
