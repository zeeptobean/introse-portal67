<script lang="ts">
  import { Dialog } from "bits-ui";
  import type { Snippet } from "svelte";
  import XIcon from "phosphor-svelte/lib/XIcon";
  let {
    title,
    description,
    children,
    onclose,
    drawer = false,
    busy = false,
  }: {
    title: string;
    description?: string;
    children: Snippet;
    onclose: () => void;
    drawer?: boolean;
    busy?: boolean;
  } = $props();
</script>

<Dialog.Root
  open={true}
  onOpenChange={(open) => {
    if (!open && !busy) onclose();
  }}
>
  <Dialog.Portal>
    <Dialog.Overlay class="fixed inset-0 z-40 bg-slate-950/40" />
    <Dialog.Content
      escapeKeydownBehavior={busy ? "ignore" : "close"}
      interactOutsideBehavior={busy ? "ignore" : "close"}
      class="fixed z-50 flex flex-col bg-white text-sm text-[#172c42] shadow-xl {drawer
        ? 'inset-y-0 right-0 w-full max-w-2xl'
        : 'top-1/2 left-1/2 max-h-[90dvh] w-[calc(100%-2rem)] max-w-xl -translate-x-1/2 -translate-y-1/2 rounded-xl'}"
    >
      <header class="flex items-start justify-between gap-3 border-b border-slate-200 px-5 py-4">
        <div>
          <Dialog.Title class="text-lg font-semibold">{title}</Dialog.Title>
          {#if description}<Dialog.Description class="mt-1 text-slate-600">
              {description}
            </Dialog.Description>{/if}
        </div>
        <Dialog.Close
          class="shrink-0 rounded p-2 hover:bg-slate-100"
          aria-label="Close"
          disabled={busy}
        >
          <span class="inline-flex shrink-0" aria-hidden="true">
            <XIcon size={18} />
          </span>
        </Dialog.Close>
      </header>
      <div class="min-h-0 overflow-y-auto overscroll-contain p-5">{@render children()}</div>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
