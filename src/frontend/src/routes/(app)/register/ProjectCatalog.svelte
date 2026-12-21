<script lang="ts">
  import { api } from "#lib/api/client";
  import { scheduleSummary, type Section } from "./registration";
  import { accessFor, type Petition } from "./petitions";
  import { action, field, badge, message, result } from "../(staff)/staff";
  import Editor from "../(staff)/Editor.svelte";
  import Records from "../(staff)/Records.svelte";
  let {
    sections,
    petitions,
    locked,
    onchoose,
    onsent,
    refresh,
    loading,
    error,
  }: {
    sections: Section[];
    petitions: Petition[] | undefined;
    locked: boolean;
    onchoose: (section: Section) => void;
    onsent: (petition: Petition) => void;
    refresh: () => void;
    loading: boolean;
    error: string;
  } = $props();
  let selected = $state<Section>(),
    purpose = $state(""),
    busy = $state(false),
    problem = $state(""),
    notice = $state("");
  async function send() {
    if (!selected || busy) return;
    if (!purpose.trim()) {
      problem = "Enter a reason for your petition.";
      return;
    }
    busy = true;
    problem = "";
    try {
      const saved = result(
        await api.POST("/api/registration/sections/{id}/petition", {
          params: { path: { id: selected.id } },
          body: { purpose: purpose.trim() },
        }),
        "Could not submit this petition.",
      );
      onsent(saved);
      notice =
        selected.course.code +
        " · " +
        selected.section_code +
        " · Petition " +
        saved.status.toLowerCase() +
        ". No seat is reserved.";
      selected = undefined;
    } catch (e) {
      problem = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<div
  class="my-4 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-[#8a4805]"
>
  <div>
    <p class="font-semibold">Standard sections need a petition first</p>
    <p>Approval is separate from registration, and tuition settlement can differ across tracks.</p>
  </div>
  <button
    class={action}
    disabled={loading || busy}
    onclick={() => {
      notice = "";
      refresh();
    }}
  >
    {loading ? "Checking…" : "Refresh petitions"}
  </button>
</div>
{#if error}<p role="alert" class="mb-3 text-sm text-red-800">{error}</p>{/if}
{#if notice}<p role="status" class="mb-4 rounded-lg bg-[#e7f2ee] p-4 text-sm text-[#175c59]">
    {notice} If approved, register through the course catalog.
  </p>{/if}
<Records
  headings={["Course", "Credits", "Offered as", "Seats", "Action"]}
  empty={sections.length ? "" : "No results"}
>
  {#each sections as section (section.id)}
    {@const access = accessFor(section, petitions)}
    <tr>
      <td class="max-w-md">
        <span class="font-medium">{section.course.code} {section.course.name}</span>
        <p class="mt-1 text-xs text-slate-600">
          {section.section_code} · {scheduleSummary(section)}
        </p>
      </td>
      <td>{section.course.credits}</td>
      <td>
        {section.program_track === "PROJECT_BASED"
          ? "Đề án · " + section.term.code
          : "Standard offering"}
      </td>
      <td>{section.seats_available} of {section.capacity}</td>
      <td>
        {#if section.enrollment_id}<span class={badge}>Registered</span>
        {:else if access === "PREPARE"}<button
            class={action}
            disabled={loading}
            onclick={() => {
              selected = section;
              purpose = "";
              problem = "";
              notice = "";
            }}
          >
            Prepare petition
          </button>
        {:else if access === "SUBMITTED"}<span class="text-blue-800">Petition submitted</span>
        {:else if access === "REJECTED"}<span class="text-red-800">Petition rejected</span>
        {:else if access === "RESTRICTED"}Unavailable
        {:else if access === "UNKNOWN"}{loading ? "Checking…" : "Status unavailable"}
        {:else}
          {#if access === "APPROVED"}<p class="text-xs text-[#175c59]">Petition approved</p>{/if}
          {#if section.seats_available <= 0}Full{:else}
            <button class={action} disabled={locked} onclick={() => onchoose(section)}>
              Choose section
            </button>
          {/if}
        {/if}
      </td>
    </tr>
  {/each}
</Records>
{#if selected}
  <Editor
    title="Cross-registration petition"
    description={selected.course.code +
      " · " +
      selected.section_code +
      " · Standard offering · " +
      selected.course.credits +
      " credits"}
    submit="Send petition"
    {busy}
    error={problem}
    onclose={() => (selected = undefined)}
    onsave={send}
  >
    <label>
      Reason
      <textarea
        required
        maxlength="1000"
        class={field + " min-h-28 py-2"}
        bind:value={purpose}></textarea>
    </label>
    <p class="rounded-md bg-amber-50 p-3 text-amber-900">
      Sending a petition does not reserve a seat. You must register separately after approval.
    </p>
  </Editor>
{/if}
