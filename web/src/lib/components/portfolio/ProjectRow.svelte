<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import type { Project } from '$api/client';
  import RAGBadge from '$components/ui/RAGBadge.svelte';
  import StatusBadge from '$components/ui/StatusBadge.svelte';
  import BudgetBar from '$components/ui/BudgetBar.svelte';

  export let project: Project;

  const dispatch = createEventDispatcher<{ select: { id: number } }>();

  function fmt(n: number) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  function fmtVariance(days: number) {
    if (Math.abs(days) < 1) return '—';
    return days > 0 ? `+${days.toFixed(0)}d` : `${days.toFixed(0)}d`;
  }
</script>

<tr
  class="hover:bg-slate-50 cursor-pointer transition-colors duration-75 animate-fade-in"
  on:click={() => dispatch('select', { id: project.id })}
>
  <td class="table-cell font-medium text-brand-700 hover:text-brand-900">
    {project.name}
  </td>
  <td class="table-cell">
    <StatusBadge status={project.status} />
  </td>
  <td class="table-cell">
    {#if project.health}
      <RAGBadge rag={project.health.overall_rag} />
    {:else}
      <span class="text-slate-300 text-xs">—</span>
    {/if}
  </td>
  <td class="table-cell w-40">
    <BudgetBar
      planned={project.budget_planned}
      actual={project.budget_actual}
      forecast={project.budget_forecast}
    />
    <p class="mt-1 text-xs text-slate-400">{fmt(project.budget_planned)} planned</p>
  </td>
  <td class="table-cell tabular-nums">
    <span
      class:text-red-600={project.schedule_variance > 5}
      class:text-amber-600={project.schedule_variance > 0 && project.schedule_variance <= 5}
      class:text-emerald-600={project.schedule_variance <= 0}
    >
      {fmtVariance(project.schedule_variance)}
    </span>
  </td>
  <td class="table-cell">
    <span class="text-xs text-slate-400 capitalize">{project.phase}</span>
  </td>
  <td class="table-cell">
    <span class="text-xs font-mono text-slate-500">P{project.priority}</span>
  </td>
</tr>
