<!-- src/routes/academic/grades/+page.s.vue -->
<script lang="ts">
  import { page } from "$app/state";
  import { api } from "#lib/api/client";
  import StatusChip from "./StatusChip.svelte";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import {
    SHEET_STATUS_LABELS,
    enrollmentRows,
    isCompleteSummary,
    type GradeSheet,
    type SubmittedSheetSummary,
  } from "./grades-manager";

  let review = page.url.searchParams.get("review");
  let sheets = $state<SubmittedSheetSummary[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let query = $state("");

  // --- detail / decision modal ---
  let selected = $state<SubmittedSheetSummary | null>(null);
  let detail = $state<GradeSheet | null>(null);
  let detailLoading = $state(false);
  let detailError = $state("");
  let decision = $state<"FINALIZE" | "RETURN" | "">("");
  let reason = $state("");
  let actionError = $state("");
  let actionPending = $state(false);

  async function loadSheets() {
    loading = true;
    loadError = "";
    const { data, error } = await api.GET("/api/grades/sheets/submitted");
    if (error || !data) {
      loadError = apiErrorMessage(error, "Could not load submitted grade sheets.");
      sheets = [];
    } else if (!data.every(isCompleteSummary)) {
      loadError = "The server returned an incomplete grade sheet summary.";
      sheets = [];
    } else {
      sheets = data;
      if (review) {
        const sheet = data.find((row) => row.section_id === review);
        if (sheet) void openDetail(sheet);
        else loadError = "This sheet is no longer waiting for review.";
        review = null;
      }
    }
    loading = false;
  }

  $effect(() => {
    void loadSheets();
  });

  const filtered = $derived(
    sheets.filter((s) => {
      const q = query.trim().toLowerCase();
      if (!q) return true;
      return (
        s.course_code.toLowerCase().includes(q) ||
        s.section_code.toLowerCase().includes(q) ||
        s.primary_lecturer.toLowerCase().includes(q)
      );
    }),
  );

  const rows = $derived(detail ? enrollmentRows(detail) : []);
  let detailRequest = 0;

  async function openDetail(sheet: SubmittedSheetSummary) {
    selected = sheet;
    detail = null;
    decision = "";
    reason = "";
    actionError = "";
    detailError = "";
    detailLoading = true;
    const request = ++detailRequest;
    const { data, error } = await api.GET("/api/grades/sections/{id}/sheet", {
      params: { path: { id: sheet.section_id } },
    });
    if (request !== detailRequest) return;
    detailLoading = false;
    if (error || !data) {
      detailError = apiErrorMessage(error, "Could not load the grade sheet.");
    } else {
      detail = data;
    }
  }

  function closeDetail() {
    if (actionPending) return;
    detailRequest++;
    selected = null;
    detail = null;
    actionError = "";
  }

  async function applyDecision(e: SubmitEvent) {
    e.preventDefault();
    if (!selected || !decision || detail?.status !== "SUBMITTED" || actionPending) return;

    const trimmed = reason.trim();
    if (decision === "RETURN" && !trimmed) {
      actionError = "A reason is required to return the sheet.";
      return;
    }

    actionPending = true;
    actionError = "";

    const { error, response } =
      decision === "FINALIZE"
        ? await api.POST("/api/grades/sections/{id}/finalize", {
            params: { path: { id: selected.section_id } },
            body: { version: detail.version },
          })
        : await api.POST("/api/grades/sections/{id}/return", {
            params: { path: { id: selected.section_id } },
            body: { version: detail.version, reason: trimmed },
          });

    actionPending = false;

    if (error) {
      actionError = apiErrorMessage(error, "Could not apply the decision.");
      // 409: the sheet moved on since it was read — re-read before deciding again.
      if (response.status === 409) {
        void loadSheets();
        void openDetail(selected);
      }
      return;
    }

    closeDetail();
    void loadSheets();
  }
</script>

<svelte:head>
  <title>Grade sheet review | Portal67</title>
</svelte:head>

<div class="mb-6 flex items-start justify-between gap-4">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Grade sheet review</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      Finalize submitted grade sheets or return them to the lecturer for correction.
    </p>
  </div>
  <button
    onclick={loadSheets}
    disabled={loading}
    class="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-60"
  >
    {loading ? "Refreshing…" : "Refresh"}
  </button>
</div>

<div class="mb-4">
  <input
    type="search"
    bind:value={query}
    placeholder="Search course, section or lecturer…"
    class="w-72 rounded-md border border-slate-300 px-3 py-2 text-sm"
  />
</div>

<div class="overflow-hidden rounded-md border border-slate-200 bg-white shadow-sm">
  <table class="w-full text-left text-sm">
    <thead class="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
      <tr>
        <th class="px-4 py-3 font-medium">Section</th>
        <th class="px-4 py-3">Course</th>
        <th class="px-4 py-3">Primary lecturer</th>
        <th class="px-4 py-3">Students</th>
        <th class="px-4 py-3">Submitted</th>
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
            <button onclick={loadSheets} class="ml-2 font-medium text-sky-700 hover:underline">
              Retry
            </button>
          </td>
        </tr>
      {:else}
        {#each filtered as sheet (sheet.section_id)}
          <tr class="hover:bg-slate-50">
            <td class="px-4 py-3 font-medium text-brand-950">{sheet.section_code}</td>
            <td class="px-4 py-3 text-slate-700">{sheet.course_code}</td>
            <td class="px-4 py-3 text-white text-slate-600">{sheet.primary_lecturer}</td>
            <td class="px-4 py-3">{sheet.student_count}</td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">
              {formatDateTime(sheet.submitted_at)}
            </td>
            <td class="px-4 py-3">{sheet.version}</td>
            <td class="px-4 py-3 text-right">
              <button
                onclick={() => openDetail(sheet)}
                class="font-medium text-sky-700 hover:underline"
              >
                Review
              </button>
            </td>
          </tr>
        {:else}
          <tr>
            <td colspan="7" class="px-4 py-10 text-center text-slate-500">
              No submitted grade sheets.
            </td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

{#if selected}
  <div
    class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-slate-900/40 p-4 pt-16"
    role="dialog"
    tabindex="-1"
    aria-modal="true"
    aria-label="Review grade sheet"
    onclick={(e) => {
      if (e.target === e.currentTarget && !actionPending) closeDetail();
    }}
    onkeydown={(e) => e.key === "Escape" && !actionPending && closeDetail()}
  >
    <div class="w-full max-w-2xl rounded-lg bg-white shadow-xl">
      <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3">
        <h2 class="text-base font-semibold text-brand-950">
          {selected.course_code} · {selected.section_code}
        </h2>
        <button
          onclick={closeDetail}
          disabled={actionPending}
          aria-label="Close"
          class="text-xl text-slate-400 hover:text-slate-600"
        >
          &times;
        </button>
      </div>

      <div class="max-h-[70vh] space-y-5 overflow-y-auto p-5 text-sm">
        {#if detailLoading}
          <p class="py-8 text-center text-slate-500">Loading…</p>
        {:else if detailError}
          <div class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
            {detailError}
          </div>
        {:else}
          <dl class="grid grid-cols-2 gap-x-4 gap-y-2">
            <div>
              <dt class="text-xs uppercase text-slate-500">Lecturer</dt>
              <dd>{selected.primary_lecturer}</dd>
            </div>
            <div>
              <dt class="text-xs uppercase text-slate-400 text-slate-500">Students</dt>
              <dd>{selected.student_count}</dd>
            </div>
            {#if detail}
              <div>
                <dt class="text-xs uppercase text-slate-500">Status</dt>
                <dd>
                  <StatusChip label={SHEET_STATUS_LABELS[detail.status]} tone="info" /> · v{detail.version}
                </dd>
              </div>
            {/if}
          </dl>

          {#if detail?.return_reason}
            <div class="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-amber-800">
              Previous return reason: {detail.return_reason}
            </div>
          {/if}

          {#if detail}
            <div>
              <h3 class="mb-1 font-medium text-slate-700">Scores by enrollment</h3>
              <div class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead>
                    <tr>
                      <th>Enrollment</th>
                      {#each detail.components as component (component.name)}
                        <th class="p-2">
                          {component.name} ({component.weight_basis_points / 100}%)
                        </th>
                      {/each}
                      <th>Total / 10</th>
                    </tr>
                  </thead>
                  <tbody>
                    {#each rows as row (row.id)}
                      <tr class="border-t border-slate-100">
                        <th>{row.id}</th>
                        {#each row.scores as score}<td class="p-2">{score ?? "—"}</td>{/each}
                        <td>{row.total?.toFixed(2) ?? "Incomplete"}</td>
                      </tr>
                    {:else}
                      <tr>
                        <td colspan={detail.components.length + 2}>
                          No component scores available.
                        </td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            </div>
          {/if}

          {#if detail?.status !== "SUBMITTED"}
            <p>This sheet is no longer awaiting review.</p>
          {:else}
            <form onsubmit={applyDecision} class="space-y-3 border-t border-slate-200 pt-4">
              <label class="block">
                <span class="mb-1 block font-medium text-slate-700">Decision</span>
                <select
                  bind:value={decision}
                  required
                  class="w-full rounded-md border border-slate-300 px-3 py-2"
                >
                  <option value="" disabled>Choose a decision…</option>
                  <option value="FINALIZE">Finalize (publish)</option>
                  <option value="RETURN">Return for correction</option>
                </select>
              </label>

              {#if decision === "RETURN"}
                <label class="block">
                  <span class="mb-1 block font-medium text-slate-700">Reason</span>
                  <textarea
                    bind:value={reason}
                    required
                    maxlength="1000"
                    rows="3"
                    placeholder="Explain what the lecturer must fix…"
                    class="w-full rounded-md border border-slate-300 px-3 py-2"></textarea>
                </label>
              {/if}

              {#if actionError}
                <p class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
                  {actionError}
                </p>
              {/if}

              <div class="flex justify-end">
                <button
                  type="submit"
                  disabled={actionPending || !decision}
                  class="rounded-md bg-brand-950 px-4 py-2 font-semibold text-white hover:bg-brand-800 disabled:opacity-60"
                >
                  {actionPending ? "Saving…" : "Apply decision"}
                </button>
              </div>
            </form>
          {/if}
        {/if}
      </div>
    </div>
  </div>
{/if}
