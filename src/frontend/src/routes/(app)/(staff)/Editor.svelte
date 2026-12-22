<script lang="ts">
  import { Dialog } from "bits-ui";
  import type { Snippet } from "svelte";
  import { primary, secondary } from "./staff";
  let {
    title,
    description,
    submit,
    cancel = "Cancel",
    onclose,
    onsave,
    busy,
    error,
    children,
    wide = false,
    danger = false,
  }: {
    title: string;
    description: string;
    submit: string;
    cancel?: string;
    onclose: () => void;
    onsave: () => void;
    busy: boolean;
    error: string;
    children: Snippet;
    wide?: boolean;
    danger?: boolean;
  } = $props();
</script>

<Dialog.Root
  open={true}
  onOpenChange={(open) => {
    if (!open && !busy) onclose();
  }}
>
  <Dialog.Portal>
    <Dialog.Overlay class="fixed inset-0 z-[60] bg-slate-950/40 data-[nested]:z-[62]" />
    <Dialog.Content
      escapeKeydownBehavior={busy ? "ignore" : "close"}
      interactOutsideBehavior={busy ? "ignore" : "close"}
      class="fixed top-1/2 left-1/2 z-[61] w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 overflow-hidden rounded-xl bg-white text-sm text-[#172c42] shadow-xl data-[nested]:z-[63] {wide
        ? 'max-w-[880px]'
        : 'max-w-[720px]'}"
    >
      <form
        class="flex max-h-[90dvh] flex-col"
        onsubmit={(event) => {
          event.preventDefault();
          if (!busy) onsave();
        }}
      >
        <header class="shrink-0 border-b border-[#cbd3dd] px-6 py-4">
          <Dialog.Title class="text-[19px] font-semibold">{title}</Dialog.Title>
          <Dialog.Description class="mt-1 text-[#526174]">{description}</Dialog.Description>
        </header>
        <div class="min-h-0 overflow-y-auto overscroll-contain px-6 py-5">
          <fieldset
            disabled={busy}
            class="min-w-0 space-y-4 [&_label]:block [&_label]:text-[13px] [&_label]:font-medium"
          >
            {@render children()}
          </fieldset>
        </div>
        {#if error}
          <p role="alert" class="shrink-0 bg-red-50 px-6 py-3 text-red-900">{error}</p>
        {/if}
        <footer class="flex shrink-0 flex-wrap gap-3 border-t border-[#cbd3dd] bg-white px-6 py-4">
          <button
            type="submit"
            class={danger
              ? "min-h-10 rounded-md bg-red-800 px-5 font-semibold text-white"
              : primary}
            disabled={busy}
          >
            {busy ? "Saving…" : submit}
          </button>
          <button type="button" class={secondary} disabled={busy} onclick={onclose}>
            {cancel}
          </button>
        </footer>
      </form>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
