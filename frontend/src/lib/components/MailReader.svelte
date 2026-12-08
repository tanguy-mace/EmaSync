<script lang="ts">
  import { fly } from 'svelte/transition';
  import { api } from '../api';
  import { app } from '../stores.svelte';
  import Icon from './Icon.svelte';

  let showPlainText = $state(false);
  let deleting = $state(false);

  const detail = $derived(app.selectedMailDetail);

  function formatFullDate(iso: string): string {
    try {
      return new Intl.DateTimeFormat('fr-FR', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      }).format(new Date(iso));
    } catch {
      return iso;
    }
  }

  function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} o`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} Ko`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} Mo`;
  }

  async function handleDelete() {
    if (!detail || deleting) return;
    deleting = true;
    try {
      await app.deleteMail(detail.uid, detail.folder);
    } finally {
      deleting = false;
    }
  }
</script>

<div class="reader" in:fly={{ x: 18, duration: 200 }}>
  <div class="reader-bar">
    <button class="back-btn" onclick={() => app.closeMail()}>
      <Icon name="arrow-left" size={17} />
      <span>Retour</span>
    </button>

    {#if detail}
      <div class="actions">
        {#if detail.html_body && detail.text_body}
          <button
            class="pill-toggle"
            class:active={showPlainText}
            onclick={() => (showPlainText = !showPlainText)}
            title="Basculer texte brut / mise en page"
          >
            {showPlainText ? 'HTML' : 'Texte'}
          </button>
        {/if}

        <button
          class="act-btn"
          onclick={() => app.toggleRead(detail.uid, detail.folder, detail.read)}
          title={detail.read ? 'Marquer comme non lu' : 'Marquer comme lu'}
          aria-label={detail.read ? 'Marquer comme non lu' : 'Marquer comme lu'}
        >
          <Icon name={detail.read ? 'mail-unread' : 'mail-open'} size={17} />
        </button>

        <button
          class="act-btn"
          class:starred={detail.flagged}
          onclick={() => app.toggleFlag(detail.uid, detail.folder, detail.flagged)}
          title={detail.flagged ? 'Retirer le suivi' : 'Suivre ce mail'}
          aria-label="Basculer suivi"
        >
          <Icon name={detail.flagged ? 'star-filled' : 'star'} size={17} />
        </button>

        <button
          class="act-btn danger"
          onclick={handleDelete}
          disabled={deleting}
          title="Déplacer vers la corbeille"
          aria-label="Supprimer"
        >
          <Icon name="trash" size={17} />
        </button>
      </div>
    {/if}
  </div>

  <div class="reader-scroll">
    {#if app.mailDetailLoading}
      <div class="loading-box">
        <Icon name="refresh" size={18} class="spin" />
        <span>Chargement du message…</span>
      </div>
    {:else if detail}
      <article class="mail-article">
        <h2 class="subject">{detail.subject}</h2>

        <div class="meta-card">
          <div class="sender-row">
            <div class="sender-avatar">
              {(detail.from?.[0]?.name || detail.from?.[0]?.email || '?')[0].toUpperCase()}
            </div>
            <div class="sender-info">
              <div class="sender-name">
                {detail.from?.[0]?.name || detail.from?.[0]?.email || 'Expéditeur inconnu'}
              </div>
              {#if detail.from?.[0]?.email}
                <div class="sender-email">{detail.from[0].email}</div>
              {/if}
            </div>
            <time class="date">{formatFullDate(detail.date)}</time>
          </div>

          {#if detail.to?.length}
            <div class="recipients">
              <span>À :</span>
              {detail.to.map((a) => (a.name ? `${a.name} <${a.email}>` : a.email)).join(', ')}
            </div>
          {/if}
          {#if detail.cc?.length}
            <div class="recipients">
              <span>Cc :</span>
              {detail.cc.map((a) => (a.name ? `${a.name} <${a.email}>` : a.email)).join(', ')}
            </div>
          {/if}
        </div>

        {#if detail.attachments?.length}
          <div class="attachments">
            {#each detail.attachments as att}
              <a
                class="att-chip"
                href={api.attachmentUrl(detail.folder, detail.uid, att.index)}
                download={att.filename}
                target="_blank"
                rel="noopener noreferrer"
              >
                <Icon name="paperclip" size={14} />
                <span class="att-name">{att.filename}</span>
                <span class="att-size">{formatSize(att.size)}</span>
                <Icon name="download" size={13} />
              </a>
            {/each}
          </div>
        {/if}

        <div class="body-surface">
          {#if detail.html_body && !showPlainText}
            <div class="mail-html-body">{@html detail.html_body}</div>
          {:else}
            <pre class="mail-plain">{detail.text_body || '(Message vide)'}</pre>
          {/if}
        </div>
      </article>
    {/if}
  </div>
</div>

<style>
  .reader {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    background: var(--bg-pane);
  }

  .reader-bar {
    flex-shrink: 0;
    height: 52px;
    padding: 0 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-subtle);
  }

  .back-btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 7px 11px;
    border-radius: 9px;
    font-size: 13.5px;
    font-weight: 500;
    color: var(--ink-secondary);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .back-btn:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .actions {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .pill-toggle {
    padding: 4px 10px;
    border-radius: 999px;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--ink-secondary);
    background: var(--bg-subtle);
    margin-right: 4px;
  }

  .pill-toggle.active {
    background: var(--bg-active);
    color: var(--ink-primary);
  }

  .act-btn {
    width: 34px;
    height: 34px;
    border-radius: 9px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-secondary);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .act-btn:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .act-btn.starred {
    color: var(--accent-rose-strong);
  }

  .act-btn.danger:hover {
    color: #c05252;
    background: rgba(192, 82, 82, 0.10);
  }

  .reader-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 18px 20px 28px;
  }

  .loading-box {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    padding: 56px 0;
    color: var(--ink-muted);
  }

  .mail-article {
    max-width: 780px;
    margin: 0 auto;
  }

  .subject {
    margin: 0 0 16px;
    font-family: var(--font-display);
    font-size: 21px;
    font-weight: 600;
    line-height: 1.3;
    letter-spacing: -0.015em;
    color: var(--ink-primary);
  }

  .meta-card {
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    border-radius: 13px;
    padding: 13px 15px;
    margin-bottom: 14px;
  }

  .sender-row {
    display: flex;
    align-items: center;
    gap: 11px;
    flex-wrap: wrap;
  }

  .sender-avatar {
    width: 34px;
    height: 34px;
    border-radius: 9px;
    background: var(--bg-accent-soft);
    color: var(--ink-primary);
    font-weight: 600;
    font-size: 13.5px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .sender-info {
    flex: 1;
    min-width: 150px;
  }

  .sender-name {
    font-size: 13.5px;
    font-weight: 600;
    color: var(--ink-primary);
  }

  .sender-email {
    font-size: 12px;
    color: var(--ink-muted);
  }

  .date {
    font-size: 11.5px;
    color: var(--ink-muted);
    text-transform: capitalize;
  }

  .recipients {
    margin-top: 9px;
    padding-top: 9px;
    border-top: 1px solid var(--border-subtle);
    font-size: 12px;
    color: var(--ink-muted);
    word-break: break-word;
  }

  .recipients span {
    font-weight: 600;
    color: var(--ink-secondary);
    margin-right: 4px;
  }

  .attachments {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 14px;
  }

  .att-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 7px 11px;
    border-radius: 10px;
    background: var(--bg-subtle);
    border: 1px solid var(--border-subtle);
    color: var(--ink-primary);
    font-size: 12.5px;
    text-decoration: none;
    max-width: 100%;
    transition: border-color 140ms ease, background-color 140ms ease;
  }

  .att-chip:hover {
    border-color: var(--accent-indigo);
    background: var(--bg-elevated);
  }

  .att-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 210px;
    font-weight: 500;
  }

  .att-size {
    color: var(--ink-muted);
    font-size: 11px;
  }

  .body-surface {
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    border-radius: 14px;
    padding: 20px;
    overflow-x: auto;
  }

  .mail-plain {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-word;
    font-family: var(--font-sans);
    font-size: 13.8px;
    line-height: 1.65;
    color: var(--ink-primary);
  }
</style>
