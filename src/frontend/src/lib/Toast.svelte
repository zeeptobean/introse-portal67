<script lang="ts">
  import XIcon from "phosphor-svelte/lib/XIcon";
  let {
    message,
    onclose,
    error = false,
  }: { message: string; onclose: () => void; error?: boolean } = $props();
  $effect(() => {
    if (!message || error) return;
    const timeout = setTimeout(onclose, 8000);
    return () => clearTimeout(timeout);
  });
</script>

<div
  class="fixed right-4 bottom-5 z-50 flex w-[calc(100%-2rem)] max-w-md items-center gap-3 rounded-lg px-4 py-3 text-sm font-medium text-white shadow-lg {error
    ? 'bg-red-900'
    : 'bg-[#175c59]'}"
>
  <p role={error ? "alert" : "status"} class="grow">{message}</p>
  <button
    type="button"
    aria-label="Dismiss notification"
    class="rounded p-1 hover:bg-white/15"
    onclick={onclose}
  >
    <span class="inline-flex shrink-0" aria-hidden="true">
      <XIcon size={17} />
    </span>
  </button>
</div>
