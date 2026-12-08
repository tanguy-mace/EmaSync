<script lang="ts">
  import { fade, slide } from 'svelte/transition';
  import { app } from '../stores.svelte';
  import type { MailSummary } from '../types';
  import Icon from './Icon.svelte';
  import MailReader from './MailReader.svelte';

  let {
    enableGlobalTypeToSearch = true,
  }: {
    enableGlobalTypeToSearch?: boolean;
  } = $props();

  let searchInputEl = $state<HTMLInputElement | null>(null);
  let showFilters = $state(false);
  let folderMenuOpen = $state(false);

  const activeFolderLabel = $derived(
    app.folders.find((f) => f.name === app.activeFolder)?.label ||
      (app.activeFolder === 'INBOX' ? 'Boîte de réception' : app.activeFolder)
  );

  const activeFilterCount = $derived(
    (app.filters.unread ? 1 : 0) +
      (app.filters.flagged ? 1 : 0) +
      (app.filters.attachments ? 1 : 0) +
      (app.filters.days > 0 ? 1 : 0) +
      (app.filters.from.trim() ? 1 : 0)
  );

  // Global type-to-search when on the main desktop split page
  function handleGlobalKeydown(e: KeyboardEvent) {
    if (!enableGlobalTypeToSearch) return;
    if (!app.authenticated || app.settingsOpen) return;

    const target = e.target as HTMLElement | null;
    if (
      target &&
      (target.tagName === 'INPUT' ||
        target.tagName === 'TEXTAREA' ||
        target.tagName === 'SELECT' ||
        target.isContentEditable)
    ) {
      if (e.key === 'Escape' && target === searchInputEl) {
        app.resetFilters();
        searchInputEl?.blur();
      }
      return;
    }

    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === 'Escape' && app.selectedMailUID !== null) {
      app.closeMail();
      return;
    }
    if (e.key.length === 1 && !e.key.match(/^\s$/)) {
      if (app.selectedMailUID !== null) {
        app.closeMail();
      }
      e.preventDefault();
      app.serverSearchResults = null;
      app.filters.query += e.key;
      requestAnimationFrame(() => {
        searchInputEl?.focus();
        const len = app.filters.query.length;
        searchInputEl?.setSelectionRange(len, len);
      });
    }
  }

  function handleSearchInput(e: Event) {
    app.serverSearchResults = null;
    app.filters.query = (e.currentTarget as HTMLInputElement).value;
  }

  function handleSearchKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && app.hasActiveFilters) {
      void app.runServerSearch();
    } else if (e.key === 'Escape') {
      app.resetFilters();
      searchInputEl?.blur();
    }
  }

  function toggleDays(d: number) {
    app.serverSearchResults = null;
    app.filters.days = app.filters.days === d ? 0 : d;
  }

  function formatShortDate(iso: string): string {
    const dt = new Date(iso);
    const now = new Date();
    const sameDay =
      dt.getFullYear() === now.getFullYear() &&
      dt.getMonth() === now.getMonth() &&
      dt.getDate() === now.getDate();
    if (sameDay) {
      return dt.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });
    }
    const yesterday = new Date(now);
    yesterday.setDate(now.getDate() - 1);
    if (
      dt.getFullYear() === yesterday.getFullYear() &&
      dt.getMonth() === yesterday.getMonth() &&
      dt.getDate() === yesterday.getDate()
    ) {
      return 'Hier';
    }
    if (dt.getFullYear() === now.getFullYear()) {
      return dt.toLocaleDateString('fr-FR', { day: 'numeric', month: 'short' });
    }
    return dt.toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit', year: '2-digit' });
  }

  function senderDisplay(m: MailSummary): string {
    const a = m.from?.[0];
    if (!a) return 'Inconnu';
    return a.name || a.email;
  }
</script>

<svelte:window onkeydown={handleGlobalKeydown} />

{#if app.selectedMailUID !== null}
  <MailReader />
{:else}
  <div class="mail-pane">
    <div class="pane-head">
      <div class="folder-wrap">
        <button
          class="folder-trigger"
          onclick={() => (folderMenuOpen = !folderMenuOpen)}
          aria-expanded={folderMenuOpen}
        >
          <Icon name="mail" size={16} />
          <span class="pane-title">{activeFolderLabel}</span>
          <Icon name="chevron-down" size={14} />
        </button>

        {#if folderMenuOpen && app.folders.length > 0}
          <div class="folder-menu" transition:fade={{ duration: 120 }}>
            {#each app.folders as f}
              <button
                class="folder-opt"
                class:active={f.name === app.activeFolder}
                onclick={() => {
                  folderMenuOpen = false;
                  void app.selectFolder(f.name);
                }}
              >
                <span>{f.label}</span>
                {#if f.unread > 0}
                  <span class="f-unread">{f.unread}</span>
                {:else}
                  <span class="f-total">{f.total}</span>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <div class="head-right">
        {#if app.totalCount > 0}
          <span class="count-pill" title="Mails chargés en mémoire">
            {app.loadedCount} / {app.totalCount}
          </span>
        {/if}
        <button
          class="head-btn"
          onclick={() => void app.loadMessages(true)}
          disabled={app.mailLoading}
          title="Actualiser les mails"
          aria-label="Actualiser les mails"
        >
          <Icon name="refresh" size={15} class={app.mailLoading ? 'spin' : ''} />
        </button>
      </div>
    </div>

    <div class="search-section">
      <div class="search-bar">
        <Icon name="search" size={16} class="search-ico" />
        <input
          bind:this={searchInputEl}
          type="text"
          placeholder="Rechercher un mail… (tapez directement)"
          value={app.filters.query}
          oninput={handleSearchInput}
          onkeydown={handleSearchKeydown}
        />
        {#if app.hasActiveFilters}
          <button
            class="clear-btn"
            onclick={() => app.resetFilters()}
            title="Effacer les filtres"
            aria-label="Effacer la recherche"
          >
            <Icon name="close" size={14} />
          </button>
        {/if}
        <button
          class="filter-toggle"
          class:active={showFilters || activeFilterCount > 0}
          onclick={() => (showFilters = !showFilters)}
          title="Filtres de recherche"
          aria-label="Afficher les filtres"
        >
          <Icon name="filter" size={15} />
          {#if activeFilterCount > 0}
            <span class="filter-dot">{activeFilterCount}</span>
          {/if}
        </button>
      </div>

      {#if showFilters || activeFilterCount > 0}
        <div class="filter-strip" transition:slide={{ duration: 170 }}>
          <button
            class="chip"
            class:on={app.filters.unread}
            onclick={() => {
              app.serverSearchResults = null;
              app.filters.unread = !app.filters.unread;
            }}
          >
            Non lus
          </button>
          <button
            class="chip"
            class:on={app.filters.attachments}
            onclick={() => {
              app.serverSearchResults = null;
              app.filters.attachments = !app.filters.attachments;
            }}
          >
            <Icon name="paperclip" size={12} />
            Pièces jointes
          </button>
          <button
            class="chip"
            class:on={app.filters.flagged}
            onclick={() => {
              app.serverSearchResults = null;
              app.filters.flagged = !app.filters.flagged;
            }}
          >
            <Icon name="star" size={12} />
            Suivis
          </button>
          <button
            class="chip"
            class:on={app.filters.days === 7}
            onclick={() => toggleDays(7)}
          >
            7 jours
          </button>
          <button
            class="chip"
            class:on={app.filters.days === 30}
            onclick={() => toggleDays(30)}
          >
            30 jours
          </button>

          {#if showFilters}
            <div class="from-filter">
              <span>De :</span>
              <input
                type="text"
                placeholder="nom ou email"
                value={app.filters.from}
                oninput={(e) => {
                  app.serverSearchResults = null;
                  app.filters.from = (e.currentTarget as HTMLInputElement).value;
                }}
                onkeydown={handleSearchKeydown}
              />
            </div>
          {/if}

          {#if app.hasActiveFilters}
            <button
              class="server-search-btn"
              onclick={() => void app.runServerSearch()}
              disabled={app.searchingServer}
            >
              {#if app.searchingServer}
                <Icon name="refresh" size={12} class="spin" />
                Recherche serveur…
              {:else if app.serverSearchResults !== null}
                <Icon name="check" size={12} />
                Tout le serveur ({app.serverSearchResults.length})
              {:else}
                Étendre à tout le serveur
              {/if}
            </button>
          {/if}
        </div>
      {/if}
    </div>

    <div class="mail-list">
      {#if app.mailError}
        <div class="state-box error">
          <p>{app.mailError}</p>
          <button class="retry-btn" onclick={() => void app.loadMessages(true)}>Réessayer</button>
        </div>
      {:else if app.mailLoading && app.messages.length === 0}
        <div class="skeleton-list">
          {#each Array(8) as _, i}
            <div class="skeleton-row" style="animation-delay: {i * 45}ms">
              <div class="sk-top"><span class="sk-bar w40"></span><span class="sk-bar w15"></span></div>
              <div class="sk-bar w70"></div>
              <div class="sk-bar w90 muted"></div>
            </div>
          {/each}
        </div>
      {:else if app.displayedMessages.length === 0}
        <div class="state-box">
          <Icon name="mail" size={26} />
          <p>{app.hasActiveFilters ? 'Aucun mail ne correspond à vos filtres.' : 'Aucun message dans ce dossier.'}</p>
          {#if app.hasActiveFilters && app.serverSearchResults === null}
            <button class="retry-btn" onclick={() => void app.runServerSearch()}>
              Rechercher dans toute la boîte ({app.totalCount} mails)
            </button>
          {/if}
        </div>
      {:else}
        {#each app.displayedMessages as m (m.folder + ':' + m.uid)}
          <button
            type="button"
            class="mail-row"
            class:unread={!m.read}
            onclick={() => void app.openMail(m.uid, m.folder)}
          >
            <div class="row-top">
              <div class="sender-wrap">
                {#if !m.read}
                  <span class="unread-dot" aria-label="Non lu"></span>
                {/if}
                <span class="sender">{senderDisplay(m)}</span>
              </div>
              <div class="row-meta">
                {#if m.has_attachments}
                  <span class="meta-ico" title="Pièce jointe">
                    <Icon name="paperclip" size={13} />
                  </span>
                {/if}
                {#if m.flagged}
                  <span class="meta-ico star" title="Suivi">
                    <Icon name="star-filled" size={13} />
                  </span>
                {/if}
                <time class="row-date">{formatShortDate(m.date)}</time>
              </div>
            </div>
            <div class="row-subject">{m.subject}</div>
            {#if m.snippet}
              <div class="row-snippet">{m.snippet}</div>
            {/if}
          </button>
        {/each}

        {#if !app.hasActiveFilters && app.hasMore}
          <div class="load-more-wrap">
            <button
              class="load-more-btn"
              onclick={() => void app.loadMoreMessages(50)}
              disabled={app.mailLoadingMore}
            >
              {#if app.mailLoadingMore}
                <Icon name="refresh" size={14} class="spin" />
                <span>Chargement…</span>
              {:else}
                <Icon name="plus" size={14} />
                <span>Charger 50 mails supplémentaires ({app.loadedCount} / {app.totalCount})</span>
              {/if}
            </button>
          </div>
        {/if}
      {/if}
    </div>
  </div>
{/if}

<style>
  .mail-pane {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }

  .pane-head {
    flex-shrink: 0;
    height: 50px;
    padding: 0 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-subtle);
  }

  .folder-wrap {
    position: relative;
  }

  .folder-trigger {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    margin-left: -6px;
    border-radius: 9px;
    color: var(--ink-primary);
    transition: background-color 140ms ease;
  }

  .folder-trigger:hover {
    background: var(--bg-hover);
  }

  .pane-title {
    font-size: 14.5px;
    font-weight: 600;
    letter-spacing: -0.01em;
  }

  .folder-menu {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    min-width: 215px;
    padding: 6px;
    border-radius: 13px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-float);
    z-index: 20;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .folder-opt {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 10px;
    border-radius: 8px;
    font-size: 13px;
    color: var(--ink-secondary);
    text-align: left;
  }

  .folder-opt:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .folder-opt.active {
    background: var(--bg-active);
    color: var(--ink-primary);
    font-weight: 600;
  }

  .f-unread {
    padding: 1px 7px;
    border-radius: 999px;
    background: var(--ink-primary);
    color: var(--ink-on-dark);
    font-size: 11px;
    font-weight: 600;
  }

  .f-total {
    font-size: 11.5px;
    color: var(--ink-muted);
  }

  .head-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .count-pill {
    font-size: 11.5px;
    font-weight: 500;
    color: var(--ink-muted);
    background: var(--bg-subtle);
    padding: 3px 9px;
    border-radius: 999px;
  }

  .head-btn {
    width: 32px;
    height: 32px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-secondary);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .head-btn:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .search-section {
    flex-shrink: 0;
    padding: 10px 14px;
    border-bottom: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .search-bar {
    height: 38px;
    padding: 0 6px 0 11px;
    border-radius: 11px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    gap: 8px;
    transition: border-color 150ms ease, box-shadow 150ms ease;
  }

  .search-bar:focus-within {
    border-color: var(--accent-indigo);
    box-shadow: 0 0 0 3px var(--ring-focus);
  }

  .search-bar :global(.search-ico) {
    color: var(--ink-muted);
    flex-shrink: 0;
  }

  .search-bar input {
    flex: 1;
    min-width: 0;
    border: none;
    background: transparent;
    font-size: 13.5px;
    color: var(--ink-primary);
    outline: none;
  }

  .search-bar input::placeholder {
    color: var(--ink-muted);
  }

  .clear-btn,
  .filter-toggle {
    position: relative;
    height: 28px;
    min-width: 28px;
    padding: 0 6px;
    border-radius: 7px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    color: var(--ink-muted);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .clear-btn:hover,
  .filter-toggle:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .filter-toggle.active {
    background: var(--bg-active);
    color: var(--ink-primary);
  }

  .filter-dot {
    font-size: 10.5px;
    font-weight: 700;
  }

  .filter-strip {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 4px 10px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 500;
    color: var(--ink-secondary);
    background: var(--bg-subtle);
    border: 1px solid transparent;
    transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
  }

  .chip:hover {
    border-color: var(--border-strong);
  }

  .chip.on {
    background: var(--bg-active);
    border-color: var(--accent-rose);
    color: var(--ink-primary);
    font-weight: 600;
  }

  .from-filter {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 2px 10px;
    border-radius: 999px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    font-size: 12px;
    color: var(--ink-muted);
  }

  .from-filter input {
    border: none;
    background: transparent;
    outline: none;
    width: 105px;
    font-size: 12px;
    color: var(--ink-primary);
  }

  .server-search-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 4px 10px;
    border-radius: 999px;
    font-size: 11.5px;
    font-weight: 600;
    background: var(--ink-primary);
    color: var(--ink-on-dark);
  }

  :root[data-theme='dark'] .server-search-btn {
    background: var(--accent-rose);
    color: #1A1D46;
  }

  .mail-list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 6px 8px 16px;
  }

  .mail-row {
    display: block;
    width: 100%;
    text-align: left;
    padding: 11px 12px;
    border-radius: 12px;
    cursor: pointer;
    border: 1px solid transparent;
    transition: background-color 140ms ease, border-color 140ms ease;
  }

  .mail-row + .mail-row {
    margin-top: 2px;
  }

  .mail-row:hover {
    background: var(--bg-hover);
  }

  .mail-row.unread {
    background: var(--bg-elevated);
    border-color: var(--border-subtle);
  }

  .mail-row.unread:hover {
    border-color: var(--border-strong);
  }

  .row-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 2px;
  }

  .sender-wrap {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
  }

  .unread-dot {
    width: 7px;
    height: 7px;
    border-radius: 999px;
    background: var(--accent-rose-strong);
    flex-shrink: 0;
  }

  .sender {
    font-size: 13.5px;
    font-weight: 500;
    color: var(--ink-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .mail-row.unread .sender {
    font-weight: 650;
    color: var(--ink-primary);
  }

  .row-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }

  .meta-ico {
    display: inline-flex;
    color: var(--ink-muted);
  }

  .meta-ico.star {
    color: var(--accent-rose-strong);
  }

  .row-date {
    font-size: 11.5px;
    color: var(--ink-muted);
    white-space: nowrap;
  }

  .row-subject {
    font-size: 13.3px;
    color: var(--ink-primary);
    font-weight: 450;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .mail-row.unread .row-subject {
    font-weight: 600;
  }

  .row-snippet {
    margin-top: 2px;
    font-size: 12.2px;
    color: var(--ink-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .load-more-wrap {
    padding: 14px 8px 6px;
    display: flex;
    justify-content: center;
  }

  .load-more-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 9px 16px;
    border-radius: 10px;
    background: var(--bg-subtle);
    border: 1px solid var(--border-subtle);
    font-size: 12.5px;
    font-weight: 500;
    color: var(--ink-secondary);
    transition: background-color 140ms ease, border-color 140ms ease;
  }

  .load-more-btn:hover:not(:disabled) {
    background: var(--bg-elevated);
    border-color: var(--border-strong);
    color: var(--ink-primary);
  }

  .state-box {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 10px;
    padding: 56px 20px;
    text-align: center;
    color: var(--ink-muted);
  }

  .state-box p {
    margin: 0;
    font-size: 13.5px;
  }

  .retry-btn {
    padding: 8px 14px;
    border-radius: 9px;
    background: var(--bg-subtle);
    color: var(--ink-primary);
    font-size: 12.5px;
    font-weight: 500;
  }

  .skeleton-list {
    padding: 6px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .skeleton-row {
    padding: 12px;
    border-radius: 12px;
    background: var(--bg-elevated);
    opacity: 0.65;
    animation: pulse-soft 1.4s ease-in-out infinite;
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .sk-top {
    display: flex;
    justify-content: space-between;
  }

  .sk-bar {
    height: 10px;
    border-radius: 999px;
    background: var(--bg-subtle);
    display: block;
  }

  .sk-bar.w40 { width: 42%; }
  .sk-bar.w15 { width: 14%; }
  .sk-bar.w70 { width: 68%; }
  .sk-bar.w90 { width: 88%; opacity: 0.7; }
</style>
