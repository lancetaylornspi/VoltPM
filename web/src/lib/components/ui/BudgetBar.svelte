<script lang="ts">
  export let planned: number = 0;
  export let actual: number  = 0;
  export let forecast: number = 0;

  function fmt(n: number) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000)     return `$${(n / 1_000).toFixed(0)}K`;
    return `$${n.toFixed(0)}`;
  }

  $: pctActual   = planned > 0 ? Math.min((actual / planned) * 100, 100) : 0;
  $: pctForecast = planned > 0 ? Math.min((forecast / planned) * 100, 100) : 0;
  $: overBudget  = actual > planned;
  $: barColor    = overBudget ? '#dc2626'
                 : actual / planned > 0.9 ? '#d97706'
                 : '#005faa';
</script>

<div>
  <div style="display:flex; justify-content:space-between; align-items:baseline; margin-bottom:5px;">
    <span style="font-family:'Inter',sans-serif; font-size:0.7rem; font-weight:300; color:#999999;">
      {fmt(actual)} / {fmt(planned)}
    </span>
    <span style="font-family:'Inter',sans-serif; font-size:0.75rem; font-weight:700; color:{barColor};">
      {pctActual.toFixed(0)}%
    </span>
  </div>

  <!-- Track -->
  <div style="position:relative; height:5px; border-radius:3px; background:#f4f4f4; border:1px solid #dadada; overflow:hidden;">
    <!-- Forecast ghost -->
    {#if forecast > 0 && pctForecast > pctActual}
      <div style="
        position:absolute; left:0; top:0; bottom:0;
        width:{pctForecast}%;
        background:rgba(217,119,6,0.2);
        border-radius:3px;
        transition: width 0.5s ease;
      "></div>
    {/if}
    <!-- Actual -->
    <div style="
      position:absolute; left:0; top:0; bottom:0;
      width:{pctActual}%;
      background:{barColor};
      border-radius:3px;
      transition: width 0.5s ease;
    "></div>
  </div>
</div>
