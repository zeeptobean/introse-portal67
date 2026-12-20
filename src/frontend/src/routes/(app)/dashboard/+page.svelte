<script lang="ts">
  import type { PageProps } from "./$types";
  import StudentToday from "./StudentToday.svelte";
  let { data }: PageProps = $props();
</script>

<svelte:head><title>Today | Portal67</title></svelte:head>
{#if data.user?.role === "STUDENT"}
  {#key data.user.id}<StudentToday />{/key}
{:else}
  <h1 class="mb-3 text-2xl font-bold text-brand-950">Today</h1>
  <a class="text-sm font-medium text-blue-800 hover:underline" href="/profile">My profile</a>
{/if}
