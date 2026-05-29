<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { getToken } from '$lib/api/client';
  import { connectRealtime, realtimeState } from '$lib/stores/realtime';

  const nav = [
    {
      href: '/',
      label: 'Portfolio',
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" class="w-4 h-4"><path d="M3 10.5L10 3l7 7.5V17a1 1 0 01-1 1H4a1 1 0 01-1-1v-6.5z"/><path d="M7 18v-6h6v6"/></svg>`,
    },
    {
      href: '/projects',
      label: 'Projects',
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" class="w-4 h-4"><rect x="2" y="4" width="16" height="3" rx="1"/><rect x="2" y="9" width="12" height="3" rx="1"/><rect x="2" y="14" width="9" height="3" rx="1"/></svg>`,
    },
    {
      href: '/admin',
      label: 'Admin',
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" class="w-4 h-4"><circle cx="10" cy="10" r="3"/><path d="M10 1v2M10 17v2M1 10h2M17 10h2M3.05 3.05l1.41 1.41M15.54 15.54l1.41 1.41M3.05 16.95l1.41-1.41M15.54 4.46l1.41-1.41"/></svg>`,
    },
  ];

  let sidebarOpen = true;
  let mounted = false;

  $: wsConnected = $realtimeState.connected;

  onMount(() => {
    mounted = true;
    const token = getToken();
    connectRealtime(token ? 'authenticated-user' : 'guest', ['global']);
  });
</script>

<div style="display:flex; height:100%; min-height:100vh; background:#f4f4f4;">

  <!-- ── Sidebar ─────────────────────────────────────────────── -->
  <aside style="
    position: relative;
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    overflow: hidden;
    transition: width 0.25s ease;
    background: #ffffff;
    border-right: 1px solid #dadada;
    width: {sidebarOpen ? '220px' : '56px'};
  ">
    <!-- Top accent -->
    <div style="position:absolute; top:0; left:0; right:0; height:3px; background:#005faa;"></div>

    <!-- Logo -->
    <div style="
      display:flex; align-items:center; gap:0.75rem;
      padding:1.25rem 1rem 1rem;
      border-bottom:1px solid #dadada;
      min-height:64px;
      margin-top:3px;
    ">
      <div style="
        width:30px; height:30px; border-radius:6px;
        background:#005faa;
        display:flex; align-items:center; justify-content:center;
        flex-shrink:0;
      ">
        <svg viewBox="0 0 16 20" fill="none" style="width:13px; height:13px;">
          <path d="M9 1L1 11h6l-1 8L15 9H9L9 1z" fill="#ffffff" stroke="#ffffff" stroke-width="0.5" stroke-linejoin="round"/>
        </svg>
      </div>
      {#if sidebarOpen}
        <div style="min-width:0;">
          <p style="font-family:'Inter',sans-serif; font-weight:900; font-size:1rem; color:#1a1a1a; letter-spacing:-0.02em; line-height:1;">
            VoltPM
          </p>
          <p style="font-family:'Inter',monospace; font-size:0.6rem; font-weight:300; color:#999999; margin-top:2px;">
            v0.1.0
          </p>
        </div>
      {/if}
    </div>

    <!-- Nav -->
    <nav style="flex:1; padding:0.5rem; overflow-y:auto; display:flex; flex-direction:column; gap:2px;">
      {#each nav as item}
        {@const active = $page.url.pathname === item.href
          || ($page.url.pathname.startsWith(item.href) && item.href !== '/')}
        <a
          href={item.href}
          style="
            display:flex; align-items:center; gap:0.625rem;
            padding:0.6rem 0.75rem;
            border-radius:6px;
            text-decoration:none;
            font-family:'Inter',sans-serif;
            font-size:0.8125rem;
            font-weight:{active ? '700' : '500'};
            color:{active ? '#005faa' : '#555555'};
            background:{active ? 'rgba(0,95,170,0.08)' : 'transparent'};
            transition:background 0.15s, color 0.15s;
            position:relative;
          "
        >
          {#if active}
            <div style="
              position:absolute; left:0; top:20%; bottom:20%;
              width:3px; border-radius:0 3px 3px 0;
              background:#005faa;
            "></div>
          {/if}
          <span style="flex-shrink:0; color:{active ? '#005faa' : '#999999'};">
            {@html item.icon}
          </span>
          {#if sidebarOpen}
            <span style="white-space:nowrap;">{item.label}</span>
          {/if}
        </a>
      {/each}
    </nav>

    <!-- Footer -->
    <div style="border-top:1px solid #dadada; padding:0.75rem;">
      {#if sidebarOpen}
        <div style="display:flex; align-items:center; justify-content:space-between; margin-bottom:0.5rem;">
          <div style="display:flex; align-items:center; gap:0.4rem;">
            <span style="
              width:6px; height:6px; border-radius:50%;
              background:{wsConnected ? '#16a34a' : '#dc2626'};
              display:inline-block;
            "></span>
            <span style="font-size:0.6875rem; font-weight:500; color:#999999;">
              {wsConnected ? 'Live' : 'Offline'}
            </span>
          </div>
          <span style="font-size:0.6rem; font-weight:300; color:#999999;">
            {new Date().toLocaleDateString('en-CA')}
          </span>
        </div>
      {:else}
        <div style="display:flex; justify-content:center; margin-bottom:0.5rem;">
          <span style="
            width:6px; height:6px; border-radius:50%;
            background:{wsConnected ? '#16a34a' : '#dc2626'};
            display:inline-block;
          "></span>
        </div>
      {/if}
      <button
        on:click={() => (sidebarOpen = !sidebarOpen)}
        style="
          width:100%; display:flex; align-items:center; gap:0.5rem;
          padding:0.375rem 0.5rem; border-radius:6px;
          color:#999999; background:transparent; border:none;
          font-family:'Inter',sans-serif; font-size:0.75rem; font-weight:500;
          cursor:pointer; transition:color 0.15s, background 0.15s;
        "
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5"
          style="width:14px; height:14px; flex-shrink:0; transform:rotate({sidebarOpen ? '0' : '180'}deg); transition:transform 0.25s ease;">
          <path d="M10 4L6 8l4 4"/>
        </svg>
        {#if sidebarOpen}<span>Collapse</span>{/if}
      </button>
    </div>
  </aside>

  <!-- ── Main ─────────────────────────────────────────────────── -->
  <div style="flex:1; display:flex; flex-direction:column; min-width:0; overflow:hidden;">

    <!-- Topbar -->
    <header style="
      background:#ffffff;
      border-bottom:1px solid #dadada;
      padding:0 1.5rem;
      height:56px;
      display:flex;
      align-items:center;
      justify-content:space-between;
      flex-shrink:0;
    ">
      <h1 style="font-family:'Inter',sans-serif; font-weight:700; font-size:0.9375rem; color:#1a1a1a;">
        Portfolio
      </h1>

      <div style="display:flex; align-items:center; gap:0.75rem;">
        <span style="font-size:0.75rem; font-weight:300; color:#999999;">
          NSP / Capital Portfolio
        </span>
        <div style="
          width:30px; height:30px; border-radius:50%;
          background:#005faa;
          display:flex; align-items:center; justify-content:center;
          font-family:'Inter',sans-serif; font-weight:700; font-size:0.75rem;
          color:#ffffff;
        ">A</div>
      </div>
    </header>

    <!-- Content -->
    <main style="flex:1; overflow-y:auto;">
      <slot />
    </main>
  </div>
</div>
