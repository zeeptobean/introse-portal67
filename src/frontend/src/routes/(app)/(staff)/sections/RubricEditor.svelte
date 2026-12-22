<script lang="ts">
  import { untrack } from "svelte";
  import { api } from "#lib/api/client";
  import Editor from "../Editor.svelte";
  import { action, field, message, result, secondary, type Schemas } from "../staff";
  import { MAX_COMPONENTS, blankRow, rowsOf, toComponents, totalPercent } from "./rubric";
  let {
    section,
    sheet,
    onclose,
    onsaved,
  }: {
    section: Schemas["Section"];
    sheet?: Schemas["GradeSheet"];
    onclose: () => void;
    onsaved: () => void;
  } = $props();
  let rows = $state(untrack(() => rowsOf(sheet)));
  let busy = $state(false),
    error = $state("");
  const total = $derived(totalPercent(rows));
  async function save() {
    if (busy) return;
    error = "";
    try {
      const components = toComponents(rows);
      busy = true;
      const response = await api.PUT("/api/grades/sections/{id}/rubric", {
        params: { path: { id: section.id } },
        body: { version: sheet?.version ?? 0, components },
      });
      if (response.response.status === 409) {
        error = "This grade sheet changed. Close this window and open the rubric again.";
        return;
      }
      result(response, "Could not save the rubric.");
      onsaved();
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<Editor
  title="Grading rubric"
  description={[section.course.code, section.section_code, section.term.name].join(" · ")}
  submit="Save rubric"
  {onclose}
  onsave={save}
  {busy}
  {error}
>
  <p class="text-[#526174]">
    Teaching staff enter one score per component. Components with recorded scores cannot be renamed
    or removed.
  </p>
  {#each rows as row, i (row)}
    <div class="grid grid-cols-[1fr_7rem_auto] items-end gap-3">
      <label>
        Component
        <input
          class={field}
          required
          maxlength="80"
          placeholder="For example, Midterm"
          disabled={row.scored}
          bind:value={row.name}
        />
      </label>
      <label>
        Weight (%)
        <input
          class={field}
          required
          type="number"
          min="0.01"
          max="100"
          step="0.01"
          bind:value={row.weight}
        />
      </label>
      <button
        type="button"
        class={action + " h-10"}
        aria-label={"Remove " + (row.name || "component " + (i + 1))}
        disabled={row.scored || rows.length === 1}
        onclick={() => rows.splice(i, 1)}
      >
        Remove
      </button>
    </div>
  {/each}
  <div class="flex flex-wrap items-center justify-between gap-3">
    <button
      type="button"
      class={secondary}
      disabled={rows.length >= MAX_COMPONENTS}
      onclick={() => rows.push(blankRow())}
    >
      Add component
    </button>
    <p role="status" class={"font-semibold " + (total === 100 ? "text-[#146151]" : "text-red-800")}>
      Total {total}%
    </p>
  </div>
</Editor>
