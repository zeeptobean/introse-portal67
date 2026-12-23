<script lang="ts">
  import { formatVnd, tuitionBalance } from "../balance";
  import type { components } from "#lib/api";
  import type { PageProps } from "./$types";
  import Editor from "../../(staff)/Editor.svelte";
  import { action, result } from "../../(staff)/staff";
  let matches = $state<components["schemas"]["User"][]>([]);
  let preview = $state<{
    student_id: string;
    term_id: string;
    amount_vnd: number;
    note: string | null;
    balance: number;
  }>();
  import WarningIcon from "phosphor-svelte/lib/WarningIcon";
  import { api } from "#lib/api/client";

  type TuitionSummary = components["schemas"]["TuitionSummary"];

  let { data }: PageProps = $props();
  let studentRecordId = $state("");
  let loadedStudentId = $state<number | null>(null);
  let tuition = $state<TuitionSummary | null>(null);
  let chargeTermId = $state("");
  let paymentTermId = $state("");
  let chargeDescription = $state("");
  let chargeAmount = $state("");
  let paymentAmount = $state("");
  let paymentNote = $state("");
  let loadingStudent = $state(false);
  let savingCharge = $state(false);
  let savingPayment = $state(false);
  let errorMessage = $state("");
  let successMessage = $state("");

  const terms = $derived(data.terms);

  function clearSelection() {
    matches = [];
    tuition = null;
    loadedStudentId = null;
    preview = undefined;
    errorMessage = "";
    successMessage = "";
  }

  function parsePositiveInteger(value: string): number | null {
    if (!/^[1-9]\d*$/.test(value.trim())) return null;
    const parsed = Number(value);
    return Number.isSafeInteger(parsed) ? parsed : null;
  }

  function apiErrorMessage(value: unknown, fallback: string): string {
    if (
      typeof value === "object" &&
      value !== null &&
      "error" in value &&
      typeof value.error === "string"
    ) {
      return value.error;
    }
    return fallback;
  }

  function thrownErrorMessage(value: unknown): string {
    return value instanceof Error ? value.message : "The request could not be completed.";
  }

  async function fetchTuition(id: number): Promise<TuitionSummary> {
    const accessToken = localStorage.getItem("access_token");
    const {
      response,
      data,
      error: apiError,
    } = await api.GET("/api/affairs/staff/students/{id}/tuition", {
      params: { path: { id } },
      headers: { Authorization: `Bearer ${accessToken}` },
    });

    if (!response.ok) {
      throw new Error(
        apiErrorMessage(apiError, `Unable to load tuition (HTTP ${response.status}).`),
      );
    }
    if (!data) {
      throw new Error("The student tuition response was empty.");
    }
    return data;
  }

  async function refreshTuition(): Promise<void> {
    if (loadedStudentId === null) return;
    tuition = await fetchTuition(loadedStudentId);
  }

  async function findStudent(event: SubmitEvent) {
    event.preventDefault();
    if (loadingStudent || savingCharge || savingPayment) return;
    const q = studentRecordId.trim();
    if (!q) return;
    loadingStudent = true;
    clearSelection();
    paymentNote = "";
    paymentAmount = "";
    chargeDescription = "";
    chargeAmount = "";
    try {
      matches = result(
        await api.GET("/api/auth/staff/students", { params: { query: { q } } }),
        "Could not search the student directory.",
      );
      if (!matches.length) errorMessage = "No matching students. Try a student ID, name or email.";
    } catch (e) {
      errorMessage = thrownErrorMessage(e);
    } finally {
      loadingStudent = false;
    }
  }
  async function selectStudent(student: components["schemas"]["User"]) {
    if (loadingStudent || savingCharge || savingPayment) return;
    const id = parsePositiveInteger(student.id);
    if (!id) {
      errorMessage = "Invalid student record.";
      return;
    }
    loadingStudent = true;
    errorMessage = "";
    try {
      const record = await fetchTuition(id);
      if (record.student.id !== student.id)
        throw new Error("The tuition record does not match this student.");
      tuition = record;
      loadedStudentId = id;
      matches = [];
      chargeTermId = terms.find((t) => t.id === record.terms[0]?.term.id)?.id ?? terms[0]?.id ?? "";
      paymentTermId = chargeTermId;
    } catch (e) {
      errorMessage = thrownErrorMessage(e);
    } finally {
      loadingStudent = false;
    }
  }
  async function addCharge(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (loadedStudentId === null || !tuition) return;
    const amount = parsePositiveInteger(chargeAmount);
    if (!chargeTermId || !chargeDescription.trim() || amount === null || amount > 1_000_000_000) {
      errorMessage =
        "Choose a term and enter a description and a whole amount from 1 to 1,000,000,000 VND.";
      successMessage = "";
      return;
    }

    savingCharge = true;
    errorMessage = "";
    successMessage = "";
    try {
      const accessToken = localStorage.getItem("access_token");
      const { response, error: apiError } = await api.POST("/api/affairs/staff/charges", {
        headers: { Authorization: `Bearer ${accessToken}` },
        body: {
          student_id: tuition.student.id,
          term_id: chargeTermId,
          description: chargeDescription.trim(),
          amount_vnd: amount,
        },
      });
      if (!response.ok) {
        throw new Error(
          apiErrorMessage(apiError, `Unable to add charge (HTTP ${response.status}).`),
        );
      }

      chargeDescription = "";
      chargeAmount = "";
      successMessage = "Charge added.";
      try {
        await refreshTuition();
      } catch (error) {
        errorMessage = `Charge added, but the summary could not be refreshed: ${thrownErrorMessage(error)}`;
      }
    } catch (error) {
      errorMessage = thrownErrorMessage(error);
    } finally {
      savingCharge = false;
    }
  }

  function reviewPayment(event: SubmitEvent) {
    event.preventDefault();
    if (loadedStudentId === null || !tuition) return;
    const amount = parsePositiveInteger(paymentAmount);
    if (!paymentTermId || amount === null || amount > 1_000_000_000) {
      errorMessage = "Choose a term and enter a whole payment amount from 1 to 1,000,000,000 VND.";
      successMessage = "";
      return;
    }

    if (savingPayment || savingCharge || preview) return;
    const term = tuition.terms.find((t) => t.term.id === paymentTermId);
    preview = {
      student_id: tuition.student.id,
      term_id: paymentTermId,
      amount_vnd: amount,
      note: paymentNote.trim() || null,
      balance: term?.balance_vnd ?? 0,
    };
    errorMessage = "";
    successMessage = "";
  }
  async function recordPayment() {
    if (
      !preview ||
      !tuition ||
      tuition.student.id !== preview.student_id ||
      savingPayment ||
      savingCharge
    )
      return;
    const { student_id, term_id, amount_vnd, note } = preview;
    savingPayment = true;
    errorMessage = "";
    successMessage = "";
    try {
      const accessToken = localStorage.getItem("access_token");
      const { response, error: apiError } = await api.POST("/api/affairs/staff/payments", {
        headers: { Authorization: `Bearer ${accessToken}` },
        body: { student_id, term_id, amount_vnd, note },
      });
      if (!response.ok) {
        throw new Error(
          apiErrorMessage(apiError, `Unable to record payment (HTTP ${response.status}).`),
        );
      }

      paymentAmount = "";
      paymentNote = "";
      preview = undefined;
      successMessage = "Payment recorded.";
      try {
        await refreshTuition();
      } catch (error) {
        errorMessage = `Payment recorded, but the summary could not be refreshed: ${thrownErrorMessage(error)}`;
      }
    } catch (error) {
      errorMessage = thrownErrorMessage(error);
    } finally {
      preview = undefined;
      savingPayment = false;
    }
  }
</script>

<svelte:head>
  <title>Tuition management | Portal67</title>
</svelte:head>

<div class="mb-5">
  <h1 class="text-2xl font-bold tracking-tight text-brand-950">Tuition records</h1>
  <p class="mt-0.5 text-sm text-slate-600">
    View student balances, add charges, and record simulated payments.
  </p>
</div>

<form
  onsubmit={findStudent}
  class="mb-5 flex flex-wrap items-end gap-3 rounded-md border border-slate-300 bg-white p-4 shadow-sm"
>
  <label class="min-w-56 flex-1 text-sm font-medium text-slate-700">
    Student ID, name or email
    <input
      bind:value={studentRecordId}
      oninput={clearSelection}
      disabled={loadingStudent || savingCharge || savingPayment || !!preview}
      autocomplete="off"
      required
      class="mt-1 block w-full rounded border border-slate-300 px-3 py-2 font-normal shadow-sm focus:border-emerald-500 focus:outline-none focus:ring-1 focus:ring-emerald-500"
      placeholder="Search the student directory"
    />
  </label>
  <button
    type="submit"
    disabled={loadingStudent || savingCharge || savingPayment}
    class="rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-brand-900 disabled:cursor-not-allowed disabled:opacity-60"
  >
    {loadingStudent ? "Loading…" : "Find student"}
  </button>
</form>
{#if matches.length === 50}
  <p class="mb-2 text-sm text-slate-600">
    Showing up to 50 matches. Search by student ID to narrow the list.
  </p>
{/if}
{#if matches.length}
  <ul class="mb-5 divide-y divide-slate-200 rounded-lg border border-slate-300 bg-white">
    {#each matches as student (student.id)}<li
        class="flex flex-wrap items-center justify-between gap-2 p-4 text-sm"
      >
        <div>
          <strong>{student.full_name}</strong>
          · {student.institutional_id}
          <p class="text-slate-600">{student.email}</p>
        </div>
        <button class={action} disabled={loadingStudent} onclick={() => selectStudent(student)}>
          View tuition
        </button>
      </li>{/each}
  </ul>
{/if}
{#if errorMessage}
  <p
    role="alert"
    class="mb-4 rounded border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
  >
    {errorMessage}
  </p>
{/if}
{#if successMessage}
  <p
    role="status"
    class="mb-4 rounded border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
  >
    {successMessage}
  </p>
{/if}

{#if tuition}
  {@const total = tuitionBalance(tuition.balance_vnd)}
  <section class="mb-5 rounded-md border border-slate-300 bg-white p-4 shadow-sm">
    <h2 class="text-lg font-semibold text-brand-950">{tuition.student.full_name}</h2>
    <p class="mt-0.5 text-sm text-slate-600">
      Record #{tuition.student.id}
      {#if tuition.student.institutional_id}
        · Student ID {tuition.student.institutional_id}{/if}
      · {tuition.student.email}
    </p>
    <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
      <div class="rounded border border-slate-200 p-3">
        <p class="text-xs text-slate-500">Total charges</p>
        <p class="mt-1 text-lg font-bold text-brand-950">{formatVnd(tuition.charged_vnd)}</p>
      </div>
      <div class="rounded border border-slate-200 p-3">
        <p class="text-xs text-slate-500">Recorded payments</p>
        <p class="mt-1 text-lg font-bold text-brand-950">{formatVnd(tuition.paid_vnd)}</p>
      </div>
      <div class="rounded border border-slate-200 p-3">
        <p class={"text-xs font-semibold " + total.color}>{total.label} · All semesters</p>
        <p class={"mt-1 text-lg font-bold tabular-nums " + total.color}>{total.amount}</p>
      </div>
    </div>
  </section>

  <section class="mb-5 grid grid-cols-1 gap-4 lg:grid-cols-2">
    <form onsubmit={addCharge} class="rounded-md border border-slate-300 bg-white p-4 shadow-sm">
      <h2 class="font-semibold text-brand-950">Add a charge</h2>
      {#if terms.length > 0}
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Term
          <select
            bind:value={chargeTermId}
            class="mt-1 w-full rounded border border-slate-300 bg-white px-3 py-2"
          >
            {#each terms as term (term.id)}
              <option value={term.id}>{term.name || term.code}</option>
            {/each}
          </select>
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Description (up to 200 characters)
          <input
            bind:value={chargeDescription}
            maxlength="200"
            required
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Amount (VND)
          <input
            bind:value={chargeAmount}
            inputmode="numeric"
            pattern="[1-9][0-9]*"
            title="Enter whole dong from 1 to 1,000,000,000"
            required
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <button
          type="submit"
          disabled={savingCharge || savingPayment}
          class="mt-4 rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-60"
        >
          {savingCharge ? "Adding…" : "Add charge"}
        </button>
      {:else}
        <p class="mt-3 text-sm text-slate-600">No academic terms are available for charges.</p>
      {/if}
    </form>

    <form
      onsubmit={reviewPayment}
      class="rounded-md border border-slate-300 bg-white p-4 shadow-sm"
    >
      <h2 class="font-semibold text-brand-950">Record a payment</h2>
      {#if terms.length > 0}
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Term
          <select
            bind:value={paymentTermId}
            class="mt-1 w-full rounded border border-slate-300 bg-white px-3 py-2"
          >
            {#each terms as term (term.id)}
              <option value={term.id}>{term.name || term.code}</option>
            {/each}
          </select>
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Amount (VND)
          <input
            bind:value={paymentAmount}
            inputmode="numeric"
            pattern="[1-9][0-9]*"
            title="Enter whole dong from 1 to 1,000,000,000"
            required
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Reference or note (optional)
          <input
            bind:value={paymentNote}
            maxlength="500"
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <button
          type="submit"
          disabled={savingPayment || savingCharge}
          class="mt-4 rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-60"
        >
          Review payment
        </button>
      {:else}
        <p class="mt-3 text-sm text-slate-600">No academic terms are available for payments.</p>
      {/if}
    </form>
  </section>

  <h2 class="mb-3 text-lg font-semibold text-brand-950">Term records</h2>
  {#if tuition.terms.length === 0}
    <section
      class="rounded-md border border-slate-300 bg-white p-5 text-sm text-slate-600 shadow-sm"
    >
      No tuition records have been created for this student.
    </section>
  {:else}
    <div class="space-y-4">
      {#each tuition.terms as term (term.term.id)}
        {@const balance = tuitionBalance(term.balance_vnd)}
        <section class="overflow-hidden rounded-md border border-slate-300 bg-white shadow-sm">
          <div
            class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 px-4 py-3"
          >
            <h3 class="font-semibold text-brand-950">{term.term.name || term.term.code}</h3>
            <p class="text-sm text-slate-600">
              Charged {formatVnd(term.charged_vnd)} · Paid {formatVnd(term.paid_vnd)} ·
              <strong class={balance.color}>{balance.label} {balance.amount}</strong>
            </p>
          </div>
          <div
            class="grid grid-cols-1 divide-y divide-slate-200 sm:grid-cols-2 sm:divide-x sm:divide-y-0"
          >
            <div class="min-w-0 p-4">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-slate-500">Charges</h4>
              {#if term.charges.length > 0}
                <ul class="mt-2 space-y-2 text-sm">
                  {#each term.charges as charge (charge.id)}
                    <li class="flex items-start justify-between gap-3">
                      <span class="min-w-0 text-slate-700 [overflow-wrap:anywhere]">
                        {charge.description}
                      </span>
                      <span class="shrink-0 whitespace-nowrap tabular-nums text-slate-800">
                        {formatVnd(charge.amount_vnd)}
                      </span>
                    </li>
                  {/each}
                </ul>
              {:else}
                <p class="mt-2 text-sm text-slate-500">No charges.</p>
              {/if}
            </div>
            <div class="min-w-0 p-4">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-slate-500">Payments</h4>
              {#if term.payments.length > 0}
                <ul class="mt-2 space-y-2 text-sm">
                  {#each term.payments as payment (payment.id)}
                    <li class="flex items-start justify-between gap-3">
                      <span class="min-w-0 text-slate-700 [overflow-wrap:anywhere]">
                        {payment.note || `Payment #${payment.id}`}
                        {#if payment.status === "voided"}
                          <span class="text-red-700">(voided)</span>{/if}
                      </span>
                      <span class="shrink-0 whitespace-nowrap tabular-nums text-slate-800">
                        {formatVnd(payment.amount_vnd)}
                      </span>
                    </li>
                  {/each}
                </ul>
              {:else}
                <p class="mt-2 text-sm text-slate-500">No payments.</p>
              {/if}
            </div>
          </div>
        </section>
      {/each}
    </div>
  {/if}

  <div
    class="mt-5 flex items-start gap-3 rounded-md border border-blue-200 bg-blue-50 p-4 text-sm text-blue-800"
  >
    <WarningIcon size={18} class="mt-0.5 shrink-0" aria-hidden="true" />
    <p>Payments are simulated records only. No real bank transaction takes place.</p>
  </div>
{/if}

{#if preview && tuition}
  {@const after = tuitionBalance(preview.balance - preview.amount_vnd)}
  <Editor
    title="Confirm this payment"
    description="This updates the simulated ledger only. No bank transaction takes place."
    submit="Record payment"
    cancel="Back"
    busy={savingPayment}
    error=""
    onsave={recordPayment}
    onclose={() => (preview = undefined)}
  >
    <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-3 text-sm">
      <dt>Student</dt>
      <dd>{tuition.student.full_name} · {tuition.student.institutional_id}</dd>
      <dt>Semester</dt>
      <dd>{terms.find((t) => t.id === preview?.term_id)?.name}</dd>
      <dt>Amount</dt>
      <dd>{formatVnd(preview.amount_vnd)}</dd>
      <dt>Reference</dt>
      <dd class="min-w-0 [overflow-wrap:anywhere]">{preview.note || "—"}</dd>
      <dt>After payment</dt>
      <dd class={"font-semibold " + after.color}>{after.label} · {after.amount}</dd>
    </dl>
    {#if preview.amount_vnd > preview.balance}<p class="rounded-md bg-amber-50 p-3 text-amber-900">
        This amount exceeds the balance for this semester and would leave a credit.
      </p>{/if}
  </Editor>
{/if}
