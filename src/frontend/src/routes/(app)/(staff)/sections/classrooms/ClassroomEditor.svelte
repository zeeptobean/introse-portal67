<script lang="ts">
  import { untrack } from "svelte";
  import { api } from "#lib/api/client";
  import { CAMPUS_LABELS } from "../../../register/registration";
  import Editor from "../../Editor.svelte";
  import { field, message, result, type Schemas } from "../../staff";
  import { ROOM_TYPES } from "./classrooms";
  type Room = Schemas["CatalogClassroom"];
  type Setup = Schemas["ClassroomSetup"];
  let {
    room,
    onclose,
    onsaved,
  }: { room?: Room; onclose: () => void; onsaved: (room: Room) => void } = $props();
  let draft = $state<Setup>(
    untrack(() => ({
      room_code: room?.room_code ?? "",
      building: room?.building ?? "",
      campus: (room?.campus ?? "CS2_LINH_TRUNG") as Setup["campus"],
      room_capacity: room?.room_capacity ?? 40,
      room_type: (room?.room_type ?? "THEORY") as Setup["room_type"],
    })),
  );
  let busy = $state(false),
    error = $state("");
  async function save() {
    if (busy) return;
    const body = { ...draft, room_code: draft.room_code.trim(), building: draft.building.trim() };
    if (!body.room_code || !body.building) {
      error = "Enter a room code and building.";
      return;
    }
    busy = true;
    error = "";
    try {
      const response = room
        ? await api.PUT("/api/academic/classrooms/{id}", {
            params: { path: { id: Number(room.id) } },
            body,
          })
        : await api.POST("/api/academic/classrooms", { body });
      if (response.response.status === 409) {
        error = room
          ? "This campus already has that room, or its scheduled sections need the current seats or lab."
          : "This room already exists on the selected campus.";
        return;
      }
      const { id } = result(response, "Could not save the classroom.");
      onsaved({ ...body, id });
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<Editor
  title={room ? "Edit " + room.room_code : "New classroom"}
  description="Sections can only use rooms with enough seats. Practice meetings need a computer lab."
  submit="Save classroom"
  {onclose}
  onsave={save}
  {busy}
  {error}
>
  <div class="grid gap-3 sm:grid-cols-2">
    <label>
      Room code
      <input class={field} required maxlength="20" bind:value={draft.room_code} />
    </label>
    <label>
      Building
      <input class={field} required maxlength="30" bind:value={draft.building} />
    </label>
    <label>
      Campus
      <select class={field} bind:value={draft.campus}>
        {#each Object.entries(CAMPUS_LABELS) as [id, label]}<option value={id}>{label}</option>
        {/each}
      </select>
    </label>
    <label>
      Room type
      <select class={field} bind:value={draft.room_type}>
        {#each Object.entries(ROOM_TYPES) as [id, label]}<option value={id}>{label}</option>{/each}
      </select>
    </label>
    <label>
      Seats
      <input
        class={field}
        required
        type="number"
        min="1"
        max="2147483647"
        step="1"
        bind:value={draft.room_capacity}
      />
    </label>
  </div>
</Editor>
