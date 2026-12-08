<script lang="ts">
  import { fade, scale } from 'svelte/transition';
  import { addDaysISO, app, toISODate } from '../stores.svelte';
  import type { Course } from '../types';
  import Icon from './Icon.svelte';

  let rootEl = $state<HTMLDivElement | null>(null);
  let paneWidth = $state(600);
  let userMode = $state<'auto' | 'week' | 'day'>('auto');
  let selectedDayISO = $state(toISODate(new Date()));
  let selectedCourse = $state<Course | null>(null);

  const todayISO = toISODate(new Date());

  const effectiveMode = $derived<'week' | 'day'>(
    userMode === 'auto' ? (paneWidth < 500 ? 'day' : 'week') : userMode
  );

  $effect(() => {
    if (!rootEl) return;
    const ro = new ResizeObserver((entries) => {
      for (const e of entries) {
        if (e.contentRect.width > 0) paneWidth = e.contentRect.width;
      }
    });
    ro.observe(rootEl);
    return () => ro.disconnect();
  });

  // Keep selectedDayISO within displayed week when navigating weeks
  $effect(() => {
    const start = app.scheduleWeekStart;
    const end = addDaysISO(start, 6);
    if (selectedDayISO < start || selectedDayISO > end) {
      selectedDayISO = todayISO >= start && todayISO <= end ? todayISO : start;
    }
  });

  const weekDays = $derived.by(() => {
    const hasSat = app.courses.some((c) => c.date === addDaysISO(app.scheduleWeekStart, 5));
    const count = hasSat ? 6 : 5;
    const labels = ['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam'];
    return Array.from({ length: count }, (_, i) => {
      const iso = addDaysISO(app.scheduleWeekStart, i);
      const dayNum = Number(iso.split('-')[2]);
      return {
        iso,
        short: labels[i],
        dayNum,
        isToday: iso === todayISO,
        courses: app.courses.filter((c) => c.date === iso),
      };
    });
  });

  const weekLabel = $derived.by(() => {
    const s = parseISO(app.scheduleWeekStart);
    const e = parseISO(addDaysISO(app.scheduleWeekStart, 4));
    const fmtDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'short' });
    if (s.getMonth() === e.getMonth()) {
      return `${s.getDate()} – ${fmtDay.format(e)} ${e.getFullYear()}`;
    }
    return `${fmtDay.format(s)} – ${fmtDay.format(e)}`;
  });

  const selectedDayCourses = $derived(app.courses.filter((c) => c.date === selectedDayISO));

  const START_HOUR = 8;
  const END_HOUR = 19;
  const HOUR_HEIGHT = 56;
  const HOURS = Array.from({ length: END_HOUR - START_HOUR + 1 }, (_, i) => START_HOUR + i);

  function parseISO(iso: string): Date {
    const [y, m, d] = iso.split('-').map(Number);
    return new Date(y, m - 1, d);
  }

  function timeToMinutes(hhmm: string): number {
    const [h, m] = (hhmm || '08:00').split(':').map(Number);
    return h * 60 + (m || 0);
  }

  function courseStyle(c: Course): string {
    const startMin = Math.max(START_HOUR * 60, timeToMinutes(c.hd));
    const endMin = Math.min((END_HOUR + 0.5) * 60, timeToMinutes(c.hf));
    const top = ((startMin - START_HOUR * 60) / 60) * HOUR_HEIGHT;
    const height = Math.max(28, ((endMin - startMin) / 60) * HOUR_HEIGHT - 4);
    const tone = (Math.abs(c.matiere_id || hashStr(c.cours)) % 5) + 1;
    return `top:${top}px;height:${height}px;--c-bg:var(--course-${tone}-bg);--c-border:var(--course-${tone}-border);`;
  }

  function toneStyle(c: Course): string {
    const tone = (Math.abs(c.matiere_id || hashStr(c.cours)) % 5) + 1;
    return `--c-bg:var(--course-${tone}-bg);--c-border:var(--course-${tone}-border);`;
  }

  function hashStr(s: string): number {
    let h = 0;
    for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) | 0;
    return h;
  }

  function cleanTitle(raw: string): string {
    return raw.replace(/\s*\([^)]*INFRES[^)]*\)\s*$/i, '').trim();
  }

  const nowIndicatorTop = $derived.by(() => {
    const now = new Date();
    const mins = now.getHours() * 60 + now.getMinutes();
    if (mins < START_HOUR * 60 || mins > END_HOUR * 60) return null;
    return ((mins - START_HOUR * 60) / 60) * HOUR_HEIGHT;
  });
</script>

<div class="sched-pane" bind:this={rootEl}>
  <div class="pane-head">
    <div class="head-left">
      <Icon name="calendar" size={16} />
      <span class="pane-title">{weekLabel}</span>
    </div>

    <div class="head-controls">
      <div class="nav-group">
        <button class="nav-btn" onclick={() => void app.shiftWeek(-1)} aria-label="Semaine précédente">
          <Icon name="chevron-left" size={15} />
        </button>
        <button class="today-btn" onclick={() => void app.goToToday()}>Aujourd'hui</button>
        <button class="nav-btn" onclick={() => void app.shiftWeek(1)} aria-label="Semaine suivante">
          <Icon name="chevron-right" size={15} />
        </button>
      </div>

      <div class="mode-switch" role="tablist" aria-label="Vue emploi du temps">
        <button
          class:active={effectiveMode === 'day'}
          onclick={() => (userMode = 'day')}
          role="tab"
          aria-selected={effectiveMode === 'day'}
        >
          Jour
        </button>
        <button
          class:active={effectiveMode === 'week'}
          onclick={() => (userMode = 'week')}
          role="tab"
          aria-selected={effectiveMode === 'week'}
        >
          Semaine
        </button>
      </div>

      <button
        class="refresh-btn"
        onclick={() => void app.loadSchedule(true)}
        disabled={app.scheduleLoading}
        title="Actualiser l'emploi du temps"
        aria-label="Actualiser"
      >
        <Icon name="refresh" size={15} class={app.scheduleLoading ? 'spin' : ''} />
      </button>
    </div>
  </div>

  {#if app.scheduleError}
    <div class="empty-box">
      <p>{app.scheduleError}</p>
      <button class="retry-btn" onclick={() => void app.loadSchedule(true)}>Réessayer</button>
    </div>
  {:else if effectiveMode === 'day'}
    <!-- Compact Day / Mobile Agenda View -->
    <div class="day-strip">
      {#each weekDays as d}
        <button
          class="day-pill"
          class:active={d.iso === selectedDayISO}
          class:today={d.isToday}
          onclick={() => (selectedDayISO = d.iso)}
        >
          <span class="dp-name">{d.short}</span>
          <span class="dp-num">{d.dayNum}</span>
          <span class="dp-dot" class:has={d.courses.length > 0}></span>
        </button>
      {/each}
    </div>

    <div class="day-list">
      {#if app.scheduleLoading && selectedDayCourses.length === 0}
        <div class="empty-box">
          <Icon name="refresh" size={18} class="spin" />
          <p>Chargement de la semaine…</p>
        </div>
      {:else if selectedDayCourses.length === 0}
        <div class="empty-box">
          <Icon name="calendar" size={26} />
          <p>Aucun cours prévu cette journée.</p>
        </div>
      {:else}
        {#each selectedDayCourses as c (c.seance_id + '-' + c.hd)}
          <button
            class="agenda-card"
            style={toneStyle(c)}
            onclick={() => (selectedCourse = c)}
          >
            <div class="ag-time">
              <span class="ag-start">{c.hd}</span>
              <span class="ag-end">{c.hf}</span>
            </div>
            <div class="ag-body">
              <div class="ag-title">{cleanTitle(c.cours)}</div>
              <div class="ag-meta">
                {#if c.salle}
                  <span><Icon name="map-pin" size={12} /> {c.salle}</span>
                {/if}
                {#if c.prof}
                  <span><Icon name="user" size={12} /> {c.prof}</span>
                {/if}
              </div>
              {#if c.remarque}
                <div class="ag-remark">{c.remarque}</div>
              {/if}
            </div>
          </button>
        {/each}
      {/if}
    </div>
  {:else}
    <!-- Crisp Desktop Week Grid -->
    <div class="week-wrap">
      <div class="week-header" style="grid-template-columns: 48px repeat({weekDays.length}, 1fr);">
        <div></div>
        {#each weekDays as d}
          <button
            class="wh-day"
            class:today={d.isToday}
            onclick={() => {
              selectedDayISO = d.iso;
              userMode = 'day';
            }}
          >
            <span class="wh-name">{d.short}</span>
            <span class="wh-num">{d.dayNum}</span>
          </button>
        {/each}
      </div>

      <div class="week-scroll">
        <div
          class="week-grid"
          style="grid-template-columns: 48px repeat({weekDays.length}, 1fr); height: {HOURS.length * HOUR_HEIGHT}px;"
        >
          <!-- Hour labels -->
          <div class="hour-col">
            {#each HOURS as h, idx}
              <span class="hour-label" style="top: {idx * HOUR_HEIGHT}px;">
                {String(h).padStart(2, '0')}h
              </span>
            {/each}
          </div>

          <!-- Day columns -->
          {#each weekDays as d}
            <div class="day-col" class:today={d.isToday}>
              {#each HOURS as _, idx}
                <div class="hour-line" style="top: {idx * HOUR_HEIGHT}px;"></div>
              {/each}

              {#if d.isToday && nowIndicatorTop !== null}
                <div class="now-line" style="top: {nowIndicatorTop}px;" aria-hidden="true">
                  <span class="now-dot"></span>
                </div>
              {/if}

              {#each d.courses as c (c.seance_id + '-' + c.hd)}
                <button
                  class="course-block"
                  style={courseStyle(c)}
                  onclick={() => (selectedCourse = c)}
                >
                  <div class="cb-time">{c.hd} – {c.hf}</div>
                  <div class="cb-title">{cleanTitle(c.cours)}</div>
                  {#if c.salle}
                    <div class="cb-sub">{c.salle}</div>
                  {/if}
                  {#if c.prof}
                    <div class="cb-prof">{c.prof}</div>
                  {/if}
                </button>
              {/each}
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}

  {#if selectedCourse}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="course-backdrop" transition:fade={{ duration: 150 }} onclick={() => (selectedCourse = null)}>
      <div
        class="course-modal"
        transition:scale={{ start: 0.96, duration: 160 }}
        onclick={(e) => e.stopPropagation()}
      >
        <div class="cm-head">
          <span class="cm-date">
            {parseISO(selectedCourse.date).toLocaleDateString('fr-FR', {
              weekday: 'long',
              day: 'numeric',
              month: 'long',
            })}
          </span>
          <button class="cm-close" onclick={() => (selectedCourse = null)} aria-label="Fermer">
            <Icon name="close" size={16} />
          </button>
        </div>

        <h3>{selectedCourse.cours}</h3>

        <div class="cm-rows">
          <div class="cm-row">
            <Icon name="clock" size={15} />
            <span>{selectedCourse.hd} – {selectedCourse.hf}</span>
          </div>
          {#if selectedCourse.salle}
            <div class="cm-row">
              <Icon name="map-pin" size={15} />
              <span>{selectedCourse.salle}</span>
            </div>
          {/if}
          {#if selectedCourse.prof}
            <div class="cm-row">
              <Icon name="user" size={15} />
              <span>{selectedCourse.prof}</span>
            </div>
          {/if}
          {#if selectedCourse.promo}
            <div class="cm-row muted">
              <span>Promotion : {selectedCourse.promo}{selectedCourse.groupe && selectedCourse.groupe !== '-' ? ` · Groupe ${selectedCourse.groupe}` : ''}</span>
            </div>
          {/if}
          {#if selectedCourse.remarque}
            <div class="cm-remark">{selectedCourse.remarque}</div>
          {/if}
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .sched-pane {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }

  .pane-head {
    flex-shrink: 0;
    min-height: 50px;
    padding: 8px 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
    border-bottom: 1px solid var(--border-subtle);
  }

  .head-left {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-primary);
  }

  .pane-title {
    font-size: 14px;
    font-weight: 600;
    letter-spacing: -0.01em;
    white-space: nowrap;
  }

  .head-controls {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .nav-group {
    display: inline-flex;
    align-items: center;
    background: var(--bg-subtle);
    border-radius: 9px;
    padding: 2px;
  }

  .nav-btn {
    width: 26px;
    height: 26px;
    border-radius: 7px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-secondary);
  }

  .nav-btn:hover {
    background: var(--bg-elevated);
    color: var(--ink-primary);
  }

  .today-btn {
    padding: 0 8px;
    height: 26px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 500;
    color: var(--ink-primary);
  }

  .today-btn:hover {
    background: var(--bg-elevated);
  }

  .mode-switch {
    display: inline-flex;
    background: var(--bg-subtle);
    border-radius: 9px;
    padding: 2px;
  }

  .mode-switch button {
    height: 26px;
    padding: 0 9px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 500;
    color: var(--ink-muted);
    transition: background-color 140ms ease, color 140ms ease;
  }

  .mode-switch button.active {
    background: var(--bg-elevated);
    color: var(--ink-primary);
    font-weight: 600;
    box-shadow: 0 1px 2px rgba(26, 29, 70, 0.08);
  }

  .refresh-btn {
    width: 30px;
    height: 30px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-secondary);
  }

  .refresh-btn:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  /* Day view */
  .day-strip {
    flex-shrink: 0;
    display: flex;
    gap: 6px;
    padding: 10px 14px;
    border-bottom: 1px solid var(--border-subtle);
    overflow-x: auto;
  }

  .day-pill {
    flex: 1;
    min-width: 50px;
    padding: 8px 6px;
    border-radius: 12px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-subtle);
    color: var(--ink-secondary);
    transition: all 150ms ease;
  }

  .day-pill.today {
    border-color: var(--accent-rose);
  }

  .day-pill.active {
    background: var(--ink-primary);
    color: var(--ink-on-dark);
    border-color: var(--ink-primary);
  }

  :root[data-theme='dark'] .day-pill.active {
    background: var(--accent-rose);
    color: #1A1D46;
    border-color: var(--accent-rose);
  }

  .dp-name {
    font-size: 11px;
    font-weight: 500;
    opacity: 0.78;
  }

  .dp-num {
    font-size: 15px;
    font-weight: 650;
  }

  .dp-dot {
    width: 4px;
    height: 4px;
    border-radius: 999px;
    background: transparent;
  }

  .dp-dot.has {
    background: var(--accent-rose-strong);
  }

  .day-pill.active .dp-dot.has {
    background: currentColor;
  }

  .day-list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 14px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .agenda-card {
    width: 100%;
    text-align: left;
    display: flex;
    gap: 14px;
    padding: 14px 15px;
    border-radius: 13px;
    background: var(--c-bg);
    border: 1px solid var(--border-subtle);
    border-left: 3.5px solid var(--c-border);
    transition: transform 140ms ease, box-shadow 140ms ease;
  }

  .agenda-card:hover {
    transform: translateY(-1px);
    box-shadow: var(--shadow-pane);
  }

  .ag-time {
    display: flex;
    flex-direction: column;
    min-width: 48px;
    flex-shrink: 0;
  }

  .ag-start {
    font-size: 13.5px;
    font-weight: 700;
    color: var(--ink-primary);
  }

  .ag-end {
    font-size: 12px;
    color: var(--ink-muted);
  }

  .ag-body {
    flex: 1;
    min-width: 0;
  }

  .ag-title {
    font-size: 14px;
    font-weight: 600;
    color: var(--ink-primary);
    line-height: 1.35;
  }

  .ag-meta {
    margin-top: 6px;
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    font-size: 12px;
    color: var(--ink-secondary);
  }

  .ag-meta span {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .ag-remark {
    margin-top: 6px;
    font-size: 12px;
    color: var(--ink-muted);
    font-style: italic;
  }

  /* Week view */
  .week-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .week-header {
    flex-shrink: 0;
    display: grid;
    padding: 8px 10px 8px 6px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .wh-day {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 1px;
    padding: 5px 4px;
    border-radius: 10px;
    color: var(--ink-secondary);
    transition: background-color 140ms ease;
  }

  .wh-day:hover {
    background: var(--bg-hover);
  }

  .wh-name {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--ink-muted);
  }

  .wh-num {
    font-size: 14.5px;
    font-weight: 650;
    width: 28px;
    height: 28px;
    border-radius: 999px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .wh-day.today .wh-num {
    background: var(--ink-primary);
    color: var(--ink-on-dark);
  }

  :root[data-theme='dark'] .wh-day.today .wh-num {
    background: var(--accent-rose);
    color: #1A1D46;
  }

  .week-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 8px 10px 18px 6px;
  }

  .week-grid {
    display: grid;
    position: relative;
  }

  .hour-col {
    position: relative;
  }

  .hour-label {
    position: absolute;
    right: 8px;
    transform: translateY(-50%);
    font-size: 10.5px;
    font-weight: 500;
    color: var(--ink-muted);
    user-select: none;
  }

  .day-col {
    position: relative;
    border-left: 1px solid var(--border-subtle);
  }

  .day-col.today {
    background: var(--bg-accent-soft);
    background: linear-gradient(to bottom, var(--bg-accent-soft), transparent 85%);
  }

  .hour-line {
    position: absolute;
    left: 0;
    right: 0;
    height: 1px;
    background: var(--border-subtle);
    pointer-events: none;
  }

  .now-line {
    position: absolute;
    left: -1px;
    right: 0;
    height: 2px;
    background: var(--accent-rose-strong);
    z-index: 4;
    pointer-events: none;
  }

  .now-dot {
    position: absolute;
    left: -4px;
    top: -3px;
    width: 8px;
    height: 8px;
    border-radius: 999px;
    background: var(--accent-rose-strong);
  }

  .course-block {
    position: absolute;
    left: 4px;
    right: 4px;
    padding: 6px 8px;
    border-radius: 9px;
    background: var(--c-bg);
    border-left: 3px solid var(--c-border);
    text-align: left;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    gap: 2px;
    z-index: 2;
    transition: transform 130ms ease, filter 130ms ease;
  }

  .course-block:hover {
    transform: translateY(-1px);
    filter: brightness(0.98);
    z-index: 3;
  }

  .cb-time {
    font-size: 10.5px;
    font-weight: 600;
    color: var(--ink-secondary);
    line-height: 1.2;
  }

  .cb-title {
    font-size: 11.8px;
    font-weight: 650;
    color: var(--ink-primary);
    line-height: 1.25;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .cb-sub,
  .cb-prof {
    font-size: 10.5px;
    color: var(--ink-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .empty-box {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 10px;
    padding: 40px 20px;
    color: var(--ink-muted);
    text-align: center;
  }

  .empty-box p {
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

  /* Course details popover */
  .course-backdrop {
    position: absolute;
    inset: 0;
    background: rgba(14, 16, 39, 0.36);
    backdrop-filter: blur(3px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    z-index: 25;
  }

  .course-modal {
    width: 100%;
    max-width: 380px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-strong);
    border-radius: 16px;
    padding: 18px 20px 20px;
    box-shadow: var(--shadow-float);
  }

  .cm-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 6px;
  }

  .cm-date {
    font-size: 12px;
    font-weight: 600;
    text-transform: capitalize;
    color: var(--accent-indigo);
  }

  .cm-close {
    width: 28px;
    height: 28px;
    border-radius: 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--ink-muted);
  }

  .cm-close:hover {
    background: var(--bg-hover);
    color: var(--ink-primary);
  }

  .course-modal h3 {
    margin: 0 0 14px;
    font-family: var(--font-display);
    font-size: 18px;
    font-weight: 600;
    line-height: 1.3;
    color: var(--ink-primary);
  }

  .cm-rows {
    display: flex;
    flex-direction: column;
    gap: 9px;
  }

  .cm-row {
    display: flex;
    align-items: center;
    gap: 9px;
    font-size: 13.5px;
    color: var(--ink-secondary);
  }

  .cm-row.muted {
    font-size: 12px;
    color: var(--ink-muted);
    padding-top: 6px;
    border-top: 1px solid var(--border-subtle);
  }

  .cm-remark {
    margin-top: 4px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--bg-subtle);
    font-size: 12.5px;
    color: var(--ink-primary);
  }
</style>
