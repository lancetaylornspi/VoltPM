<script lang="ts">
  export let status: string = 'planning';

  const cfg: Record<string, { label: string; color: string; bg: string }> = {
    planning:  { label: 'Planning',  color: '#555555', bg: '#f4f4f4' },
    active:    { label: 'Active',    color: '#005faa', bg: 'rgba(0,95,170,0.1)' },
    on_hold:   { label: 'On Hold',   color: '#b45309', bg: '#fffbeb' },
    completed: { label: 'Completed', color: '#15803d', bg: '#f0fdf4' },
    cancelled: { label: 'Cancelled', color: '#999999', bg: '#f4f4f4' },
  };

  $: c = cfg[status] ?? { label: status, color: '#555555', bg: '#f4f4f4' };
</script>

<span style="
  display: inline-flex;
  align-items: center;
  padding: 0.2rem 0.55rem;
  border-radius: 4px;
  font-family: 'Inter', sans-serif;
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: {c.color};
  background: {c.bg};
  border: 1px solid {c.bg === '#f4f4f4' ? '#dadada' : 'transparent'};
">
  {c.label}
</span>
