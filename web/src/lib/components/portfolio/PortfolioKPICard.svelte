<script lang="ts">
  export let label: string;
  export let value: string | number;
  export let sub: string = '';
  export let trend: 'up' | 'down' | 'flat' = 'flat';
  export let trendPositive: boolean = true; // is "up" trend good?
  export let icon: string = '';
  export let highlight: 'none' | 'green' | 'amber' | 'red' = 'none';

  const highlightClasses: Record<string, string> = {
    none:  '',
    green: 'ring-1 ring-emerald-200 bg-emerald-50',
    amber: 'ring-1 ring-amber-200 bg-amber-50',
    red:   'ring-1 ring-red-200 bg-red-50'
  };

  $: trendIsGood = (trend === 'up' && trendPositive) || (trend === 'down' && !trendPositive);
  $: trendColor  = trend === 'flat' ? 'text-slate-400' : trendIsGood ? 'text-emerald-600' : 'text-red-600';
  $: trendArrow  = trend === 'up' ? '↑' : trend === 'down' ? '↓' : '→';
  $: hlClass     = highlightClasses[highlight] ?? '';
</script>

<div class="card p-5 {hlClass} transition-all duration-200 hover:shadow-md">
  <div class="flex items-start justify-between">
    <p class="text-sm font-medium text-slate-500">{label}</p>
    {#if icon}
      <span class="text-xl leading-none">{icon}</span>
    {/if}
  </div>
  <p class="mt-2 text-3xl font-bold text-slate-900 tabular-nums">{value}</p>
  {#if sub || trend !== 'flat'}
    <div class="mt-2 flex items-center gap-1.5">
      {#if trend !== 'flat'}
        <span class="text-sm font-semibold {trendColor}">{trendArrow}</span>
      {/if}
      {#if sub}
        <p class="text-xs text-slate-500">{sub}</p>
      {/if}
    </div>
  {/if}
</div>
