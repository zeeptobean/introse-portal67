<script lang="ts">
  import type { Term } from "#lib/academics/calendar";
  import { campusShort, type Section } from "../register/registration";
  import { sectionEntries } from "./schedule";
  import Week from "./Week.svelte";

  let { term, staff, sections }: { term: Term; staff: boolean; sections: Section[] } = $props();
  let lecturer = $state("");
  let room = $state("");
  const all = $derived(sectionEntries(sections, term.id, staff));
  const lecturers = $derived(new Map(all.map((e) => [e.lecturer_id, e.lecturer_name])));
  const rooms = $derived(new Map(all.map((e) => [e.classroom.id, e.classroom])));
  const entries = $derived(
    all.filter(
      (e) => (!lecturer || e.lecturer_id === lecturer) && (!room || e.classroom.id === room),
    ),
  );
  const field = "max-w-full rounded-md border border-slate-300 bg-white px-3 py-2";
</script>

{#if staff}
  <div class="mb-4 flex flex-wrap items-center gap-3 text-sm">
    <select aria-label="Primary lecturer" class={field} bind:value={lecturer}>
      <option value="">All primary lecturers</option>
      {#each lecturers as [id, name]}<option value={id}>{name}</option>{/each}
    </select>
    <select aria-label="Classroom" class={field} bind:value={room}>
      <option value="">All classrooms</option>
      {#each rooms as [id, r]}<option value={id}>
          {r.room_code} · {r.building} · {campusShort(r.campus)}
        </option>{/each}
    </select>
    <a href="/sections" class="font-semibold text-blue-800 hover:underline">Manage sections</a>
  </div>
{/if}
<Week {entries} {term} {staff} conflicts={all} />
