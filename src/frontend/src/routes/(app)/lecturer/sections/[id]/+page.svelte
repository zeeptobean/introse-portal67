<script lang="ts">
  import { weightText } from "../../../grades/grades";
  import { goto } from "$app/navigation";
  import Toast from "#lib/Toast.svelte";
  import type { PageProps } from "./$types";
  import { api } from "#lib/api/client";
  import { apiErrorMessage, formatDateTime } from "#lib/util";
  import Editor from "../../../(staff)/Editor.svelte";
  import {
    submissionProblem,
    type DraftScores,
    parseScore,
    TEACHING_ROLE_LABELS,
  } from "../../lecturer";
  import type {
    GradeRevision,
    GradeSheet,
    RosterEntry,
    Section,
    TeachingRole,
  } from "../../lecturer";

  let { params }: PageProps = $props();
  let assigned = $state<Section[]>([]);
  let dirty = $state(false);
  let confirming = $state(false);
  let submitError = $state("");

  let section = $state<Section | null>(null);
  let role = $state<TeachingRole | null>(null);
  let roster = $state<RosterEntry[]>([]);
  let sheet = $state<GradeSheet | null>(null);
  let history = $state<GradeRevision[] | null>(null);
  let showHistory = $state(false);

  /** Draft cell values: enrollment id -> `TOTAL` or component name -> typed score. */
  let draft = $state<DraftScores>({});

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

  async function load(id: string) {
    section = null;
    role = null;
    sheet = null;
    roster = [];
    history = null;
    showHistory = false;
    confirming = false;
    dirty = false;
    message = "";
    loading = true;
    loadError = "";
    try {
      const [rosterRes, sheetRes, sectionsRes] = await Promise.all([
        api.GET("/api/grades/sections/{id}/grades", {
          params: { path: { id } },
        }),
        api.GET("/api/grades/sections/{id}/sheet", { params: { path: { id } } }),
        api.GET("/api/academic/lecturer/sections"),
      ]);

      if (id !== params.id) return;
      if (rosterRes.error) {
        loadError = apiErrorMessage(rosterRes.error, "Could not open this gradebook.");
      } else {
        roster = rosterRes.data ?? [];
      }
      if (!sheetRes.error && sheetRes.data) sheet = sheetRes.data;
      if (!sectionsRes.error) {
        assigned = sectionsRes.data ?? [];
        section = assigned.find((s) => s.id === id) ?? null;
        role = section?.teaching_role ?? null;
      }
      initDraft();
    } catch {
      if (id === params.id) loadError = "Could not open this gradebook.";
    } finally {
      if (id === params.id) loading = false;
    }
  }

  $effect(() => {
    void load(params.id);
  });

  /** All non-empty draft cells, parsed; empty list plus an error on bad input. */
  function collectCells() {
    const cells: Array<{ enrollment_id: string; component: string | null; score: number }> = [];
    const invalid: string[] = [];
    for (const entry of roster) {
      const values = draft[entry.enrollment_id] ?? {};
      for (const [component, raw] of Object.entries(values)) {
        if (raw == null || String(raw).trim() === "") continue;
        const score = parseScore(String(raw));
        if (score === null || score !== Number(raw))
          invalid.push(`${entry.full_name} (${component})`);
        else cells.push({ enrollment_id: entry.enrollment_id, component, score });
      }
    }
    return { cells, invalid };
  }

  async function save() {
    message = "";
    const { cells, invalid } = collectCells();
    if (invalid.length) {
      setMessage(
        "err",
        `Scores must be between 0 and 10 with at most one decimal place for: ${invalid.join(", ")}.`,
      );
      return;
    }
    if (
      hasRubric &&
      sheet?.scores.some(
        ({ enrollment_id, component }) =>
          String(draft[enrollment_id]?.[component] ?? "").trim() === "",
      )
    ) {
      setMessage(
        "err",
        "A saved score cannot be cleared. Enter its replacement or reload the gradebook.",
      );
      return;
    }
    if (cells.length === 0) {
      setMessage("err", "No scores to save.");
      return;
    }

    const sectionId = params.id;
    saving = true;
    try {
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
        if (sectionId !== params.id) return;
        error = res.error;
        if (!error && res.data) {
          sheet.version = res.data.version;
          sheet.scores = scores;
          history = null;
          showHistory = false;
        }
      } else {
        const grades = cells.map(({ enrollment_id, score }) => ({
          enrollment_id,
          score,
        }));
        const res = await api.PUT("/api/grades/sections/{id}/grades", {
          params: { path: { id: params.id } },
          body: { grades },
        });
        if (sectionId !== params.id) return;
        error = res.error;
        if (!error && res.data) {
          roster = res.data ?? roster;
          initDraft();
        }
      }

      if (!error) dirty = false;
      setMessage(error ? "err" : "ok", error ? apiErrorMessage(error) : "Scores saved.");
    } catch {
      setMessage("err", "Could not confirm the save. Reload the gradebook before submitting.");
    } finally {
      saving = false;
    }
  }

  function reviewSubmission() {
    if (!sheet || !canSubmit || saving) return;
    const problem = submissionProblem(sheet, roster, draft);
    if (problem) return setMessage("err", problem);
    message = "";
    submitError = "";
    confirming = true;
  }

  async function submitSheet() {
    if (!confirming || !sheet || !canSubmit || saving) return;
    const submitting = sheet;
    submitError = submissionProblem(sheet, roster, draft);
    if (submitError) return;
    saving = true;
    try {
      message = "";
      const { data, error } = await api.POST("/api/grades/sections/{id}/submit", {
        params: { path: { id: params.id } },
        body: { version: sheet.version },
      });
      if (sheet !== submitting) return;
      if (error || !data) {
        submitError = apiErrorMessage(
          error,
          "Could not confirm submission. Reload to check the sheet status.",
        );
        return;
      }
      confirming = false;
      sheet.status = data.status;
      sheet.version = data.version;
      setMessage("ok", "Grade sheet submitted for review.");
    } catch {
      submitError = "Could not confirm submission. Reload to check the latest sheet status.";
    } finally {
      saving = false;
    }
  }

  async function toggleHistory() {
    showHistory = !showHistory;
    if (showHistory && history === null) {
      const id = params.id;
      const { data, error } = await api.GET("/api/grades/sections/{id}/grade-history", {
        params: { path: { id: params.id } },
      });
      if (id !== params.id) return;
      history = error ? [] : (data ?? []);
      if (error) setMessage("err", apiErrorMessage(error));
    }
  }
</script>

<svelte:head>
  <title>Gradebook | Portal67</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 px-8 py-8 text-slate-900">
  <div class="mx-auto max-w-6xl">
    <a href="/lecturer" class="text-sm font-medium text-blue-700 hover:underline">← My sections</a>

    {#if loading}
      <p class="mt-6 text-slate-500">Loading…</p>
    {:else if loadError}
      <div class="mt-6 rounded-xl border border-red-200 bg-red-50 p-6" role="alert">
        <p class="text-red-700">{loadError}</p>
        <button
          onclick={() => load(params.id)}
          class="mt-3 cursor-pointer rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Retry
        </button>
      </div>
    {:else}
      {#if assigned.length > 1}
        <label class="mt-4 block text-sm font-medium">
          Switch section
          <select
            class="mt-1 block max-w-full rounded-md border border-slate-300 bg-white px-3 py-2"
            value={params.id}
            disabled={saving || dirty}
            onchange={(event) => goto("/lecturer/sections/" + event.currentTarget.value)}
          >
            {#each assigned as option (option.id)}
              <option value={option.id}>
                {option.course.code} · {option.section_code} · {option.term.name}
              </option>
            {/each}
          </select>
        </label>
        {#if dirty}<p class="mt-2 text-sm text-slate-600">
            Save your changes before switching sections.
          </p>{/if}
      {/if}
      <header class="mt-4 flex flex-wrap items-center gap-3">
        <h1 class="text-3xl font-bold tracking-tight">
          {section ? `${section.course.code} · ${section.section_code}` : `Section ${params.id}`}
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

      {#if message}<Toast
          {message}
          error={messageKind === "err"}
          onclose={() => (message = "")}
        />{/if}

      <section class="mt-6 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
        {#if roster.length === 0}
          <p role="status" class="px-5 py-6 text-sm text-slate-600">
            No students enrolled in this section.
          </p>
        {:else if hasRubric}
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
                      {component.name} ({weightText(component.weight_basis_points)})
                    </th>
                  {/each}
                </tr>
              </thead>
              <tbody>
                {#each roster as entry (entry.enrollment_id)}
                  <tr class="border-b border-slate-100 last:border-0 hover:bg-slate-50">
                    <td class="px-5 py-3 font-medium">
                      {entry.full_name}
                      <span class="ml-1 text-xs text-slate-600">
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
                          oninput={() => (dirty = true)}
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
          {#if !roster.some((entry) => entry.score != null)}
            <p class="border-b border-slate-200 bg-amber-50 px-5 py-3 text-sm text-amber-950">
              This section has no grading rubric. Ask Academic Affairs to set one before you enter
              scores. Saving total scores here grades the section with a single total instead.
            </p>
          {/if}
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
                      <span class="ml-1 text-xs text-slate-600">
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
                        oninput={() => (dirty = true)}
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
          disabled={saving || readOnly || roster.length === 0}
          class="cursor-pointer rounded-lg bg-slate-900 px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-slate-800 disabled:cursor-default disabled:opacity-60"
        >
          Save scores
        </button>
        {#if canSubmit}
          <button
            onclick={reviewSubmission}
            disabled={saving || roster.length === 0}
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

      <p class="mt-6 text-xs text-slate-600">
        Grades are saved per version. Only assigned teaching staff can edit this gradebook.
      </p>
    {/if}
  </div>
</div>

{#if confirming && section && canSubmit}
  <Editor
    title="Submit this grade sheet?"
    description={[section.course.code, section.section_code, section.term.name].join(" · ")}
    submit="Submit grade sheet"
    cancel="Keep editing"
    busy={saving}
    error={submitError}
    onclose={() => (confirming = false)}
    onsave={submitSheet}
  >
    <ul
      class="space-y-2 [&_li]:before:mr-3 [&_li]:before:text-emerald-700 [&_li]:before:content-['✓']"
    >
      <li>Valid component scores saved for all {roster.length} students</li>
      <li>Component weights total 100%</li>
      <li>You are the assigned primary lecturer</li>
      <li>This sheet is still in Draft</li>
    </ul>
    <div class="rounded-lg border border-amber-200 bg-amber-50 p-4 text-amber-950">
      <strong>Submitting locks your edits</strong>
      <p class="mt-1">Students see results only after Academic Affairs finalizes the sheet.</p>
    </div>
  </Editor>
{/if}
