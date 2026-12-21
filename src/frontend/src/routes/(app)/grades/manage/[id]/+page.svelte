<script lang="ts">
  import type { PageProps } from "./$types";
  import { api } from "#lib/api/client";
  import { goto } from "$app/navigation";

  import Editor from "../../../(staff)/Editor.svelte";
  import Records from "../../../(staff)/Records.svelte";
  import { primary, secondary, field, displayTime, result, message } from "../../../(staff)/staff";
  import {
    isCompleteSummary,
    reviewRows,
    type GradeSheet,
    type SubmittedSheetSummary,
  } from "../grades-manager";
  let { data }: PageProps = $props();
  let summary = $state<SubmittedSheetSummary>(),
    sheet = $state<GradeSheet>(),
    loading = $state(true),
    problem = $state(""),
    error = $state(""),
    reason = $state(""),
    busy = $state(false),
    decision = $state<"return" | "finalize">();
  const rows = $derived(sheet ? reviewRows(sheet) : []);
  let generation = 0;
  async function load(id: string) {
    const run = ++generation;
    decision = undefined;
    loading = true;
    problem = "";
    sheet = undefined;
    try {
      const queue = result(
        await api.GET("/api/grades/sheets/submitted"),
        "Cannot load submitted sheets.",
      );
      if (run !== generation) return;
      const current = queue.find((q) => q.section_id === id);
      if (!current || !isCompleteSummary(current))
        throw new Error("This grade sheet is no longer waiting for review.");
      summary = current;
      const next = result(
        await api.GET("/api/grades/sections/{id}/sheet", {
          params: { path: { id } },
        }),
        "Could not load grade sheet.",
      );
      if (run !== generation) return;
      if (next.section_id !== id || next.status !== "SUBMITTED" || next.version !== current.version)
        throw new Error("The grade sheet changed. Refresh before reviewing.");
      sheet = next;
    } catch (e) {
      if (run === generation) problem = message(e);
    } finally {
      if (run === generation) loading = false;
    }
  }
  $effect(() => {
    void load(data.sectionId);
  });
  async function decide() {
    if (!sheet || !decision || busy) return;
    if (decision === "return" && !reason.trim()) {
      error = "Enter feedback for the lecturer.";
      return;
    }
    busy = true;
    error = "";
    try {
      const params = { path: { id: sheet.section_id } },
        version = sheet.version;
      const response =
        decision === "return"
          ? await api.POST("/api/grades/sections/{id}/return", {
              params,
              body: { version, reason: reason.trim() },
            })
          : await api.POST("/api/grades/sections/{id}/finalize", { params, body: { version } });
      if (response.response.status === 409) {
        decision = undefined;
        sheet = undefined;
        problem = "The sheet changed. Refresh to review the latest version.";
        return;
      }
      if (!response.response.ok)
        throw new Error(response.error?.error ?? "Could not save the decision.");
      decision = undefined;
      sheet = undefined;
      await goto("/grades/manage");
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Grade sheet review | Portal67</title></svelte:head>
<a class="text-sm font-semibold text-blue-800 hover:underline" href="/grades/manage">
  ← Back to grade approvals
</a>
{#if loading}<p role="status" class="my-5">Loading submitted sheet…</p>
{:else if problem}<p role="alert" class="my-5 text-red-800">
    {problem}
    <button class={secondary} onclick={() => load(data.sectionId)}>Refresh</button>
  </p>
{:else if sheet && summary}
  <header class="my-5 flex flex-wrap items-center justify-between gap-4 text-[#172c42]">
    <div>
      <h1 class="text-[26px] font-semibold">{summary.course_code} grade sheet</h1>
      <p class="text-sm text-slate-600">
        {summary.section_code} · Submitted by {summary.primary_lecturer}, {displayTime(
          summary.submitted_at,
        )}
      </p>
    </div>
    <div class="flex flex-wrap gap-3">
      <button
        class={primary}
        disabled={!rows.length ||
          rows.length !== summary.student_count ||
          rows.some((r) => r.total == null)}
        onclick={() => {
          decision = "finalize";
          error = "";
        }}
      >
        Finalize and publish
      </button>
      <button
        class={secondary}
        onclick={() => {
          decision = "return";
          reason = "";
          error = "";
        }}
      >
        Return to lecturer
      </button>
    </div>
  </header>
  <Records
    headings={[
      "Student",
      ...sheet.components.map((c) => c.name + " " + c.weight_basis_points / 100 + "%"),
      "Score / 10",
      "Points / 4",
      "Letter",
      "Status",
    ]}
    empty={rows.length ? "" : "No students in the current roster."}
  >
    {#each rows as row (row.id)}
      <tr>
        <td class="font-medium">
          {row.student?.full_name ?? "Enrollment " + row.id}
          <p class="text-xs text-slate-600">{row.student?.institutional_id ?? ""}</p>
        </td>
        {#each row.scores as score}<td>{score?.toFixed(1) ?? "—"}</td>{/each}
        <td class="font-semibold">{row.total?.toFixed(1) ?? "—"}</td>
        <td>{row.band?.points.toFixed(1) ?? "—"}</td>
        <td>{row.band?.letter ?? "—"}</td>
        <td>{row.total === null ? "Incomplete" : "Complete"}</td>
      </tr>
    {/each}
  </Records>
  <p class="mt-3 text-sm text-slate-600">
    Staff cannot edit scores here. Return the sheet if something needs changing.
  </p>
  {#if decision}
    <Editor
      title={decision === "return" ? "Return grade sheet" : "Finalize grade sheet"}
      description={summary.course_code +
        " · " +
        summary.section_code +
        " · " +
        rows.length +
        " students"}
      submit={decision === "return" ? "Return to lecturer" : "Finalize and publish"}
      {error}
      {busy}
      onsave={decide}
      onclose={() => (decision = undefined)}
    >
      {#if decision === "return"}<label>
          Reason
          <textarea
            class={field + " min-h-24 py-2"}
            required
            maxlength="1000"
            bind:value={reason}></textarea>
        </label>{:else}<p>
          Publish these results to students? Further changes require a formal correction.
        </p>{/if}
    </Editor>
  {/if}
{/if}
