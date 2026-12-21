<script lang="ts">
  import Appeal from "./Appeal.svelte";
  import { Collapsible } from "bits-ui";
  import CaretDownIcon from "phosphor-svelte/lib/CaretDownIcon";
  import { api } from "#lib/api/client";
  import Resource from "#lib/academics/Resource.svelte";
  import { unwrap } from "#lib/academics/data";
  import { scoreText, weightText } from "./grades";
  let {
    section,
    course,
    enrollment,
  }: { enrollment: string; section: () => Promise<string | undefined>; course: string } = $props();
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

<Collapsible.Root bind:open>
  <Collapsible.Trigger
    class="inline-flex items-center gap-1 text-xs font-semibold text-blue-800 hover:underline"
    aria-label={"Assessment breakdown for " + course}
  >
    Assessment breakdown <CaretDownIcon class={open ? "rotate-180" : ""} />
  </Collapsible.Trigger>
  <Collapsible.Content>
    {#if open}
      <Resource {load} label="assessment scores">
        {#snippet children({ id, items })}
          <ul class="mt-2 space-y-1 rounded-md bg-slate-50 p-3 text-sm">
            {#each items as item}
              <li class="flex justify-between gap-3">
                <span>{item.name} · {weightText(item.weight_basis_points)}</span>
                <strong>{scoreText(item.score)} / 10</strong>
              </li>
            {:else}<li>No published component scores.</li>
            {/each}
          </ul>
          {#if id && items.length}
            <Resource load={loadAppeals} label="grade reviews">
              {#snippet children(appeals)}
                <Appeal {appeals} {items} {course} section={id} />
              {/snippet}
            </Resource>
          {/if}
        {/snippet}
      </Resource>
    {/if}
  </Collapsible.Content>
</Collapsible.Root>
