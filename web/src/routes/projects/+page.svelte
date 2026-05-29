<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { listProjects } from '$lib/api/client';
  import type { Project } from '$lib/api/client';
  import RAGBadge from '$lib/components/ui/RAGBadge.svelte';
  import StatusBadge from '$lib/components/ui/StatusBadge.svelte';
  import BudgetBar from '$lib/components/ui/BudgetBar.svelte';

  let projects: Project[] = [];
  let total = 0;
  let loading = true;
  let error = '';

  let page = 0;
  let pageSize = 50;
  let filterStatus = '';
  let filterRAG = '';
  let sortBy = 'priority';
  let sortDir = 'asc';
  let searchTerm = '';

  $: filteredLocal = projects.filter((p) =>
    !searchTerm || p.name.toLowerCase().includes(searchTerm.toLowerCase())
  );

  function fmt(n: number) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  async function load() {
    loading = true;
    error = '';
    try {
      const res = await listProjects({ page, page_size: pageSize, status: filterStatus, rag: filterRAG, sort_by: sortBy, sort_dir: sortDir });
      projects = res.projects ?? [];
      total = res.total ?? 0;
    } catch (e) {
      error = String(e);
    } finally {
      loading = false;
    }
  }

  function sort(field: string) {
    if (sortBy === field) {
      sortDir = sortDir === 'asc' ? 'desc' : 'asc';
    } else {
      sortBy = field;
      sortDir = 'asc';
    }
    load();
  }

  onMount(load);
</script>

<svelte:head><title>VoltPM — Projects</title></svelte:head>

<div style="padding: 1.5rem; display: flex; flex-direction: column; gap: 1.25rem;">

  <!-- Header -->
  <div style="display: flex; align-items: center; justify-content: space-between;">
    <div>
      <h2 style="font-family: 'Syne', sans-serif; font-size: 1.5rem; font-weight: 800; color: #D8E4F0; letter-spacing: -0.01em;">
        Projects
      </h2>
      <p style="font-family: 'JetBrains Mono', monospace; font-size: 0.7rem; color: #3D5070; margin-top: 2px;">
        {total} total
      </p>
    </div>
  </div>

  <!-- Filter bar -->
  <div style="
    background: #0A0F1E;
    border: 1px solid #19253D;
    border-radius: 8px;
    padding: 0.75rem 1rem;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem;
  ">
    <input
      type="search"
      placeholder="Search projects…"
      style="
        font-family: 'Syne', sans-serif;
        font-size: 0.8125rem;
        background: #090D1A;
        border: 1px solid #19253D;
        border-radius: 6px;
        padding: 0.375rem 0.75rem;
        color: #D8E4F0;
        width: 14rem;
        outline: none;
        transition: border-color 0.2s;
      "
      bind:value={searchTerm}
    />
    <select
      style="
        font-family: 'Syne', sans-serif;
        font-size: 0.8125rem;
        background: #090D1A;
        border: 1px solid #19253D;
        border-radius: 6px;
        padding: 0.375rem 0.75rem;
        color: #D8E4F0;
        cursor: pointer;
        outline: none;
      "
      bind:value={filterStatus}
      on:change={load}
    >
      <option value="">All Statuses</option>
      <option value="planning">Planning</option>
      <option value="active">Active</option>
      <option value="on_hold">On Hold</option>
      <option value="completed">Completed</option>
      <option value="cancelled">Cancelled</option>
    </select>
    <select
      style="
        font-family: 'Syne', sans-serif;
        font-size: 0.8125rem;
        background: #090D1A;
        border: 1px solid #19253D;
        border-radius: 6px;
        padding: 0.375rem 0.75rem;
        color: #D8E4F0;
        cursor: pointer;
        outline: none;
      "
      bind:value={filterRAG}
      on:change={load}
    >
      <option value="">All Health</option>
      <option value="green">On Track</option>
      <option value="amber">At Risk</option>
      <option value="red">Off Track</option>
    </select>
    <button
      style="
        font-family: 'Syne', sans-serif;
        font-size: 0.75rem;
        font-weight: 600;
        background: transparent;
        border: 1px solid #19253D;
        border-radius: 6px;
        padding: 0.375rem 0.875rem;
        color: #6B84A8;
        cursor: pointer;
        margin-left: auto;
        transition: color 0.2s, border-color 0.2s;
      "
      on:click={load}
    >↻ Refresh</button>
  </div>

  {#if loading}
    <div style="display: flex; justify-content: center; align-items: center; gap: 0.75rem; padding: 4rem 0; color: #3D5070; font-family: 'Syne', sans-serif; font-size: 0.875rem;">
      <span style="display: inline-block; animation: spin 1s linear infinite; font-size: 1.25rem;">◌</span>
      Loading projects…
    </div>
  {:else if error}
    <div style="background: rgba(255,58,92,0.08); border: 1px solid rgba(255,58,92,0.3); border-radius: 8px; padding: 1.25rem; color: #FF3A5C; font-family: 'Syne', sans-serif; font-size: 0.875rem;">
      {error}
    </div>
  {:else}
    <!-- Table -->
    <div style="background: #0A0F1E; border: 1px solid #19253D; border-radius: 8px; overflow: hidden;">
      <div style="overflow-x: auto;">
        <table style="width: 100%; border-collapse: collapse;">
          <thead>
            <tr style="background: #090D1A; border-bottom: 1px solid #19253D;">
              <th
                class="table-header"
                style="cursor: pointer;"
                on:click={() => sort('name')}
              >
                Project {sortBy === 'name' ? (sortDir === 'asc' ? '↑' : '↓') : ''}
              </th>
              <th class="table-header">Status</th>
              <th class="table-header">Health</th>
              <th
                class="table-header"
                style="cursor: pointer;"
                on:click={() => sort('budget')}
              >
                Budget {sortBy === 'budget' ? (sortDir === 'asc' ? '↑' : '↓') : ''}
              </th>
              <th class="table-header">Schedule Var.</th>
              <th class="table-header">Phase</th>
              <th
                class="table-header"
                style="cursor: pointer;"
                on:click={() => sort('priority')}
              >
                Priority {sortBy === 'priority' ? (sortDir === 'asc' ? '↑' : '↓') : ''}
              </th>
            </tr>
          </thead>
          <tbody>
            {#each filteredLocal as project (project.id)}
              <tr
                class="table-row-hover"
                style="border-bottom: 1px solid #0E1525; cursor: pointer; transition: background 0.15s;"
                on:click={() => goto(`/projects/${project.id}`)}
              >
                <td class="table-cell" style="font-weight: 600; color: #00CFFF;">{project.name}</td>
                <td class="table-cell"><StatusBadge status={project.status} /></td>
                <td class="table-cell">
                  {#if project.health}
                    <RAGBadge rag={project.health.overall_rag} />
                  {:else}
                    <span style="color: #19253D; font-size: 0.75rem;">—</span>
                  {/if}
                </td>
                <td class="table-cell" style="width: 11rem; min-width: 11rem;">
                  <BudgetBar
                    planned={project.budget_planned}
                    actual={project.budget_actual}
                    forecast={project.budget_forecast}
                  />
                  <p style="font-family: 'JetBrains Mono', monospace; font-size: 0.65rem; color: #3D5070; margin-top: 4px;">{fmt(project.budget_planned)}</p>
                </td>
                <td class="table-cell" style="font-family: 'JetBrains Mono', monospace; font-size: 0.8125rem;">
                  <span style="color: {project.schedule_variance > 5 ? '#FF3A5C' : project.schedule_variance > 0 ? '#FFAC2F' : '#00E5A0'};">
                    {project.schedule_variance > 0 ? '+' : ''}{project.schedule_variance.toFixed(0)}d
                  </span>
                </td>
                <td class="table-cell" style="font-size: 0.75rem; color: #6B84A8; text-transform: capitalize;">{project.phase}</td>
                <td class="table-cell">
                  <span style="
                    font-family: 'JetBrains Mono', monospace;
                    font-size: 0.7rem;
                    font-weight: 600;
                    background: rgba(0,207,255,0.08);
                    border: 1px solid rgba(0,207,255,0.2);
                    color: #00CFFF;
                    padding: 0.15rem 0.5rem;
                    border-radius: 4px;
                  ">P{project.priority}</span>
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="7" style="padding: 2.5rem 1rem; text-align: center; font-family: 'Syne', sans-serif; font-size: 0.875rem; color: #3D5070;">
                  No projects found.
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      {#if total > pageSize}
        <div style="
          padding: 0.75rem 1rem;
          border-top: 1px solid #19253D;
          display: flex;
          align-items: center;
          justify-content: space-between;
          font-family: 'JetBrains Mono', monospace;
          font-size: 0.7rem;
          color: #3D5070;
        ">
          <span>Showing {page * pageSize + 1}–{Math.min((page + 1) * pageSize, total)} of {total}</span>
          <div style="display: flex; gap: 0.5rem;">
            <button
              class="btn-secondary"
              style="font-size: 0.75rem;"
              disabled={page === 0}
              on:click={() => { page--; load(); }}
            >← Prev</button>
            <button
              class="btn-secondary"
              style="font-size: 0.75rem;"
              disabled={(page + 1) * pageSize >= total}
              on:click={() => { page++; load(); }}
            >Next →</button>
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  @keyframes spin {
    to { transform: rotate(360deg); }
  }
</style>
