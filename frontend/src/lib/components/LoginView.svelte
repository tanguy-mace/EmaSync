<script lang="ts">
  import { fade, fly } from 'svelte/transition';
  import { app } from '../stores.svelte';
  import Icon from './Icon.svelte';

  let localPart = $state('');
  let password = $state('');
  let showPassword = $state(false);
  let loading = $state(false);
  let error = $state('');

  function handleLocalInput(e: Event) {
    const val = (e.currentTarget as HTMLInputElement).value;
    if (val.includes('@')) {
      localPart = val.split('@')[0].trim();
    } else {
      localPart = val;
    }
  }

  async function submit(e: Event) {
    e.preventDefault();
    const cleaned = localPart.trim();
    if (!cleaned || !password) {
      error = 'Veuillez saisir votre identifiant et votre mot de passe.';
      return;
    }
    loading = true;
    error = '';
    try {
      await app.login(cleaned, password);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Échec de la connexion.';
    } finally {
      loading = false;
    }
  }
</script>

<div class="login-shell" in:fade={{ duration: 220 }}>
  <div class="top-theme">
    <button
      class="theme-btn"
      onclick={() => app.toggleTheme()}
      title={app.theme === 'dark' ? 'Passer en thème clair' : 'Passer en thème sombre'}
      aria-label="Changer le thème"
    >
      <Icon name={app.theme === 'dark' ? 'sun' : 'moon'} size={17} />
    </button>
  </div>

  <div class="login-card" in:fly={{ y: 14, duration: 280 }}>
    <div class="brand">
      <div class="crest" aria-hidden="true">
        <svg width="26" height="26" viewBox="0 0 28 28" fill="none">
          <rect x="2.5" y="4.5" width="14" height="19" rx="3.5" stroke="currentColor" stroke-width="1.8" />
          <path d="M5.5 9.5h8M5.5 13.5h6M5.5 17.5h8" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
          <circle cx="20.5" cy="18.5" r="5" fill="var(--accent-rose)" />
          <path d="M20.5 15.8v2.7l1.8 1.1" stroke="#1A1D46" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </div>
      <div>
        <h1>EmaSync</h1>
        <p>IMT Mines Alès — Mails &amp; Emploi du temps</p>
      </div>
    </div>

    <form class="form" onsubmit={submit}>
      <div class="field">
        <label for="login-id">Identifiant étudiant</label>
        <div class="email-group">
          <input
            id="login-id"
            type="text"
            autocomplete="username"
            autocapitalize="none"
            spellcheck="false"
            placeholder="prenom.nom"
            value={localPart}
            oninput={handleLocalInput}
            disabled={loading}
          />
          <span class="domain-suffix" aria-label="Domaine @etu.mines-ales.fr">@etu.mines-ales.fr</span>
        </div>
      </div>

      <div class="field">
        <label for="login-pass">Mot de passe</label>
        <div class="pass-group">
          <input
            id="login-pass"
            type={showPassword ? 'text' : 'password'}
            autocomplete="current-password"
            placeholder="••••••••••••"
            bind:value={password}
            disabled={loading}
          />
          <button
            type="button"
            class="eye-btn"
            onclick={() => (showPassword = !showPassword)}
            aria-label={showPassword ? 'Masquer le mot de passe' : 'Afficher le mot de passe'}
          >
            <Icon name={showPassword ? 'eye-off' : 'eye'} size={17} />
          </button>
        </div>
      </div>

      {#if error}
        <div class="error-box" in:fly={{ y: -4, duration: 160 }}>
          {error}
        </div>
      {/if}

      <button class="submit-btn" type="submit" disabled={loading}>
        {#if loading}
          <Icon name="refresh" size={16} class="spin" />
          <span>Connexion en cours…</span>
        {:else}
          <span>Se connecter</span>
          <Icon name="chevron-right" size={16} />
        {/if}
      </button>
    </form>

    <p class="footnote">
      Connexion directe au webmail et à l'emploi du temps Mines Alès. Vos identifiants restent chiffrés localement.
    </p>
  </div>
</div>

<style>
  .login-shell {
    position: relative;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: calc(20px + var(--safe-top)) 20px calc(20px + var(--safe-bottom));
    background:
      radial-gradient(600px circle at 18% 14%, var(--bg-accent-soft), transparent 60%),
      radial-gradient(520px circle at 84% 86%, var(--bg-indigo-soft), transparent 60%),
      var(--bg-canvas);
  }

  .top-theme {
    position: absolute;
    top: calc(16px + var(--safe-top));
    right: 18px;
  }

  .theme-btn {
    width: 38px;
    height: 38px;
    border-radius: 999px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    color: var(--ink-secondary);
    transition: background-color 150ms ease, transform 150ms ease;
  }

  .theme-btn:hover {
    background: var(--bg-elevated);
    transform: translateY(-1px);
  }

  .login-card {
    width: 100%;
    max-width: 430px;
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    border-radius: 22px;
    padding: 32px 28px 26px;
    box-shadow: var(--shadow-float);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 14px;
    margin-bottom: 28px;
  }

  .crest {
    width: 46px;
    height: 46px;
    border-radius: 13px;
    background: var(--bg-subtle);
    border: 1px solid var(--border-subtle);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-primary);
    flex-shrink: 0;
  }

  .brand h1 {
    margin: 0;
    font-family: var(--font-display);
    font-size: 24px;
    font-weight: 600;
    letter-spacing: -0.02em;
    color: var(--ink-primary);
    line-height: 1.15;
  }

  .brand p {
    margin: 2px 0 0;
    font-size: 12.5px;
    color: var(--ink-muted);
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .field label {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--ink-secondary);
  }

  .email-group {
    display: flex;
    align-items: stretch;
    gap: 8px;
  }

  .email-group input {
    flex: 1;
    min-width: 0;
    height: 44px;
    padding: 0 13px;
    border-radius: 11px;
    border: 1px solid var(--border-strong);
    background: var(--bg-elevated);
    font-size: 14px;
    color: var(--ink-primary);
    transition: border-color 150ms ease, box-shadow 150ms ease;
  }

  .email-group input:focus {
    outline: none;
    border-color: var(--accent-indigo);
    box-shadow: 0 0 0 3px var(--ring-focus);
  }

  .domain-suffix {
    display: inline-flex;
    align-items: center;
    padding: 0 12px;
    border-radius: 11px;
    background: var(--bg-subtle);
    border: 1px solid var(--border-subtle);
    font-size: 13px;
    font-weight: 500;
    color: var(--ink-secondary);
    white-space: nowrap;
    user-select: none;
  }

  .pass-group {
    position: relative;
    display: flex;
    align-items: center;
  }

  .pass-group input {
    width: 100%;
    height: 44px;
    padding: 0 42px 0 13px;
    border-radius: 11px;
    border: 1px solid var(--border-strong);
    background: var(--bg-elevated);
    font-size: 14px;
    color: var(--ink-primary);
    transition: border-color 150ms ease, box-shadow 150ms ease;
  }

  .pass-group input:focus {
    outline: none;
    border-color: var(--accent-indigo);
    box-shadow: 0 0 0 3px var(--ring-focus);
  }

  .eye-btn {
    position: absolute;
    right: 6px;
    width: 32px;
    height: 32px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-muted);
    transition: color 140ms ease, background-color 140ms ease;
  }

  .eye-btn:hover {
    color: var(--ink-primary);
    background: var(--bg-hover);
  }

  .error-box {
    padding: 10px 12px;
    border-radius: 10px;
    background: rgba(186, 82, 82, 0.12);
    border: 1px solid rgba(186, 82, 82, 0.28);
    color: #b54545;
    font-size: 13px;
  }

  :root[data-theme='dark'] .error-box {
    color: #f0a1a1;
  }

  .submit-btn {
    margin-top: 6px;
    height: 45px;
    border-radius: 12px;
    background: var(--ink-primary);
    color: var(--ink-on-dark);
    font-size: 14px;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    transition: transform 150ms ease, opacity 150ms ease, box-shadow 150ms ease;
  }

  .submit-btn:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 8px 20px -8px rgba(26, 29, 70, 0.45);
  }

  .submit-btn:active:not(:disabled) {
    transform: translateY(0);
  }

  .submit-btn:disabled {
    opacity: 0.65;
    cursor: default;
  }

  .footnote {
    margin: 20px 0 0;
    font-size: 11.5px;
    line-height: 1.5;
    color: var(--ink-muted);
    text-align: center;
  }

  @media (max-width: 440px) {
    .login-card {
      padding: 26px 20px 22px;
    }
    .domain-suffix {
      padding: 0 9px;
      font-size: 12px;
    }
  }
</style>
