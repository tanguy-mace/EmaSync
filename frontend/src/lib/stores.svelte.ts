import { api, syncNativeTheme } from './api';
import type {
  Course,
  Folder,
  MailDetail,
  MailSummary,
  SchoolAccount,
  SearchFilters,
} from './types';

function createAppStore() {
  let booting = $state(true);
  let authenticated = $state(false);
  let account = $state<SchoolAccount | null>(null);
  let theme = $state<'light' | 'dark'>('light');

  // Navigation & overlays
  let mobileTab = $state<'mail' | 'schedule'>('mail');
  let settingsOpen = $state(false);

  // Mail state
  let folders = $state<Folder[]>([]);
  let activeFolder = $state('INBOX');
  let messages = $state<MailSummary[]>([]);
  let loadedCount = $state(0);
  let totalCount = $state(0);
  let hasMore = $state(false);
  let mailLoading = $state(false);
  let mailLoadingMore = $state(false);
  let mailError = $state('');

  // Search & filters
  let filters = $state<SearchFilters>({
    query: '',
    unread: false,
    flagged: false,
    attachments: false,
    days: 0,
    from: '',
  });
  let serverSearchResults = $state<MailSummary[] | null>(null);
  let searchingServer = $state(false);

  // Selected mail reader
  let selectedMailUID = $state<number | null>(null);
  let selectedMailDetail = $state<MailDetail | null>(null);
  let mailDetailLoading = $state(false);

  // Schedule state
  let scheduleWeekStart = $state(getMondayISO(new Date()));
  let courses = $state<Course[]>([]);
  let scheduleLoading = $state(false);
  let scheduleError = $state('');

  const hasActiveFilters = $derived(
    filters.query.trim() !== '' ||
      filters.from.trim() !== '' ||
      filters.unread ||
      filters.flagged ||
      filters.attachments ||
      filters.days > 0
  );

  const displayedMessages = $derived.by<MailSummary[]>(() => {
    if (serverSearchResults !== null) {
      return serverSearchResults;
    }
    if (!hasActiveFilters) {
      return messages;
    }
    const q = filters.query.trim().toLowerCase();
    const fromQ = filters.from.trim().toLowerCase();
    const cutoff = filters.days > 0 ? Date.now() - filters.days * 86400 * 1000 : 0;

    return messages.filter((m) => {
      if (filters.unread && m.read) return false;
      if (filters.flagged && !m.flagged) return false;
      if (filters.attachments && !m.has_attachments) return false;
      if (cutoff > 0 && new Date(m.date).getTime() < cutoff) return false;
      if (fromQ) {
        const hitFrom = (m.from || []).some(
          (a) => a.name.toLowerCase().includes(fromQ) || a.email.toLowerCase().includes(fromQ)
        );
        if (!hitFrom) return false;
      }
      if (q) {
        const inSubj = m.subject.toLowerCase().includes(q);
        const inSnip = (m.snippet || '').toLowerCase().includes(q);
        const inFrom = (m.from || []).some(
          (a) => a.name.toLowerCase().includes(q) || a.email.toLowerCase().includes(q)
        );
        if (!inSubj && !inSnip && !inFrom) return false;
      }
      return true;
    });
  });

  function applyTheme(t: 'light' | 'dark') {
    theme = t;
    if (typeof document !== 'undefined') {
      document.documentElement.setAttribute('data-theme', t);
    }
    syncNativeTheme(t);
  }

  async function init() {
    booting = true;
    try {
      const s = await api.session();
      applyTheme(s.theme || 'light');
      authenticated = s.authenticated;
      account = s.account;

      if (authenticated) {
        void loadWorkspaceData();
      }
    } catch {
      applyTheme('light');
    } finally {
      booting = false;
    }
  }

  async function loadWorkspaceData() {
    await Promise.all([loadFolders(), loadMessages(false), loadSchedule(false)]);
  }

  async function login(localPart: string, password: string) {
    const res = await api.login(localPart, password);
    authenticated = res.authenticated;
    account = res.account;
    void loadWorkspaceData();
  }

  async function logout() {
    await api.logout();
    authenticated = false;
    account = null;
    messages = [];
    folders = [];
    courses = [];
    selectedMailUID = null;
    selectedMailDetail = null;
    settingsOpen = false;
  }

  async function toggleTheme() {
    const next: 'light' | 'dark' = theme === 'light' ? 'dark' : 'light';
    applyTheme(next);
    try {
      await api.setTheme(next);
    } catch {
      // keep local
    }
  }

  async function loadFolders() {
    try {
      const res = await api.folders();
      folders = res.folders || [];
    } catch {
      // non-fatal
    }
  }

  async function loadMessages(force = false) {
    mailLoading = true;
    mailError = '';
    serverSearchResults = null;
    try {
      const res = await api.messages(activeFolder, 0, 50, force);
      messages = res.messages || [];
      loadedCount = res.loaded_count;
      totalCount = res.total_count;
      hasMore = res.has_more;
    } catch (e) {
      mailError = e instanceof Error ? e.message : 'Erreur de chargement des mails';
    } finally {
      mailLoading = false;
    }
  }

  async function loadMoreMessages(count = 50) {
    if (mailLoadingMore || !hasMore) return;
    mailLoadingMore = true;
    try {
      const res = await api.messages(activeFolder, loadedCount, count, false);
      messages = res.messages || [];
      loadedCount = res.loaded_count;
      totalCount = res.total_count;
      hasMore = res.has_more;
    } catch (e) {
      mailError = e instanceof Error ? e.message : 'Erreur chargement supplémentaire';
    } finally {
      mailLoadingMore = false;
    }
  }

  async function selectFolder(folderName: string) {
    if (activeFolder === folderName) return;
    activeFolder = folderName;
    selectedMailUID = null;
    selectedMailDetail = null;
    serverSearchResults = null;
    await loadMessages(false);
  }

  async function runServerSearch() {
    if (!hasActiveFilters) {
      serverSearchResults = null;
      return;
    }
    searchingServer = true;
    try {
      const res = await api.searchMessages({
        folder: activeFolder,
        q: filters.query.trim(),
        from: filters.from.trim(),
        unread: filters.unread,
        flagged: filters.flagged,
        attachments: filters.attachments,
        days: filters.days,
        server: true,
      });
      serverSearchResults = res.messages || [];
    } catch {
      // fallback to local filter silently
    } finally {
      searchingServer = false;
    }
  }

  function resetFilters() {
    filters.query = '';
    filters.from = '';
    filters.unread = false;
    filters.flagged = false;
    filters.attachments = false;
    filters.days = 0;
    serverSearchResults = null;
  }

  async function openMail(uid: number, folder?: string) {
    const targetFolder = folder || activeFolder;
    if (targetFolder !== activeFolder) {
      activeFolder = targetFolder;
    }
    mobileTab = 'mail';
    selectedMailUID = uid;
    mailDetailLoading = true;
    try {
      const det = await api.getMessage(targetFolder, uid);
      selectedMailDetail = det;
      messages = messages.map((m) => (m.uid === uid && m.folder === targetFolder ? { ...m, read: true } : m));
      if (serverSearchResults) {
        serverSearchResults = serverSearchResults.map((m) =>
          m.uid === uid && m.folder === targetFolder ? { ...m, read: true } : m
        );
      }
    } catch (e) {
      mailError = e instanceof Error ? e.message : 'Impossible de lire ce mail';
    } finally {
      mailDetailLoading = false;
    }
  }

  function closeMail() {
    selectedMailUID = null;
    selectedMailDetail = null;
  }

  async function toggleRead(uid: number, folder: string, currentRead: boolean) {
    const next = !currentRead;
    messages = messages.map((m) => (m.uid === uid && m.folder === folder ? { ...m, read: next } : m));
    if (selectedMailDetail && selectedMailDetail.uid === uid) {
      selectedMailDetail = { ...selectedMailDetail, read: next };
    }
    await api.setMailFlags(folder, uid, { read: next });
  }

  async function toggleFlag(uid: number, folder: string, currentFlag: boolean) {
    const next = !currentFlag;
    messages = messages.map((m) => (m.uid === uid && m.folder === folder ? { ...m, flagged: next } : m));
    if (selectedMailDetail && selectedMailDetail.uid === uid) {
      selectedMailDetail = { ...selectedMailDetail, flagged: next };
    }
    await api.setMailFlags(folder, uid, { flagged: next });
  }

  async function deleteMail(uid: number, folder: string) {
    await api.deleteMessage(folder, uid);
    messages = messages.filter((m) => !(m.uid === uid && m.folder === folder));
    if (serverSearchResults) {
      serverSearchResults = serverSearchResults.filter((m) => !(m.uid === uid && m.folder === folder));
    }
    if (loadedCount > 0) loadedCount--;
    if (totalCount > 0) totalCount--;
    if (selectedMailUID === uid) {
      closeMail();
    }
  }

  async function loadSchedule(force = false) {
    scheduleLoading = true;
    scheduleError = '';
    const start = scheduleWeekStart;
    const end = addDaysISO(start, 6);
    try {
      const res = await api.schedule(start, end, force);
      courses = res.courses || [];
    } catch (e) {
      scheduleError = e instanceof Error ? e.message : 'Erreur chargement emploi du temps';
    } finally {
      scheduleLoading = false;
    }
  }

  async function shiftWeek(deltaWeeks: number) {
    scheduleWeekStart = addDaysISO(scheduleWeekStart, deltaWeeks * 7);
    await loadSchedule(false);
  }

  async function goToToday() {
    scheduleWeekStart = getMondayISO(new Date());
    await loadSchedule(false);
  }

  return {
    get booting() { return booting; },
    get authenticated() { return authenticated; },
    get account() { return account; },
    get theme() { return theme; },
    get mobileTab() { return mobileTab; },
    set mobileTab(v: 'mail' | 'schedule') { mobileTab = v; },
    get settingsOpen() { return settingsOpen; },
    set settingsOpen(v: boolean) { settingsOpen = v; },

    get folders() { return folders; },
    get activeFolder() { return activeFolder; },
    get messages() { return messages; },
    get displayedMessages() { return displayedMessages; },
    get loadedCount() { return loadedCount; },
    get totalCount() { return totalCount; },
    get hasMore() { return hasMore; },
    get mailLoading() { return mailLoading; },
    get mailLoadingMore() { return mailLoadingMore; },
    get mailError() { return mailError; },

    get filters() { return filters; },
    get hasActiveFilters() { return hasActiveFilters; },
    get serverSearchResults() { return serverSearchResults; },
    set serverSearchResults(v: MailSummary[] | null) { serverSearchResults = v; },
    get searchingServer() { return searchingServer; },

    get selectedMailUID() { return selectedMailUID; },
    get selectedMailDetail() { return selectedMailDetail; },
    get mailDetailLoading() { return mailDetailLoading; },

    get scheduleWeekStart() { return scheduleWeekStart; },
    get courses() { return courses; },
    get scheduleLoading() { return scheduleLoading; },
    get scheduleError() { return scheduleError; },

    init,
    login,
    logout,
    toggleTheme,
    loadFolders,
    loadMessages,
    loadMoreMessages,
    selectFolder,
    runServerSearch,
    resetFilters,
    openMail,
    closeMail,
    toggleRead,
    toggleFlag,
    deleteMail,
    loadSchedule,
    shiftWeek,
    goToToday,
  };
}

export function getMondayISO(date: Date): string {
  const d = new Date(date.getFullYear(), date.getMonth(), date.getDate());
  const day = d.getDay();
  const diff = day === 0 ? -6 : 1 - day;
  d.setDate(d.getDate() + diff);
  return toISODate(d);
}

export function addDaysISO(iso: string, days: number): string {
  const [y, m, d] = iso.split('-').map(Number);
  const dt = new Date(y, m - 1, d + days);
  return toISODate(dt);
}

export function toISODate(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export const app = createAppStore();
