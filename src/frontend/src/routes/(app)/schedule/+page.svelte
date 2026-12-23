<script lang="ts">
  import type { PageProps } from "./$types";
  import { api } from "#lib/api/client";
  import SectionWeek from "./SectionWeek.svelte";
  import Resource from "#lib/academics/Resource.svelte";
  import TermPicker from "#lib/academics/TermPicker.svelte";
  import { terms, timetable, unwrap } from "#lib/academics/data";
  import Week from "./Week.svelte";
  let { data }: PageProps = $props();
  const role = $derived(data.user?.role);
  const staff = $derived(role === "ACADEMIC_STAFF");
  const teaching = $derived(role === "LECTURER");
  const title = $derived.by(() => {
    if (staff) return "Section timetable";
    if (teaching) return "Teaching schedule";
    return "Schedule";
  });
  const description = $derived.by(() => {
    if (staff) return "Weekly classes across all sections, including drafts and closed sections.";
    if (teaching) return "Weekly classes for your teaching assignments.";
    return "Weekly classes for your enrolled sections.";
  });
  async function sections() {
    if (teaching) return unwrap(await api.GET("/api/academic/lecturer/sections"));
    return unwrap(await api.GET("/api/academic/sections"));
  }
</script>

<svelte:head><title>{title} | Portal67</title></svelte:head>
{#if role === "STUDENT" || staff || teaching}
  <Resource load={terms} label="semesters">
    {#snippet children(list)}
      <TermPicker terms={list} {title} {description}>
        {#snippet children(term)}
          {#if staff || teaching}
            <Resource load={sections} label="sections">
              {#snippet children(list)}
                <SectionWeek {term} {staff} sections={list} />
              {/snippet}
            </Resource>
          {:else}
            <Resource load={() => timetable(term)} label="timetable">
              {#snippet children(entries)}
                <Week {entries} {term} />
              {/snippet}
            </Resource>
          {/if}
        {/snippet}
      </TermPicker>
    {/snippet}
  </Resource>
{:else}
  <p role="alert">Schedules are unavailable for this role.</p>
{/if}
