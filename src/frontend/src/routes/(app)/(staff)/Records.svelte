<script lang="ts">
  import type { Snippet } from "svelte";
  let { headings, empty, children }: { headings: string[]; empty: string; children: Snippet } =
    $props();
</script>

<div class="overflow-x-auto rounded-lg border border-[#cbd3dd] bg-white">
  <table class="w-full min-w-[680px] text-left text-sm [&_td]:px-3 [&_td]:py-4 [&_td]:align-middle">
    <thead class="border-b border-[#cbd3dd] bg-[#f4f6f8] text-xs text-[#526174]">
      <tr>
        {#each headings as name}<th class="px-3 py-2 font-medium">{name}</th>{/each}
      </tr>
    </thead>
    <tbody class="divide-y divide-[#cbd3dd]">
      {#if empty}<tr>
          <td colspan={headings.length} class="text-center text-slate-600">{empty}</td>
        </tr>
      {:else}{@render children()}{/if}
    </tbody>
  </table>
</div>
