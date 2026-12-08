export interface SchoolAccount {
  local_part: string;
  email: string;
  first_name: string;
  last_name: string;
  full_name: string;
}

export interface Folder {
  name: string;
  label: string;
  total: number;
  unread: number;
}

export interface MailAddress {
  name: string;
  email: string;
}

export interface MailSummary {
  uid: number;
  folder: string;
  subject: string;
  from: MailAddress[];
  to: MailAddress[];
  date: string;
  read: boolean;
  flagged: boolean;
  has_attachments: boolean;
  snippet: string;
  size: number;
}

export interface AttachmentMeta {
  index: number;
  filename: string;
  content_type: string;
  size: number;
}

export interface MailDetail extends MailSummary {
  cc?: MailAddress[];
  text_body: string;
  html_body: string;
  attachments: AttachmentMeta[];
}

export interface MailListResponse {
  folder: string;
  messages: MailSummary[];
  loaded_count: number;
  total_count: number;
  has_more: boolean;
}

export interface Course {
  date: string;
  hd: string;
  hf: string;
  cocle: string;
  matiere_id: number;
  seance_id: number;
  cours: string;
  salle: string;
  prof: string;
  promo: string;
  groupe: string;
  remarque: string;
  type_cours: string;
  categorie_cours: string;
}

export interface SessionResponse {
  authenticated: boolean;
  account: SchoolAccount | null;
  theme: 'light' | 'dark';
}

export interface SearchFilters {
  query: string;
  unread: boolean;
  flagged: boolean;
  attachments: boolean;
  days: number;
  from: string;
}
