<script lang="ts" generics="T">
  import type { Snippet } from "svelte";
  let {
    load,
    revision,
    label,
    children,
  }: { load: () => Promise<T>; revision: number; label: string; children: Snippet<[T]> } = $props();
  let value = $state.raw<T>();
  let failed = $state(false);
  let retries = $state(0);
  $effect(() => {
    void revision;
    void retries;
    let current = true;
    failed = false;
    load().then(
      (result) => {
        if (current) value = result;
      },
      () => {
        if (current) failed = true;
      },
    );
    return () => {
      current = false;
    };
  });
</script>

{#if failed}
  <div
    class="flex flex-wrap items-center justify-between gap-2 p-4 text-sm text-rose-800"
    role="alert"
  >
    Could not update {label}.{value !== undefined ? " Showing the last available data." : ""}
    <button class="font-semibold underline" onclick={() => retries++}>Try again</button>
  </div>
{/if}
{#if value !== undefined}
  {@render children(value)}
{:else if !failed}
  <p role="status" class="p-5 text-sm text-slate-500">Loading {label}…</p>
{/if}
