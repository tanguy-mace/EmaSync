<script lang="ts">
  import { app } from '../stores.svelte';
  import Icon from './Icon.svelte';

  const unreadCount = $derived(app.messages.filter((m) => !m.read).length);
</script>

<nav class="bottom-nav" aria-label="Navigation principale">
  <button
    class="nav-item"
    class:active={app.mobileTab === 'mail'}
    onclick={() => (app.mobileTab = 'mail')}
    aria-current={app.mobileTab === 'mail' ? 'page' : undefined}
  >
    <span class="icon-wrap">
      <Icon name="mail" size={19} />
      {#if unreadCount > 0}
        <span class="badge">{unreadCount > 99 ? '99+' : unreadCount}</span>
      {/if}
    </span>
    <span class="label">Mails</span>
  </button>

  <button
    class="nav-item"
    class:active={app.mobileTab === 'schedule'}
    onclick={() => (app.mobileTab = 'schedule')}
    aria-current={app.mobileTab === 'schedule' ? 'page' : undefined}
  >
    <span class="icon-wrap">
      <Icon name="calendar" size={19} />
    </span>
    <span class="label">Emploi du temps</span>
  </button>
</nav>

<style>
  .bottom-nav {
    flex-shrink: 0;
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    padding: 8px 14px calc(10px + var(--safe-bottom));
    background: var(--bg-pane);
    border-top: 1px solid var(--border-subtle);
    user-select: none;
    z-index: 25;
  }

  .nav-item {
    height: 48px;
    border-radius: 13px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 9px;
    color: var(--ink-muted);
    font-size: 13.5px;
    font-weight: 500;
    transition: background-color 180ms ease, color 180ms ease, transform 120ms ease;
  }

  .nav-item:active {
    transform: scale(0.98);
  }

  .nav-item.active {
    background: var(--bg-active);
    color: var(--ink-primary);
    font-weight: 600;
  }

  .icon-wrap {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .badge {
    position: absolute;
    top: -6px;
    right: -10px;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    border-radius: 999px;
    background: var(--ink-primary);
    color: var(--ink-on-dark);
    font-size: 10px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  :root[data-theme='dark'] .badge {
    background: var(--accent-rose);
    color: #1A1D46;
  }
</style>
