<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import type { ECharts } from 'echarts';
  import type { Program } from '$api/client';

  export let programs: Program[] = [];
  export let height: string = '200px';

  let container: HTMLDivElement;
  let chart: ECharts | null = null;

  const ragValues: Record<string, number> = { green: 1, amber: 2, red: 3 };
  const ragColors = ['#dcfce7', '#16a34a', '#fef3c7', '#d97706', '#fee2e2', '#dc2626'];

  async function initChart() {
    const echarts = await import('echarts');
    if (!container) return;
    chart = echarts.init(container, null, { renderer: 'canvas', backgroundColor: 'transparent' });
    updateChart();
  }

  function updateChart() {
    if (!chart) return;

    const projects = programs.flatMap((pg) => pg.projects ?? []);
    if (projects.length === 0) return;

    // Aggregate worst RAG per program across all its projects
    const xLabels = programs.map((pg) => {
      const name = pg.name;
      return name.length > 12 ? name.slice(0, 10) + '…' : name;
    });
    const dims = ['Schedule', 'Budget', 'Scope'];

    const heatData: [number, number, number][] = [];
    programs.forEach((pg, xi) => {
      const projs = pg.projects ?? [];
      // Worst RAG per dimension
      const worst = { schedule: 1, budget: 1, scope: 1 };
      projs.forEach((pr) => {
        if (!pr.health) return;
        worst.schedule = Math.max(worst.schedule, ragValues[pr.health.schedule_rag] ?? 1);
        worst.budget   = Math.max(worst.budget,   ragValues[pr.health.budget_rag]   ?? 1);
        worst.scope    = Math.max(worst.scope,     ragValues[pr.health.scope_rag]    ?? 1);
      });
      heatData.push([xi, 0, worst.schedule]);
      heatData.push([xi, 1, worst.budget]);
      heatData.push([xi, 2, worst.scope]);
    });

    chart.setOption({
      backgroundColor: 'transparent',
      tooltip: {
        backgroundColor: '#0E1525',
        borderColor: '#19253D',
        textStyle: { color: '#D8E4F0', fontFamily: 'Syne, sans-serif', fontSize: 11 },
        formatter: (p: any) => {
          const labels = ['', 'On Track', 'At Risk', 'Off Track'];
          const colors = ['', '#00E5A0', '#FFAC2F', '#FF3A5C'];
          const v = p.data[2] as number;
          return `${dims[p.data[1]]}<br/><b style="color:${colors[v]}">${labels[v]}</b>`;
        }
      },
      grid: { left: 56, right: 8, top: 8, bottom: 40 },
      xAxis: {
        type: 'category',
        data: xLabels,
        axisLine: { lineStyle: { color: '#19253D' } },
        axisTick: { show: false },
        axisLabel: {
          fontSize: 9,
          color: '#3D5070',
          fontFamily: 'Syne, sans-serif',
          rotate: xLabels.length > 3 ? 28 : 0,
          interval: 0,
        }
      },
      yAxis: {
        type: 'category',
        data: dims,
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel: { fontSize: 10, color: '#6B84A8', fontFamily: 'Syne, sans-serif' }
      },
      visualMap: {
        show: false,
        min: 1, max: 3,
        inRange: { color: ['#00E5A0', '#FFAC2F', '#FF3A5C'] }
      },
      series: [{
        type: 'heatmap',
        data: heatData,
        label: { show: false },
        itemStyle: {
          borderRadius: 5,
          borderWidth: 2,
          borderColor: '#090D1A',
          shadowBlur: 6,
          shadowColor: 'rgba(0,0,0,0.4)',
        },
        emphasis: {
          itemStyle: { shadowBlur: 12 }
        }
      }]
    });
  }

  $: if (chart && programs) updateChart();

  onMount(initChart);
  onDestroy(() => chart?.dispose());
</script>

<div bind:this={container} style="height: {height}; width: 100%;"></div>
