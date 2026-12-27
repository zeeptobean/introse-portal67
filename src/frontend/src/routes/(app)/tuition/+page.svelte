<script lang="ts">
  import { formatVnd, tuitionBalance } from "./balance";
  import type { components } from "#lib/api";
  import { secondary } from "../(staff)/staff";
  import type { PageProps } from "./$types";
  import WarningIcon from "phosphor-svelte/lib/WarningIcon";

  type TermTuition = components["schemas"]["TermTuition"];

  let { data }: PageProps = $props();

  let selectedIndex = $state(0);

  const tuition = $derived(data.tuition);
  const terms: TermTuition[] = $derived(tuition?.terms ?? []);
  const safeIndex = $derived(Math.min(selectedIndex, Math.max(0, terms.length - 1)));
  const selectedTerm = $derived(terms[safeIndex]);

  const dotColors = [
    "bg-blue-600",
    "bg-purple-600",
    "bg-emerald-600",
    "bg-amber-500",
    "bg-rose-500",
    "bg-cyan-600",
  ];

  const statusLabels: Record<string, string> = {
    no_charges: "No charges",
    unpaid: "Unpaid",
    partial: "Partially paid",
    paid: "Fully paid",
    credit: "Payments exceed charges",
  };

  function formatDate(iso: string): string {
    return new Date(iso).toLocaleDateString("en-GB", {
      day: "2-digit",
      month: "short",
      year: "numeric",
    });
  }
</script>

<svelte:head>
  <title>Tuition | Portal67</title>
</svelte:head>

<div class="mb-4 flex flex-wrap items-start justify-between gap-3">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Tuition</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      Charges and recorded payments for one semester. All amounts are illustrative.
    </p>
  </div>
  <a
    href={`/requests?type=TUITION_EXTENSION&semester=${encodeURIComponent(selectedTerm?.term.code ?? "")}`}
    class={secondary + " inline-flex items-center"}
  >
    Request an extension
  </a>
</div>

{#if !data.tuition}
  <section class="rounded-md border border-slate-300 bg-white p-6 text-sm text-slate-500 shadow-sm">
    Tuition information is unavailable right now. Please try again later.
  </section>
{:else if terms.length === 0}
  <section class="rounded-md border border-slate-300 bg-white p-6 text-sm text-slate-500 shadow-sm">
    You have no tuition records yet.
  </section>
{:else}
  <!-- Term selector -->
  <div class="mb-4 max-w-xs">
    <select
      aria-label="Tuition semester"
      bind:value={selectedIndex}
      class="w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-800 shadow-sm focus:border-emerald-500 focus:outline-none focus:ring-1 focus:ring-emerald-500"
    >
      {#each terms as term, i}
        <option value={i}>{term.term.name || term.term.code}</option>
      {/each}
    </select>
  </div>

  {#if selectedTerm}
    {@const balance = tuitionBalance(selectedTerm.balance_vnd)}
    <!-- Summary cards -->
    <div
      class="mb-5 grid grid-cols-1 divide-y divide-slate-200 rounded-md border border-slate-300 bg-white shadow-sm sm:grid-cols-3 sm:divide-x sm:divide-y-0"
    >
      <div class="p-5">
        <p class="text-xs text-slate-500">Total charges</p>
        <p class="mt-1 text-2xl font-bold text-brand-950">{formatVnd(selectedTerm.charged_vnd)}</p>
        <p class="mt-1 text-xs text-slate-500">
          {selectedTerm.charges.length}
          {selectedTerm.charges.length === 1 ? "charge" : "charges"}
        </p>
      </div>
      <div class="p-5">
        <p class="text-xs text-slate-500">Recorded payments</p>
        <p class="mt-1 text-2xl font-bold text-brand-950">{formatVnd(selectedTerm.paid_vnd)}</p>
        <p class="mt-1 text-xs text-slate-500">
          {selectedTerm.payments.filter((p) => p.status === "recorded").length} confirmed payments
        </p>
      </div>
      <div class="p-5">
        <p class={"text-xs font-semibold " + balance.color}>{balance.label}</p>
        <p class={"mt-1 text-2xl font-bold tabular-nums " + balance.color}>{balance.amount}</p>
        <p class="mt-1 text-xs text-slate-500">
          {statusLabels[selectedTerm.status] ?? selectedTerm.status}
          {#if selectedTerm.balance_vnd > 0 && selectedTerm.term.ends_on}<span
              class="text-slate-600"
            >
              · Semester ends {formatDate(selectedTerm.term.ends_on)}
            </span>{/if}
        </p>
      </div>
    </div>

    <!-- Charges & Payments -->
    <div class="grid grid-cols-1 gap-5 xl:grid-cols-3">
      <!-- Charges -->
      <div
        class="xl:col-span-2 overflow-hidden rounded-md border border-slate-300 bg-white shadow-sm"
      >
        <div class="border-b border-slate-200 px-5 py-3">
          <h2 class="text-sm font-semibold text-slate-800">Charges</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[24rem] table-fixed text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-500">
                <th class="px-5 py-2 font-medium">Charge</th>
                <th class="w-36 px-5 py-2 text-right font-medium">Amount</th>
              </tr>
            </thead>
            <tbody>
              {#each selectedTerm.charges as charge, i (charge.id)}
                <tr class="border-b border-slate-100 last:border-0">
                  <td class="px-5 py-3 align-top">
                    <span class="flex min-w-0 items-start gap-2.5 text-slate-800">
                      <span
                        class={`mt-1.5 h-2.5 w-2.5 shrink-0 rounded-sm ${dotColors[i % dotColors.length]}`}
                      ></span>
                      <span class="min-w-0 [overflow-wrap:anywhere]">
                        {charge.description}
                        <span class="mt-0.5 block text-xs text-slate-500">
                          Billed {formatDate(charge.created_at)}
                        </span>
                      </span>
                    </span>
                  </td>
                  <td
                    class="px-5 py-3 text-right align-top whitespace-nowrap tabular-nums text-slate-700"
                  >
                    {formatVnd(charge.amount_vnd)}
                  </td>
                </tr>
              {:else}
                <tr>
                  <td colspan="2" class="px-5 py-6 text-center text-sm text-slate-600">
                    No charges.
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>

      <!-- Payments -->
      <div class="overflow-hidden rounded-md border border-slate-300 bg-white shadow-sm">
        <div class="border-b border-slate-200 px-5 py-3">
          <h2 class="text-sm font-semibold text-slate-800">Payments</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[28rem] table-fixed text-sm">
            <thead>
              <tr class="border-b border-slate-200 text-left text-xs text-slate-500">
                <th class="px-5 py-2 font-medium">Reference</th>
                <th class="w-28 px-5 py-2 text-right font-medium">Date</th>
                <th class="w-32 px-5 py-2 text-right tabular-nums font-medium">Amount</th>
              </tr>
            </thead>
            <tbody>
              {#each selectedTerm.payments as payment (payment.id)}
                <tr class="border-b border-slate-100 last:border-0">
                  <td
                    class="px-5 py-3 align-top font-mono text-xs text-slate-700 [overflow-wrap:anywhere]"
                  >
                    {payment.note || `PAY-${payment.id}`}
                    {#if payment.status === "voided"}
                      <span
                        class="ml-1 rounded bg-red-50 px-1.5 py-0.5 text-[10px] font-semibold text-red-700"
                      >
                        voided
                      </span>
                    {/if}
                  </td>
                  <td
                    class="px-5 py-3 text-right align-top whitespace-nowrap text-xs text-slate-600"
                  >
                    {formatDate(payment.paid_at)}
                  </td>
                  <td
                    class="px-5 py-3 text-right align-top whitespace-nowrap tabular-nums text-slate-700"
                  >
                    {formatVnd(payment.amount_vnd)}
                  </td>
                </tr>
              {:else}
                <tr>
                  <td colspan="3" class="px-5 py-6 text-center text-sm text-slate-600">
                    No payments.
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Simulated records note -->
    <div
      class="mt-5 flex items-start gap-3 rounded-md border border-blue-200 bg-blue-50 p-4 text-sm text-blue-800"
    >
      <WarningIcon size={18} class="mt-0.5 shrink-0" aria-hidden="true" />
      <p>
        <span class="font-semibold">Simulated records.</span>
        Only recorded payments count toward tuition. No real bank transaction takes place in this prototype.
      </p>
    </div>
  {/if}
{/if}
