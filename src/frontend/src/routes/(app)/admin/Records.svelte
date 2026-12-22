<script lang="ts" generics="T extends {id:string}">
  import { onMount, type Snippet } from "svelte";
  import { numericId, panel } from "./admin";
  import { message, secondary } from "../(staff)/staff";
  let {
    load,
    children,
    empty,
  }: { load: (before?: number) => Promise<T[]>; children: Snippet<[T[]]>; empty: string } =
    $props();
  let rows = $state.raw<T[]>([]);
  let busy = $state(true),
    error = $state(""),
    more = $state(false);
  async function fetchPage() {
    busy = true;
    error = "";
    try {
      const last = rows.at(-1);
      const page = await load(last ? numericId(last.id) : undefined);
      rows = [...rows, ...page];
      more = page.length === 100;
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
  onMount(() => {
    void fetchPage();
  });
</script>

<section class={panel + " overflow-hidden"}>
  {#if rows.length}{@render children(rows)}
  {:else if !busy && !error}<p class="p-8 text-center text-slate-600">{empty}</p>{/if}
  {#if error}<div
      role="alert"
      class="flex items-center justify-between gap-2 bg-red-50 p-4 text-red-900"
    >
      {error}
      <button class="font-semibold underline" onclick={fetchPage}>Retry</button>
    </div>
  {:else if busy}<p role="status" class="p-5 text-center text-slate-600">Loading…</p>
  {:else if rows.length}
    <footer
      class="flex items-center justify-between border-t border-slate-200 px-5 py-3 text-slate-600"
    >
      <span>{rows.length} {rows.length === 1 ? "record" : "records"} shown</span>
      {#if more}<button class={secondary} onclick={fetchPage}>Load more</button>{/if}
    </footer>
  {/if}
</section>
