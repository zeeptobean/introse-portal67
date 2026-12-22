<script lang="ts">
  import { onMount } from "svelte";
  import { terms } from "#lib/academics/data";
  import { api } from "#lib/api/client";
  import { examFields, examTime, type Exam } from "../exams/exams";
  import { dateKey, type Term } from "#lib/academics/calendar";
  import { formFor, minimumExpiry, type Templates } from "./forms";
  import type { RequestTypeCode } from "#lib/requests";
  import { field } from "../(staff)/staff";
  let {
    code,
    templates,
    semesters: providedTerms,
    values = $bindable(),
  }: {
    code: RequestTypeCode;
    templates: Templates;
    semesters?: Term[];
    values: Record<string, string | number | undefined>;
  } = $props();
  let fetchedTerms = $state<Term[]>([]);
  const semesters = $derived(providedTerms ?? fetchedTerms);
  let exams = $state<Exam[]>([]);
  let scheduleError = $state(false);
  onMount(() => {
    // Direct request links do not have the list page's semester filter.
    if (!providedTerms && form.fields.some((item) => item.name === "semester")) {
      void terms()
        .then((list) => (fetchedTerms = list))
        .catch(() => {
          // The text field still accepts the semester code without suggestions.
        });
    }
    if (code !== "EXAM_POSTPONEMENT") return;
    void api
      .GET("/api/registration/me/exams")
      .then(({ data }) => {
        if (data) exams = data;
        else scheduleError = true;
      })
      .catch(() => {
        scheduleError = true;
      });
  });
  const listId = $props.id();
  const form = $derived(formFor(code, templates));
</script>

<div class="grid gap-3 sm:grid-cols-2">
  {#if code === "EXAM_POSTPONEMENT" && exams.length}
    <label class="text-sm font-medium sm:col-span-2">
      Fill from my exam schedule
      <select
        class={field}
        onchange={(e) => {
          const exam = exams.find((item) => item.id === e.currentTarget.value);
          if (exam) Object.assign(values, examFields(exam));
          e.currentTarget.value = "";
        }}
      >
        <option value="">Choose an exam to fill the fields below</option>
        {#each exams as exam (exam.id)}
          {@const info = examFields(exam)}
          <option value={exam.id}>
            {info.exam} · {info.exam_date} · {examTime(exam.starts_at, exam.ends_at)} (UTC+7)
          </option>
        {/each}
      </select>
    </label>
  {:else if scheduleError}
    <p class="text-sm sm:col-span-2">Exam schedule unavailable. Enter the exam and date below.</p>
  {/if}
  {#if code === "OTHER" && (values.field === "full_name" || values.field === "date_of_birth") && "correct_value" in values}
    {@const birthDate = values.field === "date_of_birth"}
    <label class="text-sm font-medium">
      Correct {birthDate ? "date of birth" : "full name"}
      <input
        class={field}
        required
        type={birthDate ? "date" : "text"}
        max={birthDate ? dateKey(new Date()) : undefined}
        maxlength="1000"
        bind:value={values.correct_value}
      />
    </label>
  {:else}
    {#each form.fields as item (item.name)}
      {@const minimum = item.type === "number" ? 1 : undefined}
      <label class="text-sm font-medium">
        {item.label}{item.required ? "" : " (optional)"}
        {#if item.name === "language"}
          <select class={field} required bind:value={values[item.name]}>
            <option value="">Select language</option>
            <option>Vietnamese</option>
            <option>English</option>
          </select>
        {:else if item.name === "semester" && semesters.length}
          <input
            class={field}
            list={listId}
            required={item.required}
            maxlength="1000"
            bind:value={values[item.name]}
            placeholder="Enter a semester code"
          />
          <datalist id={listId}>
            {#each semesters as term (term.id)}<option value={term.code}>{term.name}</option>{/each}
          </datalist>
        {:else}
          <input
            class={field}
            type={item.type}
            required={item.required}
            min={item.name === "expiry_date" ? minimumExpiry(values.issue_date) : minimum}
            step={item.type === "number" ? 1 : undefined}
            maxlength="1000"
            bind:value={values[item.name]}
          />
        {/if}
      </label>
    {/each}
  {/if}
</div>
