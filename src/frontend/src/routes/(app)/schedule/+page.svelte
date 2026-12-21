<script lang="ts">
  import Resource from "#lib/academics/Resource.svelte";
  import TermPicker from "#lib/academics/TermPicker.svelte";
  import { terms, timetable } from "#lib/academics/data";
  import Week from "./Week.svelte";
</script>

<svelte:head><title>Schedule | Portal67</title></svelte:head>
<Resource load={terms} label="semesters">
  {#snippet children(list)}
    <TermPicker
      terms={list}
      title="Schedule"
      description="Weekly classes for your enrolled sections."
    >
      {#snippet children(term)}
        <Resource load={() => timetable(term)} label="timetable">
          {#snippet children(entries)}
            <Week {entries} {term} />
          {/snippet}
        </Resource>
      {/snippet}
    </TermPicker>
  {/snippet}
</Resource>
