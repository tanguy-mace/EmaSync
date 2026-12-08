import type {
  Course,
  Folder,
  MailDetail,
  MailListResponse,
  MailSummary,
  SchoolAccount,
  SessionResponse,
} from './types';

declare global {
  interface Window {
    EmaSyncAndroid?: {
      openExternalUrl: (url: string) => void;
      setTheme: (theme: string) => void;
      isAndroidApp?: () => boolean;
    };
  }
}

export function syncNativeTheme(theme: 'light' | 'dark') {
  if (window.EmaSyncAndroid?.setTheme) {
    window.EmaSyncAndroid.setTheme(theme);
  }
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) {
    meta.setAttribute('content', theme === 'dark' ? '#0E1027' : '#F4F0EB');
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Erreur serveur (${res.status})`);
  }
  return data as T;
}

export const api = {
  session: () => request<SessionResponse>('/api/session'),

  login: (local_part: string, password: string) =>
    request<{ authenticated: boolean; account: SchoolAccount }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ local_part, password }),
    }),

  logout: () => request<{ ok: boolean }>('/api/auth/logout', { method: 'POST' }),

  setTheme: (theme: 'light' | 'dark') =>
    request<{ theme: 'light' | 'dark' }>('/api/settings/theme', {
      method: 'POST',
      body: JSON.stringify({ theme }),
    }),

  folders: () => request<{ folders: Folder[] }>('/api/mail/folders'),

  messages: (folder: string, offset = 0, limit = 40, force = false) =>
    request<MailListResponse>(
      `/api/mail/messages?folder=${encodeURIComponent(folder)}&offset=${offset}&limit=${limit}&force=${force ? '1' : '0'}`
    ),

  searchMessages: (params: {
    folder: string;
    q?: string;
    from?: string;
    unread?: boolean;
    flagged?: boolean;
    attachments?: boolean;
    days?: number;
    server?: boolean;
  }) => {
    const qs = new URLSearchParams({ folder: params.folder });
    if (params.q) qs.set('q', params.q);
    if (params.from) qs.set('from', params.from);
    if (params.unread) qs.set('unread', '1');
    if (params.flagged) qs.set('flagged', '1');
    if (params.attachments) qs.set('attachments', '1');
    if (params.days && params.days > 0) qs.set('days', String(params.days));
    if (params.server) qs.set('server', '1');
    return request<{ messages: MailSummary[] }>(`/api/mail/search?${qs.toString()}`);
  },

  getMessage: (folder: string, uid: number) =>
    request<MailDetail>(`/api/mail/message/${uid}?folder=${encodeURIComponent(folder)}`),

  setMailFlags: (folder: string, uid: number, flags: { read?: boolean; flagged?: boolean }) =>
    request<{ ok: boolean }>(`/api/mail/message/${uid}/flags`, {
      method: 'PATCH',
      body: JSON.stringify({ folder, ...flags }),
    }),

  deleteMessage: (folder: string, uid: number) =>
    request<{ ok: boolean }>(`/api/mail/message/${uid}?folder=${encodeURIComponent(folder)}`, {
      method: 'DELETE',
    }),

  attachmentUrl: (folder: string, uid: number, index: number) =>
    `/api/mail/attachment/${uid}/${index}?folder=${encodeURIComponent(folder)}`,

  schedule: (start: string, end: string, force = false) =>
    request<{ start: string; end: string; courses: Course[] }>(
      `/api/schedule?start=${encodeURIComponent(start)}&end=${encodeURIComponent(end)}&force=${force ? '1' : '0'}`
    ),
};
