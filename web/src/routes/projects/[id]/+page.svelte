<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { getProject, updateProjectStatus } from '$lib/api/client';
  import type { Project, WorkPackage, Milestone } from '$lib/api/client';
  import RAGBadge from '$lib/components/ui/RAGBadge.svelte';
  import StatusBadge from '$lib/components/ui/StatusBadge.svelte';
  import BudgetBar from '$lib/components/ui/BudgetBar.svelte';
  import BudgetChart from '$lib/components/charts/BudgetChart.svelte';

  let project: Project | null = null;
  let workPackages: WorkPackage[] = [];
  let milestones: Milestone[] = [];
  let loading = true;
  let error = '';
  let saving = false;

  let showStatusModal = false;
  let newStatus = '';
  let newRAG = '';
  let statusNote = '';

  $: projectID = Number($page.params.id);

  $: budgetData = project ? [{
    name: 'Budget',
    planned: project.budget_planned,
    actual: project.budget_actual,
    forecast: project.budget_forecast
  }] : [];

  function fmt(n: number) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  function fmtDate(d?: string) {
    if (!d) return '—';
    return new Date(d).toLocaleDateString('en-CA');
  }

  function ragColor(rag?: string) {
    if (rag === 'red')   return '#FF3A5C';
    if (rag === 'amber') return '#FFAC2F';
    return '#00E5A0';
  }

  function varColor(v: number) {
    return v > 5 ? '#FF3A5C' : v > 0 ? '#FFAC2F' : '#00E5A0';
  }

  async function load() {
    loading = true;
    error = '';
    try {
      const res = await getProject(projectID);
      project = res.project;
      workPackages = res.work_packages ?? [];
      milestones = res.milestones ?? [];
    } catch (e) {
      error = String(e);
    } finally {
      loading = false;
    }
  }

  async function saveStatus() {
    if (!project || !newStatus) return;
    saving = true;
    try {
      await updateProjectStatus(projectID, newStatus, newRAG || 'green', statusNote);
      showStatusModal = false;
      await load();
    } catch (e) {
      alert('Failed to update: ' + e);
    } finally {
      saving = false;
    }
  }

  onMount(load);
</script>

<svelte:head>
  <title>{project?.name ?? 'Project'} — VoltPM</title>
</svelte:head>

<div style="padding:1.5rem; max-width:1400px; margin:0 auto;">

  <!-- Back -->
  <button
    on:click={() => goto('/projects')}
    style="display:inline-flex; align-items:center; gap:0.4rem; font-size:0.75rem; color:#3D5070; margin-bottom:1.25rem;
           background:none; border:none; cursor:pointer; font-family:'Syne',sans-serif;
           transition:color 0.15s;"
    on:mouseenter={(e) => (e.currentTarget.style.color='#00CFFF')}
    on:mouseleave={(e) => (e.currentTarget.style.color='#3D5070')}
  >
    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" style="width:12px;height:12px;">
      <path d="M10 3L5 8l5 5"/>
    </svg>
    Back to Projects
  </button>

  {#if loading}
    <div style="display:flex;align-items:center;justify-content:center;height:280px;gap:1rem;">
      <div style="width:32px;height:32px;border:2px solid #19253D;border-top-color:#00CFFF;border-radius:50%;animation:spin 0.8s linear infinite;"></div>
    </div>

  {:else if error}
    <div style="background:rgba(255,58,92,0.08);border:1px solid rgba(255,58,92,0.2);border-radius:10px;padding:1.5rem;color:#FF3A5C;">
      {error}
    </div>

  {:else if project}

    <!-- ── Header ─────────────────────────────────────────────── -->
    <div style="display:flex; align-items:flex-start; justify-content:space-between; margin-bottom:1.25rem; gap:1rem; flex-wrap:wrap;">
      <div style="flex:1; min-width:0;">
        <div style="display:flex; align-items:center; gap:0.75rem; flex-wrap:wrap; margin-bottom:0.4rem;">
          <h2 style="font-family:'Syne',sans-serif; font-weight:800; font-size:1.5rem; color:#D8E4F0; letter-spacing:-0.02em; line-height:1.2;">
            {project.name}
          </h2>
          <StatusBadge status={project.status} />
          {#if project.health}
            <RAGBadge rag={project.health.overall_rag} size="md" />
          {/if}
        </div>
        <p style="font-family:'JetBrains Mono',monospace; font-size:0.6875rem; color:#3D5070; letter-spacing:0.04em;">
          Phase: <span style="color:#6B84A8; text-transform:capitalize;">{project.phase}</span>
          &nbsp;·&nbsp;
          Priority: <span style="color:#6B84A8;">P{project.priority}</span>
          &nbsp;·&nbsp;
          {fmtDate(project.start_date)} → {fmtDate(project.end_date)}
        </p>
      </div>
      <button
        class="btn-primary"
        on:click={() => {
          newStatus = project?.status ?? '';
          newRAG = project?.health?.overall_rag ?? 'green';
          statusNote = '';
          showStatusModal = true;
        }}
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" style="width:13px;height:13px;">
          <path d="M8 1v6l3 3M15 8A7 7 0 1 1 1 8a7 7 0 0 1 14 0z"/>
        </svg>
        Update Status
      </button>
    </div>

    <!-- ── KPI strip ──────────────────────────────────────────── -->
    <div style="display:grid; grid-template-columns:repeat(4,1fr); gap:0.75rem; margin-bottom:1rem;">
      {#each [
        { label: 'BUDGET PLANNED', value: fmt(project.budget_planned), color: '#00CFFF' },
        { label: 'BUDGET ACTUAL',  value: fmt(project.budget_actual),  color: project.budget_actual > project.budget_planned ? '#FF3A5C' : '#00CFFF' },
        { label: 'FORECAST',       value: fmt(project.budget_forecast), color: '#FFAC2F' },
        { label: 'SCHEDULE VAR.',  value: `${project.schedule_variance > 0 ? '+' : ''}${project.schedule_variance.toFixed(0)}d`,
          color: varColor(project.schedule_variance) },
      ] as kpi, i}
        <div class="card" style="padding:1rem 1.25rem; animation: fadeUp 0.3s ease-out {0.06*i}s forwards; opacity:0;">
          <p style="font-size:0.6rem; font-weight:700; color:#3D5070; letter-spacing:0.14em; text-transform:uppercase; margin-bottom:0.5rem;">
            {kpi.label}
          </p>
          <p style="font-family:'JetBrains Mono',monospace; font-size:1.5rem; font-weight:600; color:{kpi.color}; line-height:1; letter-spacing:-0.03em;">
            {kpi.value}
          </p>
        </div>
      {/each}
    </div>

    <!-- ── Budget overview ────────────────────────────────────── -->
    <div style="display:grid; grid-template-columns:1fr 1fr; gap:0.75rem; margin-bottom:1rem;">

      <div class="card" style="padding:1.25rem 1.5rem; animation: fadeUp 0.35s ease-out 0.24s forwards; opacity:0;">
        <p class="section-label" style="margin-bottom:1rem;">Budget Utilization</p>
        <BudgetBar
          planned={project.budget_planned}
          actual={project.budget_actual}
          forecast={project.budget_forecast}
        />
        <div style="margin-top:1.5rem;">
          <BudgetChart data={budgetData} height="140px" />
        </div>
      </div>

      <!-- Health indicators -->
      {#if project.health}
        <div class="card" style="padding:1.25rem 1.5rem; animation: fadeUp 0.35s ease-out 0.3s forwards; opacity:0;">
          <p class="section-label" style="margin-bottom:1.25rem;">Health Indicators</p>
          <div style="display:grid; grid-template-columns:1fr 1fr; gap:1rem;">
            {#each [
              { label: 'Schedule', rag: project.health.schedule_rag },
              { label: 'Budget',   rag: project.health.budget_rag   },
              { label: 'Scope',    rag: project.health.scope_rag    },
              { label: 'Overall',  rag: project.health.overall_rag  },
            ] as h}
              <div style="
                padding:0.875rem 1rem;
                border-radius:8px;
                background:#0E1525;
                border:1px solid #19253D;
                display:flex; flex-direction:column; gap:0.625rem;
              ">
                <p style="font-size:0.65rem; font-weight:700; color:#3D5070; text-transform:uppercase; letter-spacing:0.1em;">
                  {h.label}
                </p>
                <RAGBadge rag={h.rag} size="sm" />
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>

    <!-- ── Milestones ─────────────────────────────────────────── -->
    {#if milestones.length > 0}
      <div class="card" style="overflow:hidden; margin-bottom:1rem; animation: fadeUp 0.35s ease-out 0.36s forwards; opacity:0;">
        <div style="padding:0.875rem 1.25rem; border-bottom:1px solid #19253D;">
          <p class="section-label">Milestones</p>
        </div>
        <table style="width:100%; border-collapse:collapse;">
          <thead>
            <tr style="border-bottom:1px solid #19253D;">
              <th class="table-header">Milestone</th>
              <th class="table-header">Planned</th>
              <th class="table-header">Actual</th>
              <th class="table-header">Status</th>
            </tr>
          </thead>
          <tbody>
            {#each milestones as m}
              <tr style="border-bottom:1px solid #0E1525;">
                <td class="table-cell" style="font-weight:600;">{m.name}</td>
                <td class="table-cell" style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#6B84A8;">
                  {fmtDate(m.planned_date)}
                </td>
                <td class="table-cell" style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#6B84A8;">
                  {fmtDate(m.actual_date)}
                </td>
                <td class="table-cell"><RAGBadge rag={m.status} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}

    <!-- ── Work Packages ──────────────────────────────────────── -->
    <div class="card" style="overflow:hidden; animation: fadeUp 0.35s ease-out 0.42s forwards; opacity:0;">
      <div style="padding:0.875rem 1.25rem; border-bottom:1px solid #19253D; display:flex; align-items:center; justify-content:space-between;">
        <p class="section-label">Work Packages</p>
        <span style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#3D5070;">
          {workPackages.length}
        </span>
      </div>
      <div style="overflow-x:auto;">
        <table style="width:100%; border-collapse:collapse;">
          <thead>
            <tr style="border-bottom:1px solid #19253D;">
              <th class="table-header">Subject</th>
              <th class="table-header">Type</th>
              <th class="table-header">Status</th>
              <th class="table-header">Assignee</th>
              <th class="table-header" style="min-width:140px;">Progress</th>
              <th class="table-header">Hours</th>
              <th class="table-header">Due</th>
            </tr>
          </thead>
          <tbody>
            {#each workPackages as wp}
              <tr
                class="table-row-hover"
                style="border-bottom:1px solid #0E1525;"
              >
                <td class="table-cell" style="font-weight:600; max-width:280px;">
                  <div style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" title={wp.subject}>
                    {wp.subject}
                  </div>
                </td>
                <td class="table-cell">
                  <span style="
                    font-family:'JetBrains Mono',monospace;
                    font-size:0.6rem;
                    color:#6B84A8;
                    background:#0E1525;
                    border:1px solid #19253D;
                    padding:0.15rem 0.45rem;
                    border-radius:3px;
                    text-transform:uppercase;
                    letter-spacing:0.08em;
                  ">{wp.type}</span>
                </td>
                <td class="table-cell"><StatusBadge status={wp.status} /></td>
                <td class="table-cell" style="font-size:0.75rem; color:#6B84A8; font-family:'JetBrains Mono',monospace;">
                  {wp.assignee_id || '—'}
                </td>
                <td class="table-cell">
                  <div style="display:flex; align-items:center; gap:0.5rem;">
                    <div style="flex:1; height:3px; border-radius:2px; background:#0E1525; overflow:hidden;">
                      <div style="
                        height:100%;
                        width:{wp.percent_done}%;
                        border-radius:2px;
                        background:{wp.percent_done === 100 ? '#00E5A0' : '#00CFFF'};
                        box-shadow: 0 0 4px {wp.percent_done === 100 ? 'rgba(0,229,160,0.5)' : 'rgba(0,207,255,0.4)'};
                        transition: width 0.4s ease;
                      "></div>
                    </div>
                    <span style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#6B84A8; white-space:nowrap;">
                      {wp.percent_done}%
                    </span>
                  </div>
                </td>
                <td class="table-cell" style="font-family:'JetBrains Mono',monospace; font-size:0.7rem; color:#6B84A8; white-space:nowrap;">
                  {wp.spent_hours.toFixed(0)}/{wp.estimated_hours.toFixed(0)}h
                </td>
                <td class="table-cell" style="font-family:'JetBrains Mono',monospace; font-size:0.7rem; color:#6B84A8;">
                  {fmtDate(wp.due_date)}
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="7" style="padding:3rem; text-align:center; color:#3D5070; font-size:0.875rem;">
                  No work packages for this project.
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

  {/if}
</div>

<!-- ── Status Modal ────────────────────────────────────────────── -->
{#if showStatusModal}
  <!-- svelte-ignore a11y-no-static-element-interactions -->
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <div
    on:click|self={() => (showStatusModal = false)}
    style="
      position:fixed; inset:0; z-index:50;
      background:rgba(0,0,0,0.7);
      display:flex; align-items:center; justify-content:center;
      padding:1rem;
      backdrop-filter: blur(4px);
    "
  >
    <div style="
      background:#090D1A;
      border:1px solid #1E2E4A;
      border-radius:12px;
      padding:1.75rem;
      width:100%; max-width:420px;
      box-shadow: 0 24px 64px rgba(0,0,0,0.8), 0 0 0 1px rgba(0,207,255,0.1);
      animation: fadeUp 0.2s ease-out forwards;
    ">
      <!-- Modal header -->
      <div style="display:flex; align-items:center; gap:0.75rem; margin-bottom:1.5rem;">
        <div style="
          width:32px; height:32px; border-radius:8px;
          background:rgba(0,207,255,0.1); border:1px solid rgba(0,207,255,0.2);
          display:flex; align-items:center; justify-content:center;
        ">
          <svg viewBox="0 0 16 16" fill="none" stroke="#00CFFF" stroke-width="1.5" style="width:14px;height:14px;">
            <path d="M8 1v6l3 3M15 8A7 7 0 1 1 1 8a7 7 0 0 1 14 0z"/>
          </svg>
        </div>
        <h3 style="font-family:'Syne',sans-serif; font-weight:700; font-size:1rem; color:#D8E4F0;">
          Update Status
        </h3>
      </div>

      <div style="display:flex; flex-direction:column; gap:1rem;">
        <div>
          <label style="display:block; font-size:0.6875rem; font-weight:700; color:#3D5070; text-transform:uppercase; letter-spacing:0.1em; margin-bottom:0.375rem;">
            Status
          </label>
          <select bind:value={newStatus} class="input" style="width:100%;">
            <option value="planning">Planning</option>
            <option value="active">Active</option>
            <option value="on_hold">On Hold</option>
            <option value="completed">Completed</option>
            <option value="cancelled">Cancelled</option>
          </select>
        </div>

        <div>
          <label style="display:block; font-size:0.6875rem; font-weight:700; color:#3D5070; text-transform:uppercase; letter-spacing:0.1em; margin-bottom:0.375rem;">
            Health (Overall RAG)
          </label>
          <select bind:value={newRAG} class="input" style="width:100%;">
            <option value="green">On Track</option>
            <option value="amber">At Risk</option>
            <option value="red">Off Track</option>
          </select>
        </div>

        <div>
          <label style="display:block; font-size:0.6875rem; font-weight:700; color:#3D5070; text-transform:uppercase; letter-spacing:0.1em; margin-bottom:0.375rem;">
            Note <span style="color:#1E2E4A; font-weight:400; text-transform:none;">(optional)</span>
          </label>
          <textarea
            bind:value={statusNote}
            rows="3"
            placeholder="Reason for status change…"
            class="input"
            style="width:100%; resize:none;"
          ></textarea>
        </div>
      </div>

      <div style="display:flex; gap:0.625rem; margin-top:1.5rem;">
        <button class="btn-secondary" style="flex:1;" on:click={() => (showStatusModal = false)}>
          Cancel
        </button>
        <button class="btn-primary" style="flex:1;" disabled={saving} on:click={saveStatus}>
          {saving ? 'Saving…' : 'Confirm'}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  @keyframes spin {
    from { transform: rotate(0deg); }
    to   { transform: rotate(360deg); }
  }
  @keyframes fadeUp {
    from { opacity: 0; transform: translateY(10px); }
    to   { opacity: 1; transform: translateY(0); }
  }
  .section-label {
    font-size: 0.6rem;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: #3D5070;
  }
</style>
