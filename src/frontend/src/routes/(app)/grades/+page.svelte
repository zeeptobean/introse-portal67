<script lang="ts">
  import Resource from "#lib/academics/Resource.svelte";
  import { results } from "#lib/academics/data";
  import Summary from "./Summary.svelte";
</script>

<svelte:head><title>Grades | Portal67</title></svelte:head>
<Resource load={results} label="grades">
  {#snippet children(report)}
    <Summary {report} />
  {/snippet}
</Resource>
