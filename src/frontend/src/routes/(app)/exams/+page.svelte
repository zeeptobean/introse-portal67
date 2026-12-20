<script lang="ts">
  import Resource from "#lib/academics/Resource.svelte";
  import TermPicker from "#lib/academics/TermPicker.svelte";
  import { terms, exams } from "#lib/academics/data";
  import Agenda from "./Agenda.svelte";
</script>

<svelte:head><title>Exams | Portal67</title></svelte:head>
<Resource load={terms} label="semesters">
  {#snippet children(list)}
    <TermPicker terms={list} title="Exams" description="Exams by date · Vietnam time (UTC+7)">
      {#snippet children(term)}
        <Resource load={() => exams(term)} label="exams">
          {#snippet children(entries)}
            <Agenda {entries} />
          {/snippet}
        </Resource>
      {/snippet}
    </TermPicker>
  {/snippet}
</Resource>
