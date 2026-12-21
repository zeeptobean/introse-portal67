<!-- src/routes/academic/grades/+page.s.vue -->
<script lang="ts">
  import { page } from "$app/state";
  import { api } from "#lib/api/client";
  import { goto } from "$app/navigation";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import { isCompleteSummary, type SubmittedSheetSummary } from "./grades-manager";

  let review = page.url.searchParams.get("review");
  let sheets = $state<SubmittedSheetSummary[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let query = $state("");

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
        if (sheet) void goto("/grades/manage/" + sheet.section_id, { replaceState: true });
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
</script>

<svelte:head>
  <title>Grade sheet review | Portal67</title>
</svelte:head>

<div class="mb-6 flex items-start justify-between gap-4">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Grade approvals</h1>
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

<div class="overflow-x-auto rounded-md border border-slate-200 bg-white shadow-sm">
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
            <td class="px-4 py-3 text-slate-600">{sheet.primary_lecturer}</td>
            <td class="px-4 py-3">{sheet.student_count}</td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">
              {formatDateTime(sheet.submitted_at)}
            </td>
            <td class="px-4 py-3">{sheet.version}</td>
            <td class="px-4 py-3 text-right">
              <a
                href={"/grades/manage/" + sheet.section_id}
                class="font-medium text-sky-700 hover:underline"
              >
                Review
              </a>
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
