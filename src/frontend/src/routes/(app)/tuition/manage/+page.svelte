<script lang="ts">
  import type { components } from "#lib/api";
  import type { PageProps } from "./$types";
  import WarningIcon from "phosphor-svelte/lib/WarningIcon";
  import { api } from "#lib/api/client";

  type TuitionSummary = components["schemas"]["TuitionSummary"];

  let { data }: PageProps = $props();
  let studentRecordId = $state("");
  let loadedStudentId = $state<number | null>(null);
  let tuition = $state<TuitionSummary | null>(null);
  let selectedTermId = $state("");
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

  $effect(() => {
    if (selectedTermId === "" && data.terms[0]) {
      selectedTermId = data.terms[0].id;
    }
  });

  function parsePositiveInteger(value: string): number | null {
    if (!/^[1-9]\d*$/.test(value.trim())) return null;
    const parsed = Number(value);
    return Number.isSafeInteger(parsed) ? parsed : null;
  }

  function formatVnd(amount: number): string {
    return `${amount.toLocaleString("en-US")} đ`;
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

  async function findStudent(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const id = parsePositiveInteger(studentRecordId);
    if (id === null) {
      errorMessage = "Enter a positive numeric student record ID.";
      successMessage = "";
      return;
    }

    loadingStudent = true;
    errorMessage = "";
    successMessage = "";
    tuition = null;
    loadedStudentId = null;
    try {
      tuition = await fetchTuition(id);
      loadedStudentId = id;
    } catch (error) {
      errorMessage = thrownErrorMessage(error);
    } finally {
      loadingStudent = false;
    }
  }

  async function addCharge(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (loadedStudentId === null || !tuition) return;
    const amount = parsePositiveInteger(chargeAmount);
    if (!selectedTermId || !chargeDescription.trim() || amount === null) {
      errorMessage = "Choose a term and enter a description and positive whole-dong amount.";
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
          term_id: selectedTermId,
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

  async function recordPayment(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    if (loadedStudentId === null || !tuition) return;
    const amount = parsePositiveInteger(paymentAmount);
    if (!selectedTermId || amount === null) {
      errorMessage = "Choose a term and enter a positive whole-dong payment amount.";
      successMessage = "";
      return;
    }

    savingPayment = true;
    errorMessage = "";
    successMessage = "";
    try {
      const accessToken = localStorage.getItem("access_token");
      const { response, error: apiError } = await api.POST("/api/affairs/staff/payments", {
        headers: { Authorization: `Bearer ${accessToken}` },
        body: {
          student_id: tuition.student.id,
          term_id: selectedTermId,
          amount_vnd: amount,
          note: paymentNote.trim() || null,
        },
      });
      if (!response.ok) {
        throw new Error(
          apiErrorMessage(apiError, `Unable to record payment (HTTP ${response.status}).`),
        );
      }

      paymentAmount = "";
      paymentNote = "";
      successMessage = "Payment recorded.";
      try {
        await refreshTuition();
      } catch (error) {
        errorMessage = `Payment recorded, but the summary could not be refreshed: ${thrownErrorMessage(error)}`;
      }
    } catch (error) {
      errorMessage = thrownErrorMessage(error);
    } finally {
      savingPayment = false;
    }
  }
</script>

<svelte:head>
  <title>Tuition management | Portal67</title>
</svelte:head>

<div class="mb-5">
  <h1 class="text-2xl font-bold tracking-tight text-brand-950">Tuition management</h1>
  <p class="mt-0.5 text-sm text-slate-600">
    View student balances, add charges, and record simulated payments.
  </p>
</div>

<form
  onsubmit={findStudent}
  class="mb-5 flex flex-wrap items-end gap-3 rounded-md border border-slate-300 bg-white p-4 shadow-sm"
>
  <label class="min-w-56 flex-1 text-sm font-medium text-slate-700">
    Student record ID
    <input
      bind:value={studentRecordId}
      inputmode="numeric"
      autocomplete="off"
      required
      class="mt-1 block w-full rounded border border-slate-300 px-3 py-2 font-normal shadow-sm focus:border-emerald-500 focus:outline-none focus:ring-1 focus:ring-emerald-500"
      placeholder="Numeric record ID"
    />
  </label>
  <button
    type="submit"
    disabled={loadingStudent}
    class="rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-brand-900 disabled:cursor-not-allowed disabled:opacity-60"
  >
    {loadingStudent ? "Loading…" : "Find student"}
  </button>
</form>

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
        <p class="text-xs text-slate-500">Balance</p>
        <p class="mt-1 text-lg font-bold text-brand-950">{formatVnd(tuition.balance_vnd)}</p>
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
            bind:value={selectedTermId}
            class="mt-1 w-full rounded border border-slate-300 bg-white px-3 py-2"
          >
            {#each terms as term (term.id)}
              <option value={term.id}>{term.name || term.code}</option>
            {/each}
          </select>
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Description
          <input
            bind:value={chargeDescription}
            required
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Amount (VND)
          <input
            bind:value={chargeAmount}
            inputmode="numeric"
            min="1"
            step="1"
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
      onsubmit={recordPayment}
      class="rounded-md border border-slate-300 bg-white p-4 shadow-sm"
    >
      <h2 class="font-semibold text-brand-950">Record a payment</h2>
      {#if terms.length > 0}
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Term
          <select
            bind:value={selectedTermId}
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
            min="1"
            step="1"
            required
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <label class="mt-3 block text-sm font-medium text-slate-700">
          Note (optional)
          <input
            bind:value={paymentNote}
            class="mt-1 w-full rounded border border-slate-300 px-3 py-2 font-normal"
          />
        </label>
        <button
          type="submit"
          disabled={savingPayment || savingCharge}
          class="mt-4 rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-900 disabled:opacity-60"
        >
          {savingPayment ? "Recording…" : "Record payment"}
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
        <section class="overflow-hidden rounded-md border border-slate-300 bg-white shadow-sm">
          <div
            class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 px-4 py-3"
          >
            <h3 class="font-semibold text-brand-950">{term.term.name || term.term.code}</h3>
            <p class="text-sm text-slate-600">
              Charged {formatVnd(term.charged_vnd)} · Paid {formatVnd(term.paid_vnd)} · Balance {formatVnd(
                term.balance_vnd,
              )}
            </p>
          </div>
          <div
            class="grid grid-cols-1 divide-y divide-slate-200 sm:grid-cols-2 sm:divide-x sm:divide-y-0"
          >
            <div class="p-4">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-slate-500">Charges</h4>
              {#if term.charges.length > 0}
                <ul class="mt-2 space-y-2 text-sm">
                  {#each term.charges as charge (charge.id)}
                    <li class="flex justify-between gap-3">
                      <span class="text-slate-700">{charge.description}</span>
                      <span class="shrink-0 tabular-nums text-slate-800">
                        {formatVnd(charge.amount_vnd)}
                      </span>
                    </li>
                  {/each}
                </ul>
              {:else}
                <p class="mt-2 text-sm text-slate-500">No charges.</p>
              {/if}
            </div>
            <div class="p-4">
              <h4 class="text-xs font-semibold uppercase tracking-wide text-slate-500">Payments</h4>
              {#if term.payments.length > 0}
                <ul class="mt-2 space-y-2 text-sm">
                  {#each term.payments as payment (payment.id)}
                    <li class="flex justify-between gap-3">
                      <span class="text-slate-700">
                        {payment.note || `Payment #${payment.id}`}
                        {#if payment.status === "voided"}
                          <span class="text-red-700">(voided)</span>{/if}
                      </span>
                      <span class="shrink-0 tabular-nums text-slate-800">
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
    <WarningIcon size={18} class="mt-0.5 shrink-0" />
    <p>Payments are simulated records only. No real bank transaction takes place.</p>
  </div>
{/if}
