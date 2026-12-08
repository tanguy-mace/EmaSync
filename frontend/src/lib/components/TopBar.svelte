<script lang="ts">
  import { app } from '../stores.svelte';
  import Icon from './Icon.svelte';

  const initials = $derived.by(() => {
    const acc = app.account;
    if (!acc) return 'EM';
    const f = acc.first_name?.trim()?.[0] || acc.local_part?.[0] || 'E';
    const l = acc.last_name?.trim()?.[0] || '';
    return (f + l).toUpperCase();
  });
</script>

<header class="topbar">
  <div class="left">
    <div class="avatar" aria-hidden="true">{initials}</div>
    <div class="identity">
      <span class="name">{app.account?.full_name || app.account?.local_part}</span>
      <span class="sub">{app.account?.email}</span>
    </div>
  </div>

  <div class="right">
    <button
      class="icon-btn"
      class:active={app.settingsOpen}
      onclick={() => (app.settingsOpen = !app.settingsOpen)}
      title="Paramètres"
      aria-label="Paramètres"
    >
      <Icon name="settings" size={18} />
    </button>
  </div>
</header>

<style>
  .topbar {
    flex-shrink: 0;
    height: calc(56px + var(--safe-top));
    padding: var(--safe-top) 14px 0 16px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    background: var(--bg-canvas);
    user-select: none;
    z-index: 30;
  }

  .left {
    display: flex;
    align-items: center;
    gap: 11px;
    min-width: 0;
  }

  .avatar {
    width: 34px;
    height: 34px;
    border-radius: 10px;
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    color: var(--ink-primary);
    font-size: 12.5px;
    font-weight: 600;
    letter-spacing: 0.02em;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .identity {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .name {
    font-size: 14px;
    font-weight: 600;
    color: var(--ink-primary);
    letter-spacing: -0.01em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    line-height: 1.25;
  }

  .sub {
    font-size: 11.5px;
    color: var(--ink-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    line-height: 1.2;
  }

  .right {
    display: flex;
    align-items: center;
    gap: 9px;
    flex-shrink: 0;
  }

  .icon-btn {
    width: 38px;
    height: 38px;
    border-radius: 11px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-secondary);
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    transition: background-color 160ms ease, color 160ms ease, border-color 160ms ease, transform 140ms ease;
  }

  .icon-btn:hover {
    background: var(--bg-elevated);
    color: var(--ink-primary);
    border-color: var(--border-strong);
  }

  .icon-btn.active {
    background: var(--bg-accent-soft);
    color: var(--ink-primary);
    border-color: var(--accent-rose);
  }

  @media (max-width: 520px) {
    .sub {
      display: none;
    }
  }
</style>
