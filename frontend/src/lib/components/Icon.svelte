<script lang="ts">
  export type IconName =
    | 'mail'
    | 'calendar'
    | 'ai'
    | 'settings'
    | 'search'
    | 'filter'
    | 'refresh'
    | 'close'
    | 'chevron-left'
    | 'chevron-right'
    | 'chevron-down'
    | 'arrow-left'
    | 'paperclip'
    | 'star'
    | 'star-filled'
    | 'trash'
    | 'mail-open'
    | 'mail-unread'
    | 'sun'
    | 'moon'
    | 'logout'
    | 'send'
    | 'plus'
    | 'check'
    | 'clock'
    | 'map-pin'
    | 'user'
    | 'eye'
    | 'eye-off'
    | 'external'
    | 'download'
    | 'folder'
    | 'sparkles'
    | 'link';

  let {
    name,
    size = 18,
    stroke = 1.65,
    class: className = '',
  }: {
    name: IconName;
    size?: number;
    stroke?: number;
    class?: string;
  } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={stroke}
  stroke-linecap="round"
  stroke-linejoin="round"
  class={className}
  aria-hidden="true"
>
  {#if name === 'mail'}
    <rect x="3" y="5" width="18" height="14" rx="2.5" />
    <path d="M3.5 7.5 12 13l8.5-5.5" />
  {:else if name === 'calendar'}
    <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
    <path d="M8 3.2v3.3M16 3.2v3.3M3.5 9.8h17" />
    <path d="M8 14h2.5M13.5 14H16M8 17.2h4" />
  {:else if name === 'ai' || name === 'sparkles'}
    <path d="M12 3.2c.6 4.4 2.4 6.2 6.8 6.8-4.4.6-6.2 2.4-6.8 6.8-.6-4.4-2.4-6.2-6.8-6.8 4.4-.6 6.2-2.4 6.8-6.8Z" />
    <path d="M18.2 15.2c.3 1.7 1 2.4 2.7 2.7-1.7.3-2.4 1-2.7 2.7-.3-1.7-1-2.4-2.7-2.7 1.7-.3 2.4-1 2.7-2.7Z" />
  {:else if name === 'settings'}
    <circle cx="12" cy="12" r="3.1" />
    <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.08a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.08a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
  {:else if name === 'search'}
    <circle cx="10.8" cy="10.8" r="6.8" />
    <path d="m20 20-4.2-4.2" />
  {:else if name === 'filter'}
    <path d="M4 6h16M7 12h10M10 18h4" />
  {:else if name === 'refresh'}
    <path d="M20 11a8 8 0 0 0-14.3-4.8L4 8" />
    <path d="M4 4v4h4" />
    <path d="M4 13a8 8 0 0 0 14.3 4.8L20 16" />
    <path d="M20 20v-4h-4" />
  {:else if name === 'close'}
    <path d="M6 6l12 12M18 6 6 18" />
  {:else if name === 'chevron-left'}
    <path d="m14.5 6-6 6 6 6" />
  {:else if name === 'chevron-right'}
    <path d="m9.5 6 6 6-6 6" />
  {:else if name === 'chevron-down'}
    <path d="m6 9.5 6 6 6-6" />
  {:else if name === 'arrow-left'}
    <path d="M19 12H5M11 6l-6 6 6 6" />
  {:else if name === 'paperclip'}
    <path d="m20.4 11.4-8.3 8.3a5 5 0 0 1-7.1-7.1l8.5-8.5a3.3 3.3 0 0 1 4.7 4.7l-8.2 8.2a1.7 1.7 0 0 1-2.4-2.4l7.5-7.5" />
  {:else if name === 'star'}
    <path d="m12 3.5 2.6 5.3 5.9.8-4.3 4.1 1 5.8L12 16.7 6.8 19.5l1-5.8-4.3-4.1 5.9-.8L12 3.5Z" />
  {:else if name === 'star-filled'}
    <path fill="currentColor" d="m12 3.5 2.6 5.3 5.9.8-4.3 4.1 1 5.8L12 16.7 6.8 19.5l1-5.8-4.3-4.1 5.9-.8L12 3.5Z" />
  {:else if name === 'trash'}
    <path d="M4.5 7h15M9.5 7V4.8a1 1 0 0 1 1-1h3a1 1 0 0 1 1 1V7M7 7l.8 12.2a1.5 1.5 0 0 0 1.5 1.3h5.4a1.5 1.5 0 0 0 1.5-1.3L17 7" />
  {:else if name === 'mail-open'}
    <path d="M3.5 9.5 12 4l8.5 5.5v9a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2v-9Z" />
    <path d="m3.5 9.5 8.5 5.5 8.5-5.5" />
  {:else if name === 'mail-unread'}
    <rect x="3" y="5" width="18" height="14" rx="2.5" />
    <path d="M3.5 7.5 12 13l8.5-5.5" />
    <circle cx="19" cy="6" r="2.2" fill="currentColor" stroke="none" />
  {:else if name === 'sun'}
    <circle cx="12" cy="12" r="4" />
    <path d="M12 2.8v2.2M12 19v2.2M4.8 4.8l1.6 1.6M17.6 17.6l1.6 1.6M2.8 12H5M19 12h2.2M4.8 19.2l1.6-1.6M17.6 6.4l1.6-1.6" />
  {:else if name === 'moon'}
    <path d="M20.2 14.5A8.5 8.5 0 0 1 9.5 3.8a8.5 8.5 0 1 0 10.7 10.7Z" />
  {:else if name === 'logout'}
    <path d="M15 4.5h3.5a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H15" />
    <path d="M10 16.5 14.5 12 10 7.5M14.5 12H3.5" />
  {:else if name === 'send'}
    <path d="M21 3 10 14" />
    <path d="m21 3-6.8 18-3.8-7.4L3 9.8 21 3Z" />
  {:else if name === 'plus'}
    <path d="M12 5v14M5 12h14" />
  {:else if name === 'check'}
    <path d="m5 12.5 4.5 4.5L19 7.5" />
  {:else if name === 'clock'}
    <circle cx="12" cy="12" r="8.5" />
    <path d="M12 7.5V12l3 2" />
  {:else if name === 'map-pin'}
    <path d="M12 21s6.5-5.5 6.5-11a6.5 6.5 0 1 0-13 0c0 5.5 6.5 11 6.5 11Z" />
    <circle cx="12" cy="10" r="2.2" />
  {:else if name === 'user'}
    <circle cx="12" cy="8.2" r="3.6" />
    <path d="M5 19.5c1.5-3.3 4.2-4.8 7-4.8s5.5 1.5 7 4.8" />
  {:else if name === 'eye'}
    <path d="M2.5 12s3.5-6.5 9.5-6.5S21.5 12 21.5 12s-3.5 6.5-9.5 6.5S2.5 12 2.5 12Z" />
    <circle cx="12" cy="12" r="2.6" />
  {:else if name === 'eye-off'}
    <path d="M3 3l18 18" />
    <path d="M10.6 10.6a2.5 2.5 0 0 0 2.8 2.8" />
    <path d="M6.4 6.7C4 8.4 2.5 12 2.5 12s3.5 6.5 9.5 6.5c1.9 0 3.5-.5 4.9-1.3M9.7 5.7c.7-.1 1.5-.2 2.3-.2 6 0 9.5 6.5 9.5 6.5a15 15 0 0 1-2.3 3.1" />
  {:else if name === 'external'}
    <path d="M14.5 4.5h5v5M10 14l9.5-9.5M19.5 14v4a2 2 0 0 1-2 2h-11a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h4" />
  {:else if name === 'download'}
    <path d="M12 4v11.5M7.5 11.5 12 16l4.5-4.5M4.5 19.5h15" />
  {:else if name === 'folder'}
    <path d="M3.5 7a2 2 0 0 1 2-2h4l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2V7Z" />
  {:else if name === 'link'}
    <path d="M10 14a4.5 4.5 0 0 0 6.4 0l2.4-2.4a4.5 4.5 0 0 0-6.4-6.4L11 6.6" />
    <path d="M14 10a4.5 4.5 0 0 0-6.4 0L5.2 12.4a4.5 4.5 0 0 0 6.4 6.4L13 17.4" />
  {/if}
</svg>
