<script lang="ts">
  import { Collapsible } from "bits-ui";
  import CaretDownIcon from "phosphor-svelte/lib/CaretDownIcon";
  import { api } from "#lib/api/client";
  import Resource from "#lib/academics/Resource.svelte";
  import { unwrap } from "#lib/academics/data";
  import { scoreText, weightText } from "./grades";
  let { section, course }: { section: () => Promise<string | undefined>; course: string } =
    $props();
  let open = $state(false);
  async function load() {
    const id = await section();
    if (!id) return [];
    return unwrap(
      await api.GET("/api/grades/me/sections/{id}/components", { params: { path: { id } } }),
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
        {#snippet children(items)}
          <ul class="mt-2 space-y-1 rounded-md bg-slate-50 p-3 text-sm">
            {#each items as item}
              <li class="flex justify-between gap-3">
                <span>{item.name} · {weightText(item.weight_basis_points)}</span>
                <strong>{scoreText(item.score)} / 10</strong>
              </li>
            {:else}<li>No published component scores.</li>
            {/each}
          </ul>
        {/snippet}
      </Resource>
    {/if}
  </Collapsible.Content>
</Collapsible.Root>
