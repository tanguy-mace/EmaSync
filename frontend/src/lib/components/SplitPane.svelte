<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    left,
    right,
    minPaneWidth = 360,
  }: {
    left: Snippet;
    right: Snippet;
    minPaneWidth?: number;
  } = $props();

  let containerEl = $state<HTMLDivElement | null>(null);
  let containerWidth = $state(1200);
  let ratio = $state(0.5);
  let dragging = $state(false);
  let snapping = $state(false);

  const GUTTER = 12;

  const effectiveMin = $derived(Math.min(minPaneWidth, Math.floor((containerWidth - GUTTER) * 0.44)));
  const usableWidth = $derived(Math.max(200, containerWidth - GUTTER));
  const leftWidth = $derived(Math.round(usableWidth * ratio));
  const rightWidth = $derived(Math.max(0, usableWidth - leftWidth));

  const leftTruncated = $derived(leftWidth < effectiveMin - 2);
  const rightTruncated = $derived(rightWidth < effectiveMin - 2);

  $effect(() => {
    if (!containerEl) return;
    const ro = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const w = entry.contentRect.width;
        if (w > 0) {
          containerWidth = w;
          if (!dragging) {
            const minR = Math.min(minPaneWidth, Math.floor((w - GUTTER) * 0.44)) / Math.max(1, w - GUTTER);
            if (ratio < minR) ratio = minR;
            if (ratio > 1 - minR) ratio = 1 - minR;
          }
        }
      }
    });
    ro.observe(containerEl);
    return () => ro.disconnect();
  });

  function onPointerDown(e: PointerEvent) {
    if (!containerEl) return;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    dragging = true;
    snapping = false;
    updateFromClientX(e.clientX);
  }

  function onPointerMove(e: PointerEvent) {
    if (!dragging) return;
    updateFromClientX(e.clientX);
  }

  function updateFromClientX(clientX: number) {
    if (!containerEl) return;
    const rect = containerEl.getBoundingClientRect();
    const usable = Math.max(1, rect.width - GUTTER);
    // Allow dragging past minPaneWidth down to 80px so the pane visibly truncates
    // without ever squishing its inner content!
    const rawLeft = clientX - rect.left - GUTTER / 2;
    const softFloor = 72;
    const clamped = Math.max(softFloor, Math.min(usable - softFloor, rawLeft));
    ratio = clamped / usable;
  }

  function onPointerUp() {
    if (!dragging) return;
    dragging = false;
    const minRatio = effectiveMin / usableWidth;
    if (ratio < minRatio || ratio > 1 - minRatio) {
      snapping = true;
      ratio = Math.max(minRatio, Math.min(1 - minRatio, ratio));
      window.setTimeout(() => {
        snapping = false;
      }, 360);
    }
  }

  function resetCenter() {
    snapping = true;
    ratio = 0.5;
    window.setTimeout(() => {
      snapping = false;
    }, 360);
  }
</script>

<div
  class="split-root"
  class:dragging
  class:snapping
  bind:this={containerEl}
>
  <section
    class="pane"
    class:truncated={leftTruncated}
    style="width: {leftWidth}px;"
    aria-label="Boîte mail"
  >
    <div class="pane-inner" style="min-width: {effectiveMin}px;">
      {@render left()}
    </div>
    {#if leftTruncated}
      <div class="truncate-veil right-veil" aria-hidden="true"></div>
    {/if}
  </section>

  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <div
    class="gutter"
    role="separator"
    aria-orientation="vertical"
    aria-label="Redimensionner les panneaux"
    onpointerdown={onPointerDown}
    onpointermove={onPointerMove}
    onpointerup={onPointerUp}
    onpointercancel={onPointerUp}
    ondblclick={resetCenter}
  >
    <span class="grip" class:stressed={leftTruncated || rightTruncated}></span>
  </div>

  <section
    class="pane"
    class:truncated={rightTruncated}
    style="width: {rightWidth}px;"
    aria-label="Emploi du temps"
  >
    <div class="pane-inner" style="min-width: {effectiveMin}px;">
      {@render right()}
    </div>
    {#if rightTruncated}
      <div class="truncate-veil right-veil" aria-hidden="true"></div>
    {/if}
  </section>
</div>

<style>
  .split-root {
    flex: 1;
    min-height: 0;
    width: 100%;
    padding: 4px 12px 12px;
    display: flex;
    align-items: stretch;
    overflow: hidden;
  }

  .split-root.dragging {
    cursor: col-resize;
    user-select: none;
  }

  .pane {
    position: relative;
    height: 100%;
    flex-shrink: 0;
    overflow: hidden;
    background: var(--bg-pane);
    border: 1px solid var(--border-subtle);
    border-radius: var(--radius-pane);
    box-shadow: var(--shadow-pane);
  }

  .split-root.snapping .pane {
    transition: width 320ms cubic-bezier(0.22, 1.12, 0.36, 1);
  }

  .pane.truncated {
    border-color: var(--accent-rose);
  }

  .pane-inner {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .truncate-veil {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 34px;
    pointer-events: none;
    z-index: 5;
  }

  .right-veil {
    right: 0;
    background: linear-gradient(to right, transparent, var(--bg-pane) 92%);
  }

  .gutter {
    width: 12px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: col-resize;
    touch-action: none;
    position: relative;
  }

  .grip {
    width: 3px;
    height: 36px;
    border-radius: 999px;
    background: var(--border-strong);
    transition: height 160ms ease, background-color 160ms ease, width 160ms ease;
  }

  .gutter:hover .grip,
  .split-root.dragging .grip {
    height: 54px;
    width: 4px;
    background: var(--accent-indigo);
  }

  .grip.stressed {
    background: var(--accent-rose-strong) !important;
    height: 68px !important;
  }
</style>
