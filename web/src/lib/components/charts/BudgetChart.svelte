<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import type { ECharts } from 'echarts';

  export let data: { name: string; planned: number; actual: number; forecast: number }[] = [];
  export let height: string = '280px';

  let container: HTMLDivElement;
  let chart: ECharts | null = null;

  function fmt(n: number) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  async function initChart() {
    const echarts = await import('echarts');
    if (!container) return;
    chart = echarts.init(container, null, { renderer: 'canvas', backgroundColor: 'transparent' });
    updateChart();
  }

  function updateChart() {
    if (!chart || data.length === 0) return;
    chart.setOption({
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow', shadowStyle: { color: 'rgba(0,95,170,0.04)' } },
        backgroundColor: '#ffffff',
        borderColor: '#dadada',
        borderWidth: 1,
        textStyle: { color: '#1a1a1a', fontFamily: 'Inter, sans-serif', fontSize: 12 },
        formatter: (params: any[]) => {
          const name = params[0].name;
          const lines = params.map((p: any) =>
            `<span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:${p.color};margin-right:5px;"></span>${p.seriesName}: <b>${fmt(p.value)}</b>`
          );
          return `<div style="font-weight:700;margin-bottom:6px;color:#1a1a1a;">${name}</div>${lines.join('<br/>')}`;
        }
      },
      legend: { show: false },
      grid: { left: 64, right: 12, top: 12, bottom: 24 },
      xAxis: {
        type: 'category',
        data: data.map((d) => d.name),
        axisLine: { lineStyle: { color: '#dadada' } },
        axisTick: { show: false },
        axisLabel: {
          fontSize: 10,
          color: '#999999',
          fontFamily: 'Inter, sans-serif',
          fontWeight: 500,
          overflow: 'truncate',
          width: 90,
          interval: 0,
        }
      },
      yAxis: {
        type: 'value',
        axisLabel: { formatter: fmt, fontSize: 10, color: '#999999', fontFamily: 'Inter, sans-serif', fontWeight: 300 },
        splitLine: { lineStyle: { color: '#f4f4f4', type: 'solid' } },
        axisLine: { show: false },
        axisTick: { show: false },
      },
      series: [
        {
          name: 'Planned',
          type: 'bar',
          barWidth: '28%',
          data: data.map((d) => d.planned),
          itemStyle: {
            color: 'rgba(0,95,170,0.15)',
            borderRadius: [3, 3, 0, 0],
            borderColor: 'rgba(0,95,170,0.4)',
            borderWidth: 1,
          },
        },
        {
          name: 'Actual',
          type: 'bar',
          barWidth: '28%',
          data: data.map((d) => d.actual),
          itemStyle: {
            color: '#005faa',
            borderRadius: [3, 3, 0, 0],
          },
        },
        {
          name: 'Forecast',
          type: 'line',
          data: data.map((d) => d.forecast),
          smooth: 0.4,
          symbol: 'circle',
          symbolSize: 5,
          lineStyle: { color: '#d97706', width: 1.5, type: 'dashed' },
          itemStyle: { color: '#d97706', borderWidth: 2, borderColor: '#ffffff' },
          areaStyle: {
            color: { type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [{ offset: 0, color: 'rgba(217,119,6,0.06)' }, { offset: 1, color: 'transparent' }] }
          }
        }
      ]
    });
  }

  $: if (chart && data) updateChart();

  onMount(initChart);
  onDestroy(() => chart?.dispose());
</script>

<div bind:this={container} style="height: {height}; width: 100%;"></div>
