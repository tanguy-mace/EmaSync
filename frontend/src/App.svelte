<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import { app } from './lib/stores.svelte';
  import LoginView from './lib/components/LoginView.svelte';
  import TopBar from './lib/components/TopBar.svelte';
  import SplitPane from './lib/components/SplitPane.svelte';
  import BottomNav from './lib/components/BottomNav.svelte';
  import MailPane from './lib/components/MailPane.svelte';
  import SchedulePane from './lib/components/SchedulePane.svelte';
  import SettingsModal from './lib/components/SettingsModal.svelte';

  let viewportWidth = $state(typeof window !== 'undefined' ? window.innerWidth : 1200);
  const isMobile = $derived(viewportWidth < 860);

  onMount(() => {
    void app.init();

    const onResize = () => {
      viewportWidth = window.innerWidth;
    };
    window.addEventListener('resize', onResize);

    // Native Android Back Button handler
    (window as unknown as Record<string, unknown>).__emasyncHandleBack = () => {
      if (app.settingsOpen) {
        app.settingsOpen = false;
        return true;
      }
      if (app.selectedMailUID !== null) {
        app.closeMail();
        return true;
      }
      return false;
    };

    return () => {
      window.removeEventListener('resize', onResize);
    };
  });
</script>

{#if app.booting}
  <div class="boot-screen">
    <div class="boot-mark">EmaSync</div>
  </div>
{:else if !app.authenticated}
  <LoginView />
{:else}
  <div class="shell" in:fade={{ duration: 180 }}>
    <TopBar />

    {#if isMobile}
      <main class="mobile-stage">
        {#if app.mobileTab === 'mail'}
          <div class="mobile-pane" in:fade={{ duration: 140 }}>
            <MailPane enableGlobalTypeToSearch={false} />
          </div>
        {:else}
          <div class="mobile-pane" in:fade={{ duration: 140 }}>
            <SchedulePane />
          </div>
        {/if}
      </main>
      <BottomNav />
    {:else}
      <SplitPane minPaneWidth={360}>
        {#snippet left()}
          <MailPane enableGlobalTypeToSearch={true} />
        {/snippet}
        {#snippet right()}
          <SchedulePane />
        {/snippet}
      </SplitPane>
    {/if}

    <SettingsModal />
  </div>
{/if}

<style>
  .boot-screen {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--bg-canvas);
  }

  .boot-mark {
    font-family: var(--font-display);
    font-size: 24px;
    font-weight: 600;
    color: var(--ink-primary);
    letter-spacing: -0.02em;
    animation: pulse-soft 1.4s ease-in-out infinite;
  }

  .shell {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: var(--bg-canvas);
  }

  .mobile-stage {
    flex: 1;
    min-height: 0;
    padding: 2px 8px 8px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .mobile-pane {
    flex: 1;
    min-height: 0;
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    border-radius: 16px;
    box-shadow: var(--shadow-pane);
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }
</style>
