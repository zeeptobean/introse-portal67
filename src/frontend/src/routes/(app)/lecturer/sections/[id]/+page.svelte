<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { apiErrorMessage, formatDateTime } from "#lib/util";
  import { parseScore, TEACHING_ROLE_LABELS } from "../../lecturer";
  import type {
    GradeRevision,
    GradeSheet,
    RosterEntry,
    Section,
    TeachingRole,
  } from "../../lecturer";

  let { params } = $props();

  let section = $state<Section | null>(null);
  let role = $state<TeachingRole | null>(null);
  let roster = $state<RosterEntry[]>([]);
  let sheet = $state<GradeSheet | null>(null);
  let history = $state<GradeRevision[] | null>(null);
  let showHistory = $state(false);

  /** Draft cell values: enrollment id -> `TOTAL` or component name -> typed score. */
  let draft = $state<Record<string, Record<string, string>>>({});

  let loading = $state(true);
  let loadError = $state("");
  let saving = $state(false);
  let message = $state("");
  let messageKind = $state<"ok" | "err">("ok");

  const hasRubric = $derived(sheet !== null && sheet.components.length > 0);
  const readOnly = $derived(sheet !== null && sheet.status !== "DRAFT");
  const canSubmit = $derived(role === "PRIMARY" && sheet?.status === "DRAFT");

  function setMessage(kind: "ok" | "err", text: string) {
    messageKind = kind;
    message = text;
  }

  /** Tailwind badge classes per sheet status (mirrors the Requests page palette). */
  function statusBadge(status: string): string {
    switch (status.toUpperCase()) {
      case "SUBMITTED":
        return "bg-blue-100 text-blue-800";
      case "APPROVED":
      case "FINALIZED":
        return "bg-emerald-100 text-emerald-800";
      case "RETURNED":
      case "REJECTED":
        return "bg-red-100 text-red-700";
      default:
        return "bg-amber-100 text-amber-800"; // DRAFT etc.
    }
  }

  function initDraft() {
    const next: Record<string, Record<string, string>> = {};
    for (const entry of roster) {
      const cells: Record<string, string> = {};
      if (hasRubric) {
        for (const score of sheet?.scores ?? []) {
          if (String(score.enrollment_id) === String(entry.enrollment_id)) {
            cells[score.component] = String(score.score);
          }
        }
      } else if (entry.score !== null && entry.score !== undefined) {
        cells.TOTAL = String(entry.score);
      }
      next[entry.enrollment_id] = cells;
    }
    draft = next;
  }

  async function load() {
    loading = true;
    loadError = "";
    const [rosterRes, sheetRes, sectionsRes] = await Promise.all([
      api.GET("/api/grades/sections/{id}/grades", {
        params: { path: { id: params.id } },
      }),
      api.GET("/api/grades/sections/{id}/sheet", { params: { path: { id: params.id } } }),
      api.GET("/api/academic/lecturer/sections"),
    ]);

    if (rosterRes.error) {
      loadError = apiErrorMessage(rosterRes.error, "Could not open this gradebook.");
    } else {
      roster = rosterRes.data ?? [];
    }
    if (!sheetRes.error && sheetRes.data) sheet = sheetRes.data;
    if (!sectionsRes.error) {
      section = (sectionsRes.data ?? []).find((s) => s.id === params.id) ?? null;
      role = section?.teaching_role ?? null;
    }
    initDraft();
    loading = false;
  }

  onMount(load);

  /** All non-empty draft cells, parsed; empty list plus an error on bad input. */
  function collectCells() {
    const cells: Array<{ enrollment_id: string; component: string | null; score: number }> = [];
    const invalid: string[] = [];
    for (const entry of roster) {
      const values = draft[entry.enrollment_id] ?? {};
      for (const [component, raw] of Object.entries(values)) {
        if (String(raw).trim() === "") continue;
        const score = parseScore(raw);
        if (score === null) invalid.push(`${entry.full_name} (${component})`);
        else cells.push({ enrollment_id: entry.enrollment_id, component, score });
      }
    }
    return { cells, invalid };
  }

  async function save() {
    message = "";
    const { cells, invalid } = collectCells();
    if (invalid.length) {
      setMessage("err", `Scores must be between 0 and 10 for: ${invalid.join(", ")}.`);
      return;
    }
    if (cells.length === 0) {
      setMessage("err", "No scores to save.");
      return;
    }

    saving = true;
    let error;
    if (hasRubric && sheet) {
      const scores = cells.map(({ enrollment_id, component, score }) => ({
        enrollment_id,
        component: component!,
        score,
      }));
      const res = await api.PUT("/api/grades/sections/{id}", {
        params: { path: { id: params.id } },
        body: { version: sheet.version, scores },
      });
      error = res.error;
      if (!error && res.data) sheet.version = res.data.version;
    } else {
      const grades = cells.map(({ enrollment_id, score }) => ({
        enrollment_id,
        score,
      }));
      const res = await api.PUT("/api/grades/sections/{id}/grades", {
        params: { path: { id: params.id } },
        body: { grades },
      });
      error = res.error;
      if (!error && res.data) {
        roster = res.data ?? roster;
        initDraft();
      }
    }

    setMessage(error ? "err" : "ok", error ? apiErrorMessage(error) : "Scores saved.");
    saving = false;
  }

  async function submitSheet() {
    if (!sheet) return;
    saving = true;
    message = "";
    const { error } = await api.POST("/api/grades/sections/{id}/submit", {
      params: { path: { id: params.id } },
      body: { version: sheet.version },
    });
    setMessage(
      error ? "err" : "ok",
      error ? apiErrorMessage(error) : "Grade sheet submitted for review.",
    );
    saving = false;
    if (!error) await load();
  }

  async function toggleHistory() {
    showHistory = !showHistory;
    if (showHistory && history === null) {
      const { data, error } = await api.GET("/api/grades/sections/{id}/grade-history", {
        params: { path: { id: params.id } },
      });
      history = error ? [] : (data ?? []);
      if (error) setMessage("err", apiErrorMessage(error));
    }
  }
</script>

<div class="min-h-screen bg-slate-50 px-8 py-8 text-slate-900">
  <div class="mx-auto max-w-6xl">
    <a href="/lecturer" class="text-sm font-medium text-blue-700 hover:underline">← My sections</a>

    {#if loading}
      <p class="mt-6 text-slate-500">Loading…</p>
    {:else if loadError}
      <div class="mt-6 rounded-xl border border-red-200 bg-red-50 p-6" role="alert">
        <p class="text-red-700">{loadError}</p>
        <button
          onclick={load}
          class="mt-3 cursor-pointer rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Retry
        </button>
      </div>
    {:else}
      <header class="mt-4 flex items-center gap-3">
        <h1 class="text-3xl font-bold tracking-tight">
          {section ? `${section.course.code} — ${section.section_code}` : `Section ${params.id}`}
        </h1>
        {#if role}
          <span
            class="rounded-full bg-emerald-100 px-3 py-0.5 text-sm font-medium text-emerald-800"
          >
            {TEACHING_ROLE_LABELS[role]}
          </span>
        {/if}
      </header>

      {#if sheet}
        <p class="mt-2 text-slate-600">
          Sheet status:
          <span
            class="ml-1 rounded-full px-2.5 py-0.5 text-sm font-semibold {statusBadge(
              sheet.status,
            )}"
          >
            {sheet.status}
          </span>
          <span class="ml-2 text-sm text-slate-500">· version {sheet.version}</span>
          {#if sheet.return_reason}
            <br />
            <span class="text-sm text-red-700">Feedback from staff: {sheet.return_reason}</span>
          {/if}
        </p>
      {/if}

      {#if message}
        <p
          role={messageKind === "err" ? "alert" : "status"}
          class="mt-4 rounded-lg border px-4 py-3 text-sm {messageKind === 'err'
            ? 'border-red-200 bg-red-50 text-red-700'
            : 'border-emerald-200 bg-emerald-50 text-emerald-800'}"
        >
          {message}
        </p>
      {/if}

      <section class="mt-6 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        {#if hasRubric}
          <div class="overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead>
                <tr class="border-b border-slate-200">
                  <th
                    class="px-5 py-3 text-xs font-semibold tracking-wide text-slate-500 uppercase"
                  >
                    Student
                  </th>
                  {#each sheet?.components as component (component.name)}
                    <th class="px-5 py-3 text-center text-xs font-semibold tracking-wide uppercase">
                      {component.name}
                    </th>
                  {/each}
                </tr>
              </thead>
              <tbody>
                {#each roster as entry (entry.enrollment_id)}
                  <tr class="border-b border-slate-100 last:border-0 hover:bg-slate-50">
                    <td class="px-5 py-3 font-medium">
                      {entry.full_name}
                      <span class="ml-1 text-xs text-slate-400">
                        ({entry.institutional_id ?? "—"})
                      </span>
                    </td>
                    {#each sheet?.components as component (component.name)}
                      <td class="px-5 py-3 text-center">
                        <input
                          type="number"
                          min="0"
                          max="10"
                          step="0.1"
                          aria-label={`Score for ${entry.full_name}, ${component.name}`}
                          disabled={readOnly || saving}
                          bind:value={draft[entry.enrollment_id][component.name]}
                          class="w-24 rounded-lg border border-slate-300 px-2 py-1.5 text-center text-sm focus:border-blue-500 focus:ring-2 focus:ring-blue-200 focus:outline-none"
                        />
                      </td>
                    {/each}
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {:else}
          <div class="overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead>
                <tr class="border-b border-slate-200">
                  <th
                    class="px-5 py-3 text-xs font-semibold tracking-wide text-slate-500 uppercase"
                  >
                    Student
                  </th>
                  <th class="px-5 py-3 text-center text-xs font-semibold tracking-wide uppercase">
                    Total score (0–10)
                  </th>
                  <th class="px-5 py-3 uppercase">Last graded</th>
                </tr>
              </thead>
              <tbody>
                {#each roster as entry (entry.enrollment_id)}
                  <tr class="border-b border-slate-100 last:border-0 hover:bg-slate-50">
                    <td class="px-5 py-3 font-medium">
                      {entry.full_name}
                      <span class="ml-1 text-xs text-slate-400">
                        ({entry.institutional_id ?? "—"})
                      </span>
                    </td>
                    <td class="px-5 py-3 text-center">
                      <input
                        type="number"
                        min="0"
                        max="10"
                        step="0.1"
                        aria-label={`Total score for ${entry.full_name}`}
                        disabled={readOnly || saving}
                        bind:value={draft[entry.enrollment_id].TOTAL}
                        class="w-24 rounded-lg border border-slate-300 px-2 py-1.5 text-center text-sm focus:border-blue-500 focus:ring-2 focus:ring-blue-200 focus:outline-none"
                      />
                    </td>
                    <td class="px-5 py-3 text-slate-600">{formatDateTime(entry.graded_at)}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </section>

      <div class="mt-5 flex flex-wrap items-center gap-3">
        <button
          onclick={save}
          disabled={saving || readOnly}
          class="cursor-pointer rounded-lg bg-slate-900 px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-slate-800 disabled:cursor-default disabled:opacity-60"
        >
          Save scores
        </button>
        {#if canSubmit}
          <button
            onclick={submitSheet}
            disabled={saving}
            class="cursor-pointer rounded-lg bg-blue-700 px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-blue-800 disabled:cursor-default disabled:opacity-60"
          >
            Submit grade sheet
          </button>
        {/if}
        <button
          onclick={toggleHistory}
          class="cursor-pointer rounded-lg border border-slate-300 bg-white px-5 py-2.5 text-sm font-medium hover:bg-slate-50"
        >
          {showHistory ? "Hide" : "Show"} grade history
        </button>
      </div>

      {#if showHistory}
        <h2 class="mt-8 text-xl font-semibold">Grade history</h2>
        <section class="mt-3 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
          {#if history?.length}
            <div class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead>
                  <tr class="border-b border-slate-200">
                    <th
                      class="px-5 py-3 text-xs font-semibold tracking-wide text-slate-500 uppercase"
                    >
                      When
                    </th>
                    <th class="px-5 py-3 uppercase">Student</th>
                    <th class="px-5 py-3 uppercase">Component</th>
                    <th class="px-5 py-3 text-center uppercase">Score</th>
                    <th class="px-5 py-3 px-5 uppercase">By</th>
                  </tr>
                </thead>
                <tbody>
                  {#each history as revision (revision.id)}
                    <tr class="border-b border-slate-100 last:border-0 hover:bg-slate-50">
                      <td class="px-5 py-3 whitespace-nowrap text-slate-600">
                        {formatDateTime(revision.created_at)}
                      </td>
                      <td class="px-5 py-3 font-medium">{revision.full_name}</td>
                      <td class="px-5 py-3 text-slate-600">{revision.component ?? "Total"}</td>
                      <td class="px-5 py-3">
                        <span
                          class="inline-block rounded-full bg-blue-100 px-2.5 py-0.5 font-semibold text-blue-800"
                        >
                          {revision.score}
                        </span>
                      </td>
                      <td class="px-5 py-3 text-slate-600">{revision.graded_by.full_name}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <p class="px-5 py-4 text-slate-500">No recorded revisions yet.</p>
          {/if}
        </section>
      {/if}

      <p class="mt-6 text-xs text-slate-400">
        Grades are saved per version. Only assigned teaching staff can edit this gradebook.
      </p>
    {/if}
  </div>
</div>
