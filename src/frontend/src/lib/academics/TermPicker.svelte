<script lang="ts">
  import type { Snippet } from "svelte";
  import { selectTerm, type Term } from "./calendar";
  let {
    terms,
    children,
    title,
    description,
  }: { terms: Term[]; children: Snippet<[Term]>; title: string; description: string } = $props();
  let selected = $state("");
  const current = $derived(terms.find((t) => t.id === selected) ?? selectTerm(terms));
</script>

<header class="mb-5 flex flex-wrap items-end justify-between gap-3">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">{title}</h1>
    <p class="mt-1 text-sm text-slate-600">{description}</p>
  </div>
  {#if current}
    <label class="flex max-w-full flex-col gap-1 text-xs font-semibold text-slate-600">
      Semester
      <select
        class="max-w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-brand-950"
        value={current.id}
        onchange={(e) => (selected = e.currentTarget.value)}
      >
        {#each terms as term (term.id)}<option value={term.id}>
            {term.name} · {term.code}
          </option>{/each}
      </select>
    </label>
  {/if}
</header>
{#if current}
  {#key current.id}{@render children(current)}{/key}
{:else}
  <p class="rounded-lg border border-slate-200 bg-white p-6 text-sm text-slate-600">
    No semesters available yet.
  </p>
{/if}
