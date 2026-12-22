<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { CAMPUS_LABELS } from "../../../register/registration";
  import { action, field, message, result, type Schemas } from "../../staff";
  import Records from "../../Records.svelte";
  import StaffPage from "../../StaffPage.svelte";
  import ClassroomEditor from "./ClassroomEditor.svelte";
  import { ROOM_TYPES, byRoom } from "./classrooms";
  type Room = Schemas["CatalogClassroom"];
  let rooms = $state<Room[]>([]);
  let loading = $state(true),
    error = $state(""),
    success = $state(""),
    highlight = $state(""),
    campus = $state("");
  let editor = $state<{ room?: Room }>();
  const filtered = $derived(rooms.filter((r) => !campus || r.campus === campus));
  async function load() {
    loading = true;
    error = "";
    try {
      const found = result(await api.GET("/api/academic/classrooms"), "Could not load classrooms.");
      rooms = found.sort(byRoom);
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  function open(room?: Room) {
    success = "";
    editor = { room };
  }
  function saved(room: Room) {
    editor = undefined;
    highlight = room.id;
    if (campus !== room.campus) campus = "";
    rooms = [...rooms.filter((r) => r.id !== room.id), room].sort(byRoom);
    success = room.room_code + " · " + CAMPUS_LABELS[room.campus] + " saved.";
  }
</script>

<StaffPage
  title="Classrooms"
  description="Rooms available for theory and practice meetings on each campus."
  create="New classroom"
  onclick={() => open()}
  {loading}
  {error}
  {success}
  retry={load}
>
  <select class={field + " mb-4 max-w-[220px]"} aria-label="Campus" bind:value={campus}>
    <option value="">All campuses</option>
    {#each Object.entries(CAMPUS_LABELS) as [id, label]}<option value={id}>{label}</option>{/each}
  </select>
  <Records
    headings={["Room", "Building", "Campus", "Type", "Seats", "Actions"]}
    empty={filtered.length ? "" : "No classrooms found."}
  >
    {#each filtered as row (row.id)}
      <tr class:bg-emerald-50={highlight === row.id}>
        <td class="font-medium">{row.room_code}</td>
        <td>{row.building}</td>
        <td>{CAMPUS_LABELS[row.campus] ?? row.campus}</td>
        <td>{ROOM_TYPES[row.room_type] ?? row.room_type}</td>
        <td>{row.room_capacity}</td>
        <td>
          <button class={action} aria-label={"Edit " + row.room_code} onclick={() => open(row)}>
            Edit
          </button>
        </td>
      </tr>
    {/each}
  </Records>
</StaffPage>
{#if editor}
  <ClassroomEditor room={editor.room} onclose={() => (editor = undefined)} onsaved={saved} />
{/if}
