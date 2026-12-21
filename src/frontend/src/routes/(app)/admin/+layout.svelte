<script lang="ts">
  import type { LayoutProps } from "./$types";
  let { data, children }: LayoutProps = $props();
</script>

{#if data.user?.role === "SYSTEM_ADMIN"}
  <div class="space-y-5 text-sm text-[#172c42]">{@render children()}</div>
{:else}
  <section class="rounded-lg border border-slate-200 bg-white p-6">
    <h1 class="text-xl font-semibold">Administrator access required</h1>
    <p class="my-3">Only system administrators can manage accounts and security.</p>
    <a class="font-medium text-emerald-800 underline" href={data.user ? "/profile" : "/login"}>
      {data.user ? "My profile" : "Sign in"}
    </a>
  </section>
{/if}
