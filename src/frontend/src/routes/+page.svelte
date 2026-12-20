<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";

  let { children } = $props();

  onMount(async () => {
    await goto("/dashboard", { replace: true });
  });
</script>
