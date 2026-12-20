<script lang="ts">
  import TermPicker from "#lib/academics/TermPicker.svelte";
  import Resource from "#lib/academics/Resource.svelte";
  import { results } from "#lib/academics/data";
  import Report from "./Report.svelte";
</script>

<svelte:head><title>Grades | Portal67</title></svelte:head>
<Resource load={results} label="grades">
  {#snippet children(report)}
    <TermPicker
      title="Grades"
      description="Semester results, credits and cumulative performance."
      terms={report.terms.map((t) => t.term)}
    >
      {#snippet children(term)}
        {@const semester = report.terms.find((t) => t.term.id === term.id)}
        {#if semester}<Report {report} {semester} />{/if}
      {/snippet}
    </TermPicker>
  {/snippet}
</Resource>
