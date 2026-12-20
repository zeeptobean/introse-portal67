<script lang="ts" generics="T">
  import type { Snippet } from "svelte";
  let { load, children, label }: { load: () => Promise<T>; children: Snippet<[T]>; label: string } =
    $props();
  let retry = $state(0);
  const pending = $derived.by(() => {
    void retry;
    return load();
  });
</script>

{#await pending}
  <p role="status" class="rounded-lg border border-slate-200 bg-white p-6 text-sm text-slate-600">
    Loading {label}…
  </p>
{:then value}
  {@render children(value)}
{:catch error}
  <div
    role="alert"
    class="flex flex-wrap items-center gap-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-900"
  >
    {error instanceof Error && error.message === "forbidden"
      ? "This information is only available to students."
      : "Could not load " + label + "."}
    <button class="font-semibold underline" onclick={() => retry++}>Try again</button>
  </div>
{/await}
