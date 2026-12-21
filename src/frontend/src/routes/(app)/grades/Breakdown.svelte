<script lang="ts">
  import Appeal from "./Appeal.svelte";
  import Panel from "#lib/Panel.svelte";
  import type { components } from "#lib/api";
  import { api } from "#lib/api/client";
  import Resource from "#lib/academics/Resource.svelte";
  import { unwrap } from "#lib/academics/data";
  import { scoreText, weightText } from "./grades";
  let {
    section,
    row,
    term,
  }: {
    row: components["schemas"]["CourseResult"];
    term: components["schemas"]["Term"];
    section: () => Promise<string | undefined>;
  } = $props();
  const course = $derived(row.course.code);
  const enrollment = $derived(row.enrollment_id);
  let open = $state(false);
  async function load() {
    const id = await section();
    if (!id) return { id, items: [] };
    const items = unwrap(
      await api.GET("/api/grades/me/sections/{id}/components", { params: { path: { id } } }),
    );
    return { id, items };
  }
  async function loadAppeals() {
    return unwrap(await api.GET("/api/grades/me/appeals")).filter(
      (a) => a.enrollment_id === enrollment,
    );
  }
</script>

<button
  type="button"
  class="inline-flex text-xs font-semibold text-blue-800 hover:underline"
  aria-label={"Assessment breakdown for " + course}
  onclick={() => (open = true)}
>
  Assessment breakdown
</button>
{#if open}
  <Panel
    title={course + " " + row.course.name}
    description={[term.name, row.section_code, row.course.credits + " credits"].join(" · ")}
    onclose={() => (open = false)}
  >
    <dl
      class="mb-5 grid grid-cols-3 gap-3 rounded-lg bg-slate-50 p-4 text-slate-600 [&_dd]:mt-1 [&_dd]:text-lg [&_dd]:font-semibold [&_dd]:text-brand-950"
    >
      <div>
        <dt>Score / 10</dt>
        <dd>{scoreText(row.score)}</dd>
      </div>
      <div>
        <dt>Points / 4</dt>
        <dd>{row.grade_points?.toFixed(2) ?? "—"}</dd>
      </div>
      <div>
        <dt>Letter</dt>
        <dd>{row.letter_grade ?? "—"}</dd>
      </div>
    </dl>
    <Resource {load} label="assessment scores">
      {#snippet children({ id, items })}
        <table class="mb-4 w-full text-left">
          <thead class="text-slate-600">
            <tr>
              <th class="pb-2">Component</th>
              <th>Weight</th>
              <th class="text-right">Score / 10</th>
            </tr>
          </thead>
          <tbody>
            {#each items as item}
              <tr class="border-t border-slate-200">
                <td class="py-2">{item.name}</td>
                <td>{weightText(item.weight_basis_points)}</td>
                <td class="text-right font-semibold">{scoreText(item.score)}</td>
              </tr>
            {:else}<tr><td class="py-3" colspan="3">No published component scores.</td></tr>{/each}
          </tbody>
        </table>
        {#if id && items.length}
          <Resource load={loadAppeals} label="grade reviews">
            {#snippet children(appeals)}
              <Appeal {appeals} {items} {course} section={id} />
            {/snippet}
          </Resource>
        {/if}
      {/snippet}
    </Resource>
  </Panel>
{/if}
