<script lang="ts">
  import { fade, scale } from 'svelte/transition';
  import { app } from '../stores.svelte';
  import Icon from './Icon.svelte';
</script>

{#if app.settingsOpen}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-backdrop" transition:fade={{ duration: 150 }} onclick={() => (app.settingsOpen = false)}>
    <div
      class="modal"
      transition:scale={{ start: 0.96, duration: 170 }}
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      tabindex="-1"
      aria-modal="true"
      aria-label="Paramètres"
    >
      <div class="modal-head">
        <h2>Paramètres</h2>
        <button class="close-btn" onclick={() => (app.settingsOpen = false)} aria-label="Fermer">
          <Icon name="close" size={17} />
        </button>
      </div>

      <div class="modal-body">
        <section class="section">
          <h3>Apparence</h3>
          <div class="theme-row">
            <button
              class="theme-opt"
              class:active={app.theme === 'light'}
              onclick={() => app.theme !== 'light' && void app.toggleTheme()}
            >
              <Icon name="sun" size={16} />
              <span>Clair</span>
              <span class="swatch-row">
                <span style="background:#F4F0EB"></span>
                <span style="background:#D5B0B0"></span>
                <span style="background:#1A1D46"></span>
              </span>
            </button>
            <button
              class="theme-opt"
              class:active={app.theme === 'dark'}
              onclick={() => app.theme !== 'dark' && void app.toggleTheme()}
            >
              <Icon name="moon" size={16} />
              <span>Sombre</span>
              <span class="swatch-row">
                <span style="background:#0E1027"></span>
                <span style="background:#3B3B5E"></span>
                <span style="background:#D5B0B0"></span>
              </span>
            </button>
          </div>
        </section>

        <section class="section">
          <h3>Compte étudiant</h3>
          <div class="account-box">
            <div>
              <div class="acc-name">{app.account?.full_name}</div>
              <div class="acc-email">{app.account?.email}</div>
            </div>
            <button class="logout-btn" onclick={() => void app.logout()}>
              <Icon name="logout" size={15} />
              <span>Se déconnecter</span>
            </button>
          </div>
        </section>
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(14, 16, 39, 0.36);
    backdrop-filter: blur(3px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: calc(16px + var(--safe-top)) 16px calc(16px + var(--safe-bottom));
    z-index: 70;
  }

  .modal {
    width: 100%;
    max-width: 460px;
    max-height: 88vh;
    background: var(--bg-pane);
    border: 1px solid var(--border-strong);
    border-radius: 20px;
    box-shadow: var(--shadow-float);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .modal-head {
    flex-shrink: 0;
    padding: 16px 18px;
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .modal-head h2 {
    margin: 0;
    font-family: var(--font-display);
    font-size: 20px;
    font-weight: 600;
    color: var(--ink-primary);
  }

  .close-btn {
    width: 32px;
    height: 32px;
    border-radius: 9px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-muted);
  }

  .close-btn:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .modal-body {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 16px 18px 22px;
    display: flex;
    flex-direction: column;
    gap: 22px;
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  h3 {
    margin: 0;
    font-size: 12px;
    font-weight: 650;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--ink-muted);
  }

  .theme-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }

  .theme-opt {
    padding: 12px 13px;
    border-radius: 13px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    gap: 9px;
    font-size: 13.5px;
    font-weight: 550;
    color: var(--ink-secondary);
    transition: border-color 150ms ease, background-color 150ms ease;
  }

  .theme-opt.active {
    border-color: var(--accent-rose-strong);
    background: var(--bg-accent-soft);
    color: var(--ink-primary);
  }

  .swatch-row {
    margin-left: auto;
    display: inline-flex;
    gap: 3px;
  }

  .swatch-row span {
    width: 11px;
    height: 11px;
    border-radius: 999px;
    border: 1px solid rgba(128, 128, 128, 0.25);
  }

  .account-box {
    padding: 13px 14px;
    border-radius: 13px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .acc-name {
    font-size: 14px;
    font-weight: 600;
    color: var(--ink-primary);
  }

  .acc-email {
    font-size: 12px;
    color: var(--ink-muted);
  }

  .logout-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 8px 13px;
    border-radius: 10px;
    border: 1px solid rgba(186, 82, 82, 0.35);
    color: #b54545;
    font-size: 12.5px;
    font-weight: 600;
    transition: background-color 140ms ease;
  }

  :root[data-theme='dark'] .logout-btn {
    color: #f0a1a1;
  }

  .logout-btn:hover {
    background: rgba(186, 82, 82, 0.12);
  }
</style>
