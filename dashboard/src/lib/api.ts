// ─── Base URLs ───────────────────────────────────────────────────────────────
export const ADMIN_API_BASE = 'http://localhost:8082/admin/v1';
export const API_BASE = 'http://localhost:8085/api/v1';
export const WS_URL = 'ws://localhost:8081/ws';
export const DEMO_API_KEY = 'nk_dev_test1234567890abc';

// ─── Core types ──────────────────────────────────────────────────────────────

export interface StatSummary {
  total_sent: number;
  total_delivered: number;
  total_failed: number;
  total_pending: number;
  delivery_rate: number;
  by_channel: Record<string, number>;
}

export interface Notification {
  id: string;
  application_id: string;
  account_id: string;
  user_id: string;
  title: string;
  message: string;
  priority: string;
  status: string;
  created_at: string;
  updated_at: string;
  user_email?: string;
  user_phone?: string;
}

export interface NotificationChannel {
  id: string;
  notification_id: string;
  channel: string;
  provider: string;
  status: string;
  attempts: number;
  last_error?: string;
  sent_at?: string;
  created_at: string;
}

export interface NotificationDetail {
  notification: Notification;
  channels: NotificationChannel[];
}

export interface Account {
  id: string;
  name: string;
  email: string;
  plan: string;
  status: string;
  quota_per_day: number;
  created_at: string;
}

export interface Application {
  id: string;
  account_id: string;
  name: string;
  description: string;
  status: string;
  created_at: string;
}

export interface APIKey {
  id: string;
  application_id: string;
  account_id: string;
  name: string;
  key_prefix: string;
  revoked: boolean;
  last_used_at?: string;
  created_at: string;
}

export interface APIKeyWithRaw extends APIKey {
  key: string; // raw key shown only on creation
}

export interface Template {
  id: string;
  application_id: string;
  account_id: string;
  name: string;
  channel: string;
  subject: string;
  body: string;
  body_html: string;
  is_active: boolean;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface Paginated<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

async function adminFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const url = `${ADMIN_API_BASE}${path}`;
  
  const headers = new Headers(init?.headers);
  headers.set('Content-Type', 'application/json');
  
  const token = localStorage.getItem('token');
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  
  const tenantId = localStorage.getItem('tenantId');
  if (tenantId) {
    headers.set('X-Tenant-ID', tenantId);
  }

  const res = await fetch(url, {
    ...init,
    headers,
  });
  
  if (res.status === 401) {
    console.warn('Unauthorized request to:', url, 'clearing session.');
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    if (window.location.pathname !== '/login') {
      window.location.href = '/login';
    }
  }

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error((body as any).error || `Request failed: ${res.status}`);
  }
  
  const text = await res.text();
  return text ? JSON.parse(text) : ({} as T);
}

// ─── Stats ───────────────────────────────────────────────────────────────────

export const fetchStats = (): Promise<StatSummary> =>
  adminFetch('/stats/summary');

// ─── Notifications ───────────────────────────────────────────────────────────

export const fetchNotifications = (
  page = 1,
  pageSize = 20,
): Promise<Paginated<Notification>> =>
  adminFetch(`/notifications?page=${page}&page_size=${pageSize}`);

export const fetchNotificationDetail = (id: string): Promise<NotificationDetail> =>
  adminFetch(`/notifications/${id}`);

export const retryNotification = (id: string): Promise<void> =>
  adminFetch(`/notifications/${id}/retry`, { method: 'POST' });

// ─── Send (via API-service, requires API key) ─────────────────────────────────

export const sendTestNotification = async (payload: {
  apiKey: string;
  user_id: string;
  title: string;
  message: string;
  priority: string;
  channels?: string[];
  template_id?: string;
}): Promise<{ id: string }> => {
  const { apiKey, ...bodyPayload } = payload;
  const res = await fetch(`${API_BASE}/notifications`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': apiKey,
    },
    body: JSON.stringify(bodyPayload),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error((body as any).error || 'Failed to send notification');
  }
  return res.json();
};

// ─── Accounts ────────────────────────────────────────────────────────────────

export const listAccounts = (): Promise<Account[]> =>
  adminFetch('/accounts');

export const getAccount = (id: string): Promise<Account> =>
  adminFetch(`/accounts/${id}`);

export const createAccount = (body: {
  name: string;
  email: string;
  plan: string;
  quota_per_day: number;
}): Promise<Account> =>
  adminFetch('/accounts', { method: 'POST', body: JSON.stringify(body) });

// ─── Applications ─────────────────────────────────────────────────────────────

export const listApplications = (accountId: string): Promise<Application[]> =>
  adminFetch(`/accounts/${accountId}/applications`);

export const createApplication = (
  accountId: string,
  body: { name: string; description: string },
): Promise<Application> =>
  adminFetch(`/accounts/${accountId}/applications`, {
    method: 'POST',
    body: JSON.stringify(body),
  });

// ─── API Keys ─────────────────────────────────────────────────────────────────

// Admin API has no GET for keys, so we maintain a client-side list
// using the account/application structure with create/revoke.

export const createAPIKey = (
  applicationId: string,
  name: string,
): Promise<APIKeyWithRaw> =>
  adminFetch(`/applications/${applicationId}/api-keys`, {
    method: 'POST',
    body: JSON.stringify({ name }),
  });

export const revokeAPIKey = (keyId: string): Promise<void> =>
  adminFetch(`/api-keys/${keyId}`, { method: 'DELETE' });

export const listAPIKeys = (applicationId: string): Promise<APIKey[]> =>
  adminFetch(`/applications/${applicationId}/api-keys`);

// ─── Templates ────────────────────────────────────────────────────────────────

export const listTemplates = (applicationId?: string): Promise<Template[]> =>
  adminFetch(`/templates${applicationId ? `?application_id=${applicationId}` : ''}`);

export const createTemplate = (body: Partial<Template>): Promise<Template> =>
  adminFetch('/templates', { method: 'POST', body: JSON.stringify(body) });

export const updateTemplate = (
  id: string,
  body: Partial<Template>,
): Promise<{ message: string; id: string }> =>
  adminFetch(`/templates/${id}`, { method: 'PUT', body: JSON.stringify(body) });

export const previewTemplate = (
  tmplBody: string,
  variables: Record<string, string>,
): Promise<{ rendered: string }> =>
  adminFetch('/templates/preview', {
    method: 'POST',
    body: JSON.stringify({ body: tmplBody, variables }),
  });

// ─── Health checks ────────────────────────────────────────────────────────────

export const checkHealth = async (
  url: string,
): Promise<{ ok: boolean; latencyMs: number }> => {
  const start = Date.now();
  try {
    const res = await fetch(url, { signal: AbortSignal.timeout(3000) });
    return { ok: res.ok, latencyMs: Date.now() - start };
  } catch {
    return { ok: false, latencyMs: Date.now() - start };
  }
};
