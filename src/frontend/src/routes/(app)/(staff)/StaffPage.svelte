<script lang="ts">
  import type { Snippet } from "svelte";
  import { primary, action } from "./staff";
  let {
    title,
    description,
    create,
    onclick,
    loading,
    error,
    retry,
    success,
    children,
    extraAction,
    disabled = false,
  }: {
    title: string;
    description: string;
    create: string;
    onclick: () => void;
    loading: boolean;
    error: string;
    retry: () => void;
    success: string;
    children: Snippet;
    extraAction?: Snippet;
    disabled?: boolean;
  } = $props();
</script>

<svelte:head><title>{title} | Portal67</title></svelte:head>
<div class="flex min-h-[calc(100dvh-7rem)] flex-col text-sm text-[#172c42]">
  <header class="mb-5 flex flex-wrap items-start justify-between gap-3">
    <div>
      <h1 class="text-[26px] leading-8 font-semibold">{title}</h1>
      <p class="mt-1.5 text-[#526174]">{description}</p>
    </div>
    <div class="flex flex-wrap gap-2">
      {@render extraAction?.()}
      <button
        class={primary + " min-w-[150px]"}
        {onclick}
        disabled={disabled || loading || !!error}
      >
        {create}
      </button>
    </div>
  </header>
  {#if success}<p
      role="status"
      class="mb-4 rounded-lg border border-emerald-200 bg-[#e7f2ee] px-4 py-3 font-medium text-[#146151]"
    >
      {success}
    </p>{/if}
  {#if loading}<p role="status" class="py-8 text-slate-600">Loading {title.toLowerCase()}…</p>
  {:else if error}<div
      role="alert"
      class="rounded-lg border border-red-200 bg-red-50 p-4 text-red-900"
    >
      {error}
      <button class={action + " ml-2"} onclick={retry}>Try again</button>
    </div>
  {:else}{@render children()}{/if}
  <footer class="mt-auto pt-8 text-xs text-[#526174]">
    Sample records for a course project. Documents have no legal validity.
  </footer>
</div>
