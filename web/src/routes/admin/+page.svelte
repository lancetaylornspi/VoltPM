<script lang="ts">
  const integrations = [
    { name: 'IBM Maximo', key: 'MAXIMO_BASE_URL', status: 'disabled', description: 'Work order status sync → project WPs', icon: '⚙' },
    { name: 'Oracle Fusion', key: 'ORACLE_FUSION_URL', status: 'disabled', description: 'GL budget actuals import', icon: '◈' },
    { name: 'PowerPlan', key: 'POWERPLAN_URL', status: 'disabled', description: 'Capital forecast data sync', icon: '◉' },
  ];

  const services = [
    { label: 'API Gateway',     value: 'http://gateway:8080',            status: 'ok' },
    { label: 'Projects Svc',    value: 'grpc://projects-svc:50051',      status: 'ok' },
    { label: 'Realtime Svc',    value: 'ws://realtime-svc:8081',         status: 'ok' },
    { label: 'Integration Svc', value: 'grpc://integration-svc:50053',   status: 'ok' },
  ];
</script>

<svelte:head><title>VoltPM — Admin</title></svelte:head>

<div style="padding: 1.5rem; max-width: 56rem; display: flex; flex-direction: column; gap: 1.5rem;">

  <!-- Header -->
  <div>
    <h2 style="font-family: 'Syne', sans-serif; font-size: 1.5rem; font-weight: 800; color: #D8E4F0; letter-spacing: -0.01em;">
      Administration
    </h2>
    <p style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; color: #3D5070; margin-top: 2px;">
      System configuration and integration status
    </p>
  </div>

  <!-- Service Health -->
  <div style="background: #0A0F1E; border: 1px solid #19253D; border-radius: 10px; overflow: hidden;">
    <div style="
      padding: 0.875rem 1.25rem;
      border-bottom: 1px solid #19253D;
      display: flex;
      align-items: center;
      gap: 0.5rem;
    ">
      <span style="width: 3px; height: 14px; background: #00CFFF; border-radius: 2px; box-shadow: 0 0 6px rgba(0,207,255,0.5); display: inline-block;"></span>
      <span style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; font-weight: 700; color: #D8E4F0; letter-spacing: 0.04em; text-transform: uppercase;">
        Service Registry
      </span>
    </div>
    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 1px; background: #19253D;">
      {#each services as svc}
        <div style="background: #0A0F1E; padding: 1rem 1.25rem;">
          <div style="display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.375rem;">
            <span style="
              width: 7px; height: 7px; border-radius: 50%;
              background: {svc.status === 'ok' ? '#00E5A0' : '#FF3A5C'};
              box-shadow: 0 0 6px {svc.status === 'ok' ? 'rgba(0,229,160,0.6)' : 'rgba(255,58,92,0.6)'};
              flex-shrink: 0;
            "></span>
            <span style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; font-weight: 700; color: #D8E4F0;">
              {svc.label}
            </span>
          </div>
          <p style="font-family: 'JetBrains Mono', monospace; font-size: 0.65rem; color: #3D5070; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
            {svc.value}
          </p>
          <p style="font-family: 'Syne', sans-serif; font-size: 0.65rem; font-weight: 600; color: {svc.status === 'ok' ? '#00E5A0' : '#FF3A5C'}; margin-top: 0.25rem; text-transform: uppercase; letter-spacing: 0.06em;">
            {svc.status === 'ok' ? 'Operational' : 'Offline'}
          </p>
        </div>
      {/each}
    </div>
  </div>

  <!-- External Integrations -->
  <div style="background: #0A0F1E; border: 1px solid #19253D; border-radius: 10px; overflow: hidden;">
    <div style="
      padding: 0.875rem 1.25rem;
      border-bottom: 1px solid #19253D;
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
    ">
      <div style="display: flex; align-items: center; gap: 0.5rem;">
        <span style="width: 3px; height: 14px; background: #FFAC2F; border-radius: 2px; box-shadow: 0 0 6px rgba(255,172,47,0.5); display: inline-block;"></span>
        <span style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; font-weight: 700; color: #D8E4F0; letter-spacing: 0.04em; text-transform: uppercase;">
          External Integrations
        </span>
      </div>
      <p style="font-family: 'Syne', sans-serif; font-size: 0.75rem; color: #3D5070;">
        Configure credentials in <code style="font-family: 'JetBrains Mono', monospace; color: #6B84A8; background: #090D1A; padding: 0 0.25rem; border-radius: 3px;">.env</code> to enable
      </p>
    </div>
    <div>
      {#each integrations as intg, i}
        <div style="
          padding: 1rem 1.25rem;
          display: flex;
          align-items: center;
          gap: 1rem;
          border-bottom: {i < integrations.length - 1 ? '1px solid #0E1525' : 'none'};
          transition: background 0.15s;
        ">
          <div style="
            width: 36px; height: 36px;
            border-radius: 8px;
            background: #090D1A;
            border: 1px solid #19253D;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 1rem;
            flex-shrink: 0;
            color: #3D5070;
          ">{intg.icon}</div>
          <div style="flex: 1; min-width: 0;">
            <p style="font-family: 'Syne', sans-serif; font-size: 0.875rem; font-weight: 700; color: #D8E4F0;">
              {intg.name}
            </p>
            <p style="font-family: 'Syne', sans-serif; font-size: 0.75rem; color: #6B84A8; margin-top: 2px;">
              {intg.description}
            </p>
            <p style="font-family: 'JetBrains Mono', monospace; font-size: 0.65rem; color: #3D5070; margin-top: 4px;">
              {intg.key}
            </p>
          </div>
          <span style="
            font-family: 'Syne', sans-serif;
            font-size: 0.7rem;
            font-weight: 700;
            letter-spacing: 0.05em;
            text-transform: uppercase;
            padding: 0.25rem 0.625rem;
            border-radius: 4px;
            flex-shrink: 0;
            {intg.status === 'active'
              ? 'background: rgba(0,229,160,0.1); color: #00E5A0; border: 1px solid rgba(0,229,160,0.3);'
              : 'background: rgba(61,80,112,0.15); color: #3D5070; border: 1px solid #19253D;'
            }
          ">
            {intg.status === 'active' ? '● Active' : '○ Not Configured'}
          </span>
        </div>
      {/each}
    </div>
  </div>

  <!-- Dev Token Section -->
  <div style="background: #0A0F1E; border: 1px solid #19253D; border-radius: 10px; overflow: hidden;">
    <div style="
      padding: 0.875rem 1.25rem;
      border-bottom: 1px solid #19253D;
      display: flex;
      align-items: center;
      gap: 0.5rem;
    ">
      <span style="width: 3px; height: 14px; background: #00E5A0; border-radius: 2px; box-shadow: 0 0 6px rgba(0,229,160,0.5); display: inline-block;"></span>
      <span style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; font-weight: 700; color: #D8E4F0; letter-spacing: 0.04em; text-transform: uppercase;">
        Development Auth
      </span>
    </div>
    <div style="padding: 1.25rem;">
      <p style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; color: #6B84A8; line-height: 1.6; margin-bottom: 1rem;">
        In development mode, POST to
        <code style="font-family: 'JetBrains Mono', monospace; font-size: 0.75rem; color: #00CFFF; background: rgba(0,207,255,0.08); padding: 0.1rem 0.4rem; border-radius: 4px; border: 1px solid rgba(0,207,255,0.15);">/auth/token</code>
        with any email/password to receive a JWT.
        Use
        <code style="font-family: 'JetBrains Mono', monospace; font-size: 0.75rem; color: #00CFFF; background: rgba(0,207,255,0.08); padding: 0.1rem 0.4rem; border-radius: 4px; border: 1px solid rgba(0,207,255,0.15);">admin@voltpm.local</code>
        for admin role.
      </p>
      <div style="
        background: #090D1A;
        border: 1px solid #19253D;
        border-radius: 8px;
        padding: 1rem 1.25rem;
        overflow-x: auto;
        position: relative;
      ">
        <div style="
          position: absolute;
          top: 0.625rem;
          right: 0.75rem;
          font-family: 'JetBrains Mono', monospace;
          font-size: 0.6rem;
          color: #3D5070;
          letter-spacing: 0.08em;
          text-transform: uppercase;
        ">bash</div>
        <pre style="font-family: 'JetBrains Mono', monospace; font-size: 0.75rem; color: #00E5A0; margin: 0; line-height: 1.6; white-space: pre;">curl -X POST http://localhost:8080/auth/token \
  -H 'Content-Type: application/json' \
  -d '{{"email":"admin@voltpm.local","password":"any"}}'</pre>
      </div>
    </div>
  </div>

  <!-- Danger Zone -->
  <div style="background: rgba(255,58,92,0.04); border: 1px solid rgba(255,58,92,0.2); border-radius: 10px; overflow: hidden;">
    <div style="
      padding: 0.875rem 1.25rem;
      border-bottom: 1px solid rgba(255,58,92,0.15);
      display: flex;
      align-items: center;
      gap: 0.5rem;
    ">
      <span style="width: 3px; height: 14px; background: #FF3A5C; border-radius: 2px; box-shadow: 0 0 6px rgba(255,58,92,0.5); display: inline-block;"></span>
      <span style="font-family: 'Syne', sans-serif; font-size: 0.8125rem; font-weight: 700; color: #FF3A5C; letter-spacing: 0.04em; text-transform: uppercase;">
        Danger Zone
      </span>
    </div>
    <div style="padding: 1.25rem; display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 1rem;">
      <div>
        <p style="font-family: 'Syne', sans-serif; font-size: 0.875rem; font-weight: 600; color: #D8E4F0;">
          Flush Redis Cache
        </p>
        <p style="font-family: 'Syne', sans-serif; font-size: 0.75rem; color: #6B84A8; margin-top: 2px;">
          Forces re-computation of all portfolio rollups and project health scores.
        </p>
      </div>
      <button style="
        font-family: 'Syne', sans-serif;
        font-size: 0.75rem;
        font-weight: 700;
        letter-spacing: 0.04em;
        text-transform: uppercase;
        background: rgba(255,58,92,0.1);
        border: 1px solid rgba(255,58,92,0.4);
        border-radius: 6px;
        padding: 0.5rem 1rem;
        color: #FF3A5C;
        cursor: pointer;
        transition: background 0.2s, box-shadow 0.2s;
        flex-shrink: 0;
      ">
        Flush Cache
      </button>
    </div>
  </div>

</div>
