<script lang="ts">
  import Toast from "#lib/Toast.svelte";
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import type { components } from "#lib/api";
  import { action, secondary, field, message, result } from "../(staff)/staff";
  import Editor from "../(staff)/Editor.svelte";
  type Profile = components["schemas"]["PersonalProfile"];
  let { onphoto }: { onphoto: (value: string) => void } = $props();
  const labels: Record<string, string> = {
    ethnicity: "Ethnicity",
    religion: "Religion",
    phone: "Phone",
    personal_email: "Personal email",
    current_address: "Current address",
    permanent_address: "Permanent address",
    emergency_contact: "Emergency contact",
  };
  const inputTypes: Record<string, string> = { personal_email: "email", phone: "tel" };
  const groups = [
    {
      title: "Self-declared details",
      edit: "Edit personal details",
      keys: ["ethnicity", "religion"],
    },
    {
      title: "Contact",
      edit: "Edit contact",
      keys: [
        "phone",
        "personal_email",
        "current_address",
        "permanent_address",
        "emergency_contact",
      ],
    },
  ];
  let profile = $state<Profile>(),
    draft = $state<Profile>(),
    mode = $state(""),
    busy = $state(false),
    problem = $state(""),
    notice = $state(""),
    error = $state("");
  let index = $state(-1),
    custom = $state<Profile["custom"][number]>({ kind: "text", label: "", value: "" });
  async function load() {
    problem = "";
    try {
      profile = result(
        await api.GET("/api/auth/me/profile"),
        "Could not load your personal details.",
      );
      onphoto(profile.photo);
    } catch (e) {
      problem = message(e);
    }
  }
  onMount(() => {
    void load();
  });
  function edit(title: string, i = -1) {
    if (!profile) return;
    draft = $state.snapshot(profile);
    mode = title;
    index = i;
    error = "";
    notice = "";
    custom = draft.custom[i] ?? { kind: "text", label: "", value: "" };
  }
  async function photo(file: File | undefined) {
    if (!draft || !file) return;
    error = "";
    if (!["image/png", "image/jpeg"].includes(file.type) || file.size > 512 * 1024) {
      error = "Choose a JPEG or PNG of at most 512 KiB.";
      return;
    }
    busy = true;
    try {
      const reader = new FileReader();
      draft.photo = await new Promise<string>((resolve, reject) => {
        reader.onload = () =>
          typeof reader.result === "string" ? resolve(reader.result) : reject();
        reader.onerror = () => reject();
        reader.readAsDataURL(file);
      });
    } catch {
      error = "Could not read this image.";
    } finally {
      busy = false;
    }
  }
  function link(value: string) {
    try {
      const url = new URL(value.includes("://") ? value : "https://" + value);
      if (["https:", "http:"].includes(url.protocol)) return url.href;
    } catch {
      return;
    }
  }
  async function save() {
    if (!draft || busy) return;
    const next = $state.snapshot(draft);
    if (mode === "Edit field" || mode === "Add field") {
      const item = { kind: custom.kind, label: custom.label.trim(), value: custom.value.trim() };
      if (
        !item.label ||
        !item.value ||
        next.custom.some(
          (c, i) => i !== index && c.label.trim().toLowerCase() === item.label.toLowerCase(),
        )
      ) {
        error = "Use a unique field name and a nonempty value.";
        return;
      }
      if (item.kind === "link" && !link(item.value)) {
        error = "Enter a valid website address.";
        return;
      }
      if (index === -1) next.custom.push(item);
      else next.custom[index] = item;
    }
    if (mode === "Remove field") next.custom.splice(index, 1);
    error = "";
    busy = true;
    try {
      const response = await api.PUT("/api/auth/me/profile", { body: next });
      if (response.response.status === 409) {
        draft = undefined;
        await load();
        notice =
          "Another session updated this profile. Review the latest details before editing again.";
        return;
      }
      profile = result(response, "Check your profile details and try again.");
      onphoto(profile.photo);
      draft = undefined;
      notice =
        mode === "Edit personal details"
          ? "Personal details saved. Your contact details are unchanged."
          : "Profile changes saved.";
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

{#if problem}<p role="alert" class="my-4 text-sm text-red-800">
    {problem}
    <button class={action} onclick={load}>Retry</button>
  </p>
{:else if profile}
  <div class="my-3 space-y-3 text-sm text-[#172c42]">
    <div class="flex flex-wrap items-center gap-3">
      <button class={secondary} onclick={() => edit("Change photo")}>Change photo</button>
      <button class={secondary} onclick={() => edit("Customize fields")}>Customize fields</button>
      {#if notice}<Toast message={notice} onclose={() => (notice = "")} />{/if}
    </div>
    {#each groups as group}
      <section class="rounded-lg border border-[#cbd3dd] bg-white p-5">
        <header class="mb-3 flex items-center justify-between gap-2">
          <h2 class="text-base font-semibold">{group.title}</h2>
          <button class={action} onclick={() => edit(group.edit)}>{group.edit}</button>
        </header>
        <dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each group.keys.filter((k) => !profile?.hidden.includes(k)) as key}
            <div class="min-w-0">
              <dt class="text-xs text-slate-600">{labels[key]}</dt>
              <dd class="mt-1 break-words">{profile.fields[key] || "—"}</dd>
            </div>
          {:else}<p class="text-slate-600">All fields are hidden.</p>{/each}
        </dl>
      </section>
    {/each}
    <section class="rounded-lg border border-[#cbd3dd] bg-white p-5">
      <header class="flex items-center justify-between">
        <h2 class="text-base font-semibold">My fields</h2>
        <button
          class={action}
          disabled={profile.custom.length >= 20}
          onclick={() => edit("Add field")}
        >
          Add field
        </button>
      </header>
      {#each profile.custom as item, i}
        <div class="mt-3 flex gap-3 border-t border-slate-200 pt-3">
          <div class="min-w-0 grow break-words">
            <p class="text-xs text-slate-600">{item.label}</p>
            {#if item.kind === "link" && link(item.value)}<a
                class="text-blue-800 underline"
                href={link(item.value)}
                rel="noreferrer"
                target="_blank"
              >
                {item.value}
              </a>{:else}{item.value}{/if}
          </div>
          <button class={action} onclick={() => edit("Edit field", i)}>Edit</button>
          <button class="text-red-800" onclick={() => edit("Remove field", i)}>Remove</button>
        </div>
      {:else}<p class="mt-2 text-xs text-slate-600">
          Add a private note or link to your profile.
        </p>{/each}
    </section>
  </div>
{:else}<p role="status" class="p-3 text-sm">Loading personal details…</p>{/if}
{#if draft}
  <Editor
    title={mode}
    description="These details are private to your account. Managed records remain unchanged."
    {busy}
    {error}
    submit={mode === "Remove field" ? "Remove field" : "Save changes"}
    onclose={() => (draft = undefined)}
    onsave={save}
  >
    {#if mode === "Change photo"}
      {#if draft.photo}<img
          class="h-24 w-24 rounded-full object-cover"
          src={draft.photo}
          alt="Profile preview"
        />
        <button
          type="button"
          class={action}
          onclick={() => {
            if (draft) draft.photo = "";
          }}
        >
          Remove photo
        </button>{/if}
      <label>
        JPEG or PNG, up to 512 KiB and 2048 × 2048 pixels
        <input
          class="mt-2 block"
          type="file"
          accept="image/png,image/jpeg"
          onchange={(e) => photo(e.currentTarget.files?.[0])}
        />
      </label>
    {:else if mode === "Customize fields"}
      <h3 class="font-semibold">Hide on my profile</h3>
      {#each Object.keys(labels) as key}<label>
          <input type="checkbox" value={key} bind:group={draft.hidden} />
          {labels[key]}
        </label>{/each}
    {:else if mode === "Remove field"}<p>Remove {custom.label} from your profile?</p>
    {:else if mode === "Add field" || mode === "Edit field"}
      <label>
        Field type
        <select class={field} bind:value={custom.kind}>
          <option value="text">Text</option>
          <option value="link">Link</option>
        </select>
      </label>
      <label>
        Label
        <input class={field} required maxlength="50" bind:value={custom.label} />
      </label>
      <label>
        Value
        <input
          class={field}
          inputmode={custom.kind === "link" ? "url" : "text"}
          required
          maxlength="300"
          bind:value={custom.value}
        />
      </label>
    {:else}
      <datalist id="religion-options">
        {#each ["Prefer not to say", "None", "Buddhism", "Catholicism"] as value}<option
            {value}
          ></option>{/each}
      </datalist>
      {#each groups.find((g) => g.edit === mode)?.keys ?? [] as key}
        <label>
          {labels[key]}
          <input
            class={field}
            list={key === "religion" ? "religion-options" : undefined}
            type={inputTypes[key] ?? "text"}
            maxlength="300"
            bind:value={draft.fields[key]}
          />
        </label>
      {/each}
    {/if}
  </Editor>
{/if}
