<script lang="ts">
  export let rag: 'green' | 'amber' | 'red' | string = 'green';
  export let size: 'sm' | 'md' = 'sm';

  const cfg: Record<string, { label: string; color: string; bg: string; border: string; dot: string }> = {
    green: { label: 'On Track',  color: '#15803d', bg: '#f0fdf4', border: '#bbf7d0', dot: '#16a34a' },
    amber: { label: 'At Risk',   color: '#b45309', bg: '#fffbeb', border: '#fde68a', dot: '#d97706' },
    red:   { label: 'Off Track', color: '#b91c1c', bg: '#fef2f2', border: '#fecaca', dot: '#dc2626' },
  };

  $: c = cfg[rag] ?? cfg.green;
  $: dotSize = size === 'sm' ? '6px' : '8px';
  $: fontSize = size === 'sm' ? '0.6875rem' : '0.8125rem';
  $: pad = size === 'sm' ? '0.2rem 0.5rem' : '0.25rem 0.65rem';
</script>

<span style="
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: {pad};
  border-radius: 4px;
  font-family: 'Inter', sans-serif;
  font-size: {fontSize};
  font-weight: 600;
  color: {c.color};
  background: {c.bg};
  border: 1px solid {c.border};
">
  <span style="
    width: {dotSize};
    height: {dotSize};
    border-radius: 50%;
    background: {c.dot};
    display: inline-block;
    flex-shrink: 0;
  "></span>
  {c.label}
</span>
