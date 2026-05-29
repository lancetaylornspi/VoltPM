<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { listPortfolios, getPortfolioSummary } from '$lib/api/client';
  import { portfolioStore, portfolioActions } from '$lib/stores/portfolio';
  import BudgetChart from '$lib/components/charts/BudgetChart.svelte';
  import HealthHeatmap from '$lib/components/charts/HealthHeatmap.svelte';

  let selectedPortfolioID: number | null = null;
  let filterStatus = '';
  let filterRAG = '';
  let searchTerm = '';
  let loaded = false;

  $: state = $portfolioStore;
  $: programs = state.programs;
  $: allProjects = programs.flatMap((pg) => pg.projects ?? []);

  $: filteredProjects = allProjects.filter((pr) => {
    if (filterStatus && pr.status !== filterStatus) return false;
    if (filterRAG && pr.health?.overall_rag !== filterRAG) return false;
    if (searchTerm && !pr.name.toLowerCase().includes(searchTerm.toLowerCase())) return false;
    return true;
  });

  $: budgetChartData = programs.slice(0, 8).map((pg) => ({
    name: pg.name.length > 18 ? pg.name.slice(0, 16) + '…' : pg.name,
    planned: pg.budget_total,
    actual: pg.budget_spent,
    forecast: pg.budget_spent * 1.07,
  }));

  $: totalBudget  = state.selectedPortfolio?.total_budget  ?? 0;
  $: spentBudget  = state.selectedPortfolio?.spent_budget   ?? 0;
  $: budgetPct    = totalBudget > 0 ? (spentBudget / totalBudget) * 100 : 0;
  $: healthTotal  = (state.selectedPortfolio?.health_green ?? 0)
                  + (state.selectedPortfolio?.health_amber ?? 0)
                  + (state.selectedPortfolio?.health_red   ?? 0);
  $: healthPct    = healthTotal > 0
    ? ((state.selectedPortfolio?.health_green ?? 0) / healthTotal) * 100 : 0;

  // Health rail segments (% widths)
  $: railGreen = healthTotal > 0 ? ((state.selectedPortfolio?.health_green ?? 0) / healthTotal) * 100 : 0;
  $: railAmber = healthTotal > 0 ? ((state.selectedPortfolio?.health_amber ?? 0) / healthTotal) * 100 : 0;
  $: railRed   = healthTotal > 0 ? ((state.selectedPortfolio?.health_red   ?? 0) / healthTotal) * 100 : 0;

  function fmt(n: number): string {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  function fmtDate(d?: string): string {
    if (!d) return '—';
    return new Date(d).toLocaleDateString('en-CA');
  }

  function ragColor(rag?: string): string {
    if (rag === 'red')   return '#FF3A5C';
    if (rag === 'amber') return '#FFAC2F';
    return '#00E5A0';
  }

  function statusLabel(s: string): string {
    const m: Record<string,string> = {
      planning: 'Planning', active: 'Active', on_hold: 'On Hold',
      completed: 'Completed', cancelled: 'Cancelled'
    };
    return m[s] ?? s;
  }

  function statusColor(s: string): { bg: string; color: string } {
    const m: Record<string, { bg: string; color: string }> = {
      active:    { bg: 'rgba(0,207,255,0.1)',   color: '#00CFFF' },
      planning:  { bg: 'rgba(107,132,168,0.1)', color: '#6B84A8' },
      on_hold:   { bg: 'rgba(255,172,47,0.1)',  color: '#FFAC2F' },
      completed: { bg: 'rgba(0,229,160,0.1)',   color: '#00E5A0' },
      cancelled: { bg: 'rgba(61,80,112,0.1)',   color: '#3D5070' },
    };
    return m[s] ?? { bg: 'rgba(107,132,168,0.1)', color: '#6B84A8' };
  }

  async function loadPortfolio(id: number) {
    portfolioActions.setLoading(true);
    try {
      const res = await getPortfolioSummary(id);
      portfolioActions.setSelectedPortfolio(res.portfolio, res.programs);
      selectedPortfolioID = id;
    } catch (e) {
      portfolioActions.setError(String(e));
    }
  }

  onMount(async () => {
    portfolioActions.setLoading(true);
    try {
      const res = await listPortfolios();
      portfolioActions.setPortfolios(res.portfolios ?? []);
      if (res.portfolios?.length > 0) {
        await loadPortfolio(res.portfolios[0].id);
      }
    } catch (e) {
      portfolioActions.setError(String(e));
    } finally {
      loaded = true;
    }
  });
</script>

<svelte:head><title>VoltPM — Portfolio</title></svelte:head>

<div style="padding: 1.5rem; max-width: 1600px; margin: 0 auto;">

  <!-- ── Page header ──────────────────────────────────────────── -->
  <div style="display:flex; align-items:flex-start; justify-content:space-between; margin-bottom:1.5rem; flex-wrap:wrap; gap:0.75rem;">
    <div>
      <p style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#3D5070; letter-spacing:0.12em; text-transform:uppercase; margin-bottom:4px;">
        Capital Portfolio
      </p>
      <h2 style="font-family:'Syne',sans-serif; font-weight:800; font-size:1.5rem; color:#D8E4F0; letter-spacing:-0.02em; line-height:1.15;">
        {state.selectedPortfolio?.name ?? 'Loading…'}
      </h2>
      {#if state.selectedPortfolio?.description}
        <p style="font-size:0.8125rem; color:#6B84A8; margin-top:0.25rem; max-width:600px;">
          {state.selectedPortfolio.description}
        </p>
      {/if}
    </div>
    <div style="display:flex; align-items:center; gap:0.5rem; flex-wrap:wrap;">
      {#if state.portfolios.length > 1}
        <select
          class="input"
          bind:value={selectedPortfolioID}
          on:change={() => selectedPortfolioID && loadPortfolio(selectedPortfolioID)}
          style="min-width:180px;"
        >
          {#each state.portfolios as pf}
            <option value={pf.id}>{pf.name}</option>
          {/each}
        </select>
      {/if}
      <button class="btn-ghost" on:click={() => selectedPortfolioID && loadPortfolio(selectedPortfolioID)}>
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" class="w-3.5 h-3.5">
          <path d="M14 8A6 6 0 1 1 8 2M14 2v4h-4"/>
        </svg>
        Refresh
      </button>
    </div>
  </div>

  {#if state.loading}
    <!-- Loading state -->
    <div style="display:flex; flex-direction:column; align-items:center; justify-content:center; height:320px; gap:1rem;">
      <div style="
        width:40px; height:40px;
        border: 2px solid #19253D;
        border-top-color: #00CFFF;
        border-radius:50%;
        animation: spin 0.8s linear infinite;
      "></div>
      <p style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#3D5070; letter-spacing:0.08em;">
        LOADING PORTFOLIO…
      </p>
    </div>

  {:else if state.error}
    <div style="
      background: rgba(255,58,92,0.08);
      border: 1px solid rgba(255,58,92,0.2);
      border-radius:10px; padding:1.5rem;
      color:#FF3A5C;
    ">
      <p style="font-weight:700; margin-bottom:0.25rem;">Failed to load portfolio</p>
      <p style="font-size:0.8125rem; opacity:0.8;">{state.error}</p>
    </div>

  {:else if state.selectedPortfolio}

    <!-- ── Health Power Rail ───────────────────────────────────── -->
    <div class="card" style="padding:1.25rem 1.5rem; margin-bottom:1rem; animation: fadeUp 0.3s ease-out forwards;">
      <div style="display:flex; align-items:center; justify-content:space-between; margin-bottom:0.75rem;">
        <p class="section-label">Portfolio Health</p>
        <div style="display:flex; align-items:center; gap:1.5rem;">
          <div style="display:flex; align-items:center; gap:0.4rem;">
            <span style="width:6px;height:6px;border-radius:50%;background:#00E5A0;box-shadow:0 0 6px #00E5A0;display:inline-block;"></span>
            <span style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#00E5A0;">{state.selectedPortfolio.health_green} On Track</span>
          </div>
          <div style="display:flex; align-items:center; gap:0.4rem;">
            <span style="width:6px;height:6px;border-radius:50%;background:#FFAC2F;box-shadow:0 0 6px #FFAC2F;display:inline-block;"></span>
            <span style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#FFAC2F;">{state.selectedPortfolio.health_amber} At Risk</span>
          </div>
          <div style="display:flex; align-items:center; gap:0.4rem;">
            <span style="width:6px;height:6px;border-radius:50%;background:#FF3A5C;box-shadow:0 0 6px #FF3A5C;display:inline-block;"></span>
            <span style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; color:#FF3A5C;">{state.selectedPortfolio.health_red} Off Track</span>
          </div>
          <span style="font-family:'JetBrains Mono',monospace; font-size:0.8rem; font-weight:600; color:#D8E4F0;">
            {healthPct.toFixed(0)}% healthy
          </span>
        </div>
      </div>
      <!-- The power rail -->
      <div style="
        height:12px; border-radius:6px; overflow:hidden;
        background:#0E1525; border:1px solid #19253D;
        display:flex;
      ">
        {#if railGreen > 0}
          <div style="
            width:{railGreen}%; height:100%;
            background: linear-gradient(90deg, #00B87C, #00E5A0);
            box-shadow: 0 0 8px rgba(0,229,160,0.5);
            transition: width 0.8s ease;
          "></div>
        {/if}
        {#if railAmber > 0}
          <div style="
            width:{railAmber}%; height:100%;
            background: linear-gradient(90deg, #E08800, #FFAC2F);
            box-shadow: 0 0 8px rgba(255,172,47,0.4);
            transition: width 0.8s ease;
          "></div>
        {/if}
        {#if railRed > 0}
          <div style="
            width:{railRed}%; height:100%;
            background: linear-gradient(90deg, #C00020, #FF3A5C);
            box-shadow: 0 0 8px rgba(255,58,92,0.5);
            transition: width 0.8s ease;
          "></div>
        {/if}
      </div>
    </div>

    <!-- ── KPI Grid ─────────────────────────────────────────────── -->
    <div style="display:grid; grid-template-columns:repeat(6,1fr); gap:0.75rem; margin-bottom:1rem;">

      {#each [
        { label:'TOTAL PROJECTS',  value: state.selectedPortfolio.project_count, suffix:'', accent:'#00CFFF', icon:'◈' },
        { label:'TOTAL BUDGET',    value: fmt(totalBudget), suffix:'', accent:'#00CFFF', mono:false },
        { label:'SPENT',           value: fmt(spentBudget), suffix:'', sub: `${budgetPct.toFixed(1)}% utilized`, accent: budgetPct > 90 ? '#FF3A5C' : budgetPct > 75 ? '#FFAC2F' : '#00E5A0' },
        { label:'ON TRACK',        value: state.selectedPortfolio.health_green, suffix:'', accent:'#00E5A0' },
        { label:'AT RISK',         value: state.selectedPortfolio.health_amber, suffix:'', accent:'#FFAC2F' },
        { label:'OFF TRACK',       value: state.selectedPortfolio.health_red,   suffix:'', accent:'#FF3A5C' },
      ] as kpi, i}
        <div class="card" style="
          padding:1.125rem 1.25rem;
          animation: fadeUp 0.35s ease-out forwards;
          animation-delay: {0.06 * i}s;
          opacity:0;
          position:relative;
          overflow:hidden;
        ">
          <!-- Top accent line -->
          <div style="
            position:absolute; top:0; left:1rem; right:1rem; height:1.5px;
            background: {kpi.accent};
            opacity:0.5;
            border-radius:0 0 2px 2px;
          "></div>

          <p style="
            font-family:'Syne',sans-serif;
            font-size:0.6rem;
            font-weight:700;
            color:#3D5070;
            letter-spacing:0.14em;
            text-transform:uppercase;
            margin-bottom:0.625rem;
          ">{kpi.label}</p>

          <p style="
            font-family:'JetBrains Mono',monospace;
            font-size:{typeof kpi.value === 'number' && kpi.value > 999 ? '1.5rem' : '1.875rem'};
            font-weight:600;
            color:{kpi.accent};
            line-height:1;
            letter-spacing:-0.03em;
          ">{kpi.value}</p>

          {#if kpi.sub}
            <p style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#6B84A8; margin-top:0.4rem;">
              {kpi.sub}
            </p>
          {/if}
        </div>
      {/each}
    </div>

    <!-- ── Charts row ───────────────────────────────────────────── -->
    <div style="display:grid; grid-template-columns:1fr 360px; gap:0.75rem; margin-bottom:1rem;">

      <!-- Budget chart -->
      <div class="card" style="padding:1.25rem 1.5rem; animation: fadeUp 0.4s ease-out 0.25s forwards; opacity:0;">
        <div style="display:flex; align-items:center; justify-content:space-between; margin-bottom:1rem;">
          <p class="section-label">Budget by Program</p>
          <div style="display:flex; gap:1rem; font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#3D5070;">
            <span style="display:flex;align-items:center;gap:4px;"><span style="width:8px;height:8px;border-radius:2px;background:#00CFFF33;border:1px solid #00CFFF55;display:inline-block;"></span>Planned</span>
            <span style="display:flex;align-items:center;gap:4px;"><span style="width:8px;height:8px;border-radius:2px;background:#00CFFF88;display:inline-block;"></span>Actual</span>
            <span style="display:flex;align-items:center;gap:4px;"><span style="width:8px;height:2px;background:#FFAC2F;border-radius:1px;display:inline-block;"></span>Forecast</span>
          </div>
        </div>
        <BudgetChart data={budgetChartData} height="260px" />
      </div>

      <!-- Health heatmap -->
      <div class="card" style="padding:1.25rem 1.5rem; animation: fadeUp 0.4s ease-out 0.32s forwards; opacity:0;">
        <p class="section-label" style="margin-bottom:1rem;">Health Heatmap</p>
        <HealthHeatmap {programs} height="260px" />
      </div>
    </div>

    <!-- ── Budget utilization by program ──────────────────────── -->
    <div class="card" style="margin-bottom:1rem; animation: fadeUp 0.4s ease-out 0.38s forwards; opacity:0;">
      <div style="padding:1rem 1.5rem; border-bottom:1px solid #19253D; display:flex; align-items:center; gap:0.75rem;">
        <p class="section-label">Program Utilization</p>
      </div>
      <div style="padding:1rem 1.5rem; display:flex; flex-direction:column; gap:0.875rem;">
        {#each programs as pg}
          {@const pct = pg.budget_total > 0 ? (pg.budget_spent / pg.budget_total) * 100 : 0}
          <div>
            <div style="display:flex; justify-content:space-between; align-items:baseline; margin-bottom:0.375rem;">
              <span style="font-size:0.8125rem; color:#D8E4F0; font-weight:600;">{pg.name}</span>
              <div style="display:flex; align-items:baseline; gap:0.75rem;">
                <span style="font-family:'JetBrains Mono',monospace; font-size:0.7rem; color:#6B84A8;">{fmt(pg.budget_spent)} / {fmt(pg.budget_total)}</span>
                <span style="font-family:'JetBrains Mono',monospace; font-size:0.75rem; font-weight:600;
                  color:{pct > 90 ? '#FF3A5C' : pct > 75 ? '#FFAC2F' : '#00E5A0'};">
                  {pct.toFixed(0)}%
                </span>
              </div>
            </div>
            <div style="height:4px; border-radius:2px; background:#0E1525; overflow:hidden; position:relative;">
              <div style="
                height:100%;
                width:{Math.min(pct,100)}%;
                border-radius:2px;
                background: {pct > 90 ? 'linear-gradient(90deg,#C00020,#FF3A5C)' : pct > 75 ? 'linear-gradient(90deg,#E08800,#FFAC2F)' : 'linear-gradient(90deg,#00A070,#00E5A0)'};
                box-shadow: 0 0 6px {pct > 90 ? 'rgba(255,58,92,0.5)' : pct > 75 ? 'rgba(255,172,47,0.4)' : 'rgba(0,229,160,0.4)'};
                transition: width 0.6s ease;
              "></div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- ── Project table ────────────────────────────────────────── -->
    <div class="card" style="overflow:hidden; animation: fadeUp 0.4s ease-out 0.44s forwards; opacity:0;">

      <!-- Table toolbar -->
      <div style="
        padding:0.875rem 1.25rem;
        border-bottom:1px solid #19253D;
        display:flex; align-items:center; gap:0.625rem; flex-wrap:wrap;
      ">
        <p class="section-label">Projects</p>
        <span style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#3D5070;">
          {filteredProjects.length}/{allProjects.length}
        </span>

        <div style="margin-left:auto; display:flex; align-items:center; gap:0.5rem; flex-wrap:wrap;">
          <!-- Search -->
          <div style="position:relative;">
            <svg viewBox="0 0 16 16" fill="none" stroke="#3D5070" stroke-width="1.5"
              style="position:absolute; left:0.5rem; top:50%; transform:translateY(-50%); width:12px; height:12px; pointer-events:none;">
              <circle cx="6.5" cy="6.5" r="4.5"/><path d="M10.5 10.5L14 14"/>
            </svg>
            <input
              type="search"
              placeholder="Search…"
              class="input"
              style="padding-left:1.75rem; width:180px;"
              bind:value={searchTerm}
            />
          </div>

          <select class="input" bind:value={filterStatus}>
            <option value="">All Statuses</option>
            <option value="planning">Planning</option>
            <option value="active">Active</option>
            <option value="on_hold">On Hold</option>
            <option value="completed">Completed</option>
            <option value="cancelled">Cancelled</option>
          </select>

          <select class="input" bind:value={filterRAG}>
            <option value="">All Health</option>
            <option value="green">On Track</option>
            <option value="amber">At Risk</option>
            <option value="red">Off Track</option>
          </select>
        </div>
      </div>

      <!-- Table -->
      <div style="overflow-x:auto;">
        <table style="width:100%; border-collapse:collapse;">
          <thead>
            <tr style="border-bottom:1px solid #19253D;">
              <th class="table-header">Project</th>
              <th class="table-header">Status</th>
              <th class="table-header">Health</th>
              <th class="table-header" style="min-width:160px;">Budget</th>
              <th class="table-header">Schedule Var.</th>
              <th class="table-header">Phase</th>
              <th class="table-header">Pri</th>
            </tr>
          </thead>
          <tbody>
            {#each filteredProjects as project (project.id)}
              {@const sc = statusColor(project.status)}
              {@const rc = ragColor(project.health?.overall_rag)}
              {@const bpct = project.budget_planned > 0 ? (project.budget_actual / project.budget_planned) * 100 : 0}
              <tr
                class="table-row-hover"
                style="border-bottom:1px solid #0E1525;"
                on:click={() => goto(`/projects/${project.id}`)}
              >
                <!-- Name -->
                <td class="table-cell" style="font-weight:600; color:#D8E4F0; max-width:260px;">
                  <div style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" title={project.name}>
                    {project.name}
                  </div>
                </td>

                <!-- Status -->
                <td class="table-cell">
                  <span style="
                    display:inline-flex; align-items:center;
                    padding:0.2rem 0.6rem;
                    border-radius:4px;
                    font-size:0.6875rem;
                    font-weight:700;
                    background:{sc.bg};
                    color:{sc.color};
                    letter-spacing:0.04em;
                  ">{statusLabel(project.status)}</span>
                </td>

                <!-- Health -->
                <td class="table-cell">
                  {#if project.health}
                    <div style="display:flex; align-items:center; gap:0.5rem;">
                      <span style="
                        width:8px; height:8px; border-radius:50%;
                        background:{rc};
                        box-shadow: 0 0 6px {rc};
                        display:inline-block;
                        flex-shrink:0;
                      "></span>
                      <span style="font-size:0.75rem; font-weight:600; color:{rc};">
                        {project.health.overall_rag === 'green' ? 'On Track' : project.health.overall_rag === 'amber' ? 'At Risk' : 'Off Track'}
                      </span>
                    </div>
                  {:else}
                    <span style="color:#3D5070; font-size:0.75rem;">—</span>
                  {/if}
                </td>

                <!-- Budget -->
                <td class="table-cell">
                  <div style="margin-bottom:4px;">
                    <div style="height:3px; border-radius:2px; background:#0E1525; overflow:hidden; width:140px;">
                      <div style="
                        height:100%;
                        width:{Math.min(bpct,100)}%;
                        background:{bpct > 95 ? '#FF3A5C' : bpct > 80 ? '#FFAC2F' : '#00CFFF'};
                        transition: width 0.4s ease;
                      "></div>
                    </div>
                  </div>
                  <span style="font-family:'JetBrains Mono',monospace; font-size:0.65rem; color:#6B84A8;">
                    {fmt(project.budget_actual)} / {fmt(project.budget_planned)}
                  </span>
                </td>

                <!-- Schedule variance -->
                <td class="table-cell">
                  <span style="
                    font-family:'JetBrains Mono',monospace;
                    font-size:0.75rem;
                    font-weight:600;
                    color:{project.schedule_variance > 5 ? '#FF3A5C' : project.schedule_variance > 0 ? '#FFAC2F' : '#00E5A0'};
                  ">
                    {project.schedule_variance > 0 ? '+' : ''}{project.schedule_variance.toFixed(0)}d
                  </span>
                </td>

                <!-- Phase -->
                <td class="table-cell">
                  <span style="font-size:0.75rem; color:#6B84A8; text-transform:capitalize;">
                    {project.phase}
                  </span>
                </td>

                <!-- Priority -->
                <td class="table-cell">
                  <span style="
                    font-family:'JetBrains Mono',monospace;
                    font-size:0.65rem;
                    color: {project.priority <= 1 ? '#FF3A5C' : project.priority <= 2 ? '#FFAC2F' : '#3D5070'};
                    background: {project.priority <= 1 ? 'rgba(255,58,92,0.1)' : project.priority <= 2 ? 'rgba(255,172,47,0.1)' : '#0E1525'};
                    padding:0.15rem 0.4rem;
                    border-radius:4px;
                    font-weight:600;
                  ">P{project.priority}</span>
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="7" style="padding:3rem; text-align:center; color:#3D5070; font-size:0.875rem;">
                  No projects match the current filters.
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

  {:else if loaded}
    <div style="display:flex;flex-direction:column;align-items:center;justify-content:center;height:320px;gap:0.75rem;">
      <svg viewBox="0 0 48 48" fill="none" style="width:40px;height:40px;opacity:0.3;">
        <path d="M24 4L4 26h16l-4 18L44 22H28L24 4z" stroke="#00CFFF" stroke-width="2" stroke-linejoin="round"/>
      </svg>
      <p style="color:#3D5070; font-size:0.875rem;">No portfolio data available.</p>
    </div>
  {/if}
</div>

<style>
  @keyframes spin {
    from { transform: rotate(0deg); }
    to   { transform: rotate(360deg); }
  }
  @keyframes fadeUp {
    from { opacity: 0; transform: translateY(10px); }
    to   { opacity: 1; transform: translateY(0); }
  }
</style>
