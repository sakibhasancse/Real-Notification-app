import axios from 'axios';

const adminApi = axios.create({
  baseURL: import.meta.env.VITE_ADMIN_URL || 'http://localhost:8082/admin/v1',
  headers: { 'Content-Type': 'application/json' },
});

adminApi.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) config.headers.Authorization = `Bearer ${token}`;
  const tenantId = localStorage.getItem('tenantId');
  if (tenantId && !config.headers['X-Tenant-ID']) config.headers['X-Tenant-ID'] = tenantId;
  return config;
});

// ─── Types ───────────────────────────────────────────────────────────────────

export interface ProviderHealthStatus {
  id?: string;
  provider_id: string;
  status: 'active' | 'error' | 'unknown';
  last_success_at?: string;
  last_failure_at?: string;
  last_error?: string;
  success_count_24h: number;
  failure_count_24h: number;
  updated_at?: string;
}

export interface ProviderConfig {
  id: string;
  account_id?: string;
  channel: 'email' | 'sms' | 'push';
  provider_type: string;
  name: string;
  credentials?: Record<string, string>;
  is_enabled: boolean;
  is_default: boolean;
  environment: 'development' | 'staging' | 'production';
  rate_limit_per_min: number;
  max_retries: number;
  retry_strategy: 'linear' | 'exponential' | 'fixed';
  fallback_order: number;
  status: 'active' | 'inactive' | 'error' | 'unknown';
  last_checked_at?: string;
  last_error?: string;
  created_at: string;
  updated_at: string;
  health?: ProviderHealthStatus;
}

export interface CreateProviderRequest {
  channel: 'email' | 'sms' | 'push';
  provider_type: string;
  name: string;
  credentials: Record<string, string>;
  is_enabled?: boolean;
  is_default?: boolean;
  environment?: string;
  rate_limit_per_min?: number;
  max_retries?: number;
  retry_strategy?: string;
}

export interface ProviderAuditLog {
  id: string;
  provider_id?: string;
  account_id?: string;
  changed_by: string;
  action: string;
  diff?: Record<string, unknown>;
  created_at: string;
}

export interface FallbackChainEntry {
  provider_id: string;
  provider_name: string;
  provider_type: string;
  fallback_order: number;
  is_enabled: boolean;
}

export interface TestProviderRequest {
  to: string;
  subject?: string;
  message: string;
  payload?: Record<string, string>;
}

export interface TestProviderResponse {
  success: boolean;
  latency_ms: number;
  message: string;
  provider_id: string;
  error?: string;
}

// ─── Provider credential field definitions ────────────────────────────────────
export const PROVIDER_FIELDS: Record<string, { key: string; label: string; sensitive: boolean; placeholder?: string }[]> = {
  smtp: [
    { key: 'host', label: 'SMTP Host', sensitive: false, placeholder: 'smtp.gmail.com' },
    { key: 'port', label: 'Port', sensitive: false, placeholder: '587' },
    { key: 'username', label: 'Username', sensitive: false, placeholder: 'user@example.com' },
    { key: 'password', label: 'Password', sensitive: true },
    { key: 'from_email', label: 'From Email', sensitive: false, placeholder: 'noreply@example.com' },
    { key: 'from_name', label: 'From Name', sensitive: false, placeholder: 'My App' },
  ],
  ses: [
    { key: 'aws_access_key_id', label: 'AWS Access Key ID', sensitive: false },
    { key: 'aws_secret_access_key', label: 'AWS Secret Access Key', sensitive: true },
    { key: 'aws_region', label: 'AWS Region', sensitive: false, placeholder: 'us-east-1' },
    { key: 'from_email', label: 'From Email', sensitive: false },
  ],
  sendgrid: [
    { key: 'api_key', label: 'API Key', sensitive: true, placeholder: 'SG.xxxx' },
    { key: 'from_email', label: 'From Email', sensitive: false },
    { key: 'from_name', label: 'From Name', sensitive: false },
  ],
  twilio: [
    { key: 'account_sid', label: 'Account SID', sensitive: false, placeholder: 'ACxxxxxxxxxxxxxxxx' },
    { key: 'auth_token', label: 'Auth Token', sensitive: true },
    { key: 'from_number', label: 'From Number', sensitive: false, placeholder: '+1234567890' },
  ],
  messagebird: [
    { key: 'api_key', label: 'API Key', sensitive: true },
    { key: 'originator', label: 'Originator', sensitive: false, placeholder: 'MyApp' },
  ],
  fcm: [
    { key: 'server_key', label: 'Server Key', sensitive: true },
    { key: 'project_id', label: 'Project ID', sensitive: false },
  ],
  apns: [
    { key: 'key_id', label: 'Key ID', sensitive: false },
    { key: 'team_id', label: 'Team ID', sensitive: false },
    { key: 'bundle_id', label: 'Bundle ID', sensitive: false, placeholder: 'com.example.app' },
    { key: 'private_key', label: 'Private Key (.p8)', sensitive: true },
  ],
};

export const PROVIDER_TYPES_BY_CHANNEL: Record<string, { value: string; label: string }[]> = {
  email: [
    { value: 'smtp', label: 'SMTP' },
    { value: 'ses', label: 'Amazon SES' },
    { value: 'sendgrid', label: 'SendGrid' },
  ],
  sms: [
    { value: 'twilio', label: 'Twilio' },
    { value: 'messagebird', label: 'MessageBird' },
  ],
  push: [
    { value: 'fcm', label: 'Firebase Cloud Messaging (FCM)' },
    { value: 'apns', label: 'Apple Push (APNS)' },
  ],
};

// ─── API Calls ────────────────────────────────────────────────────────────────

export const listProviders = (channel?: string, environment?: string): Promise<ProviderConfig[]> => {
  const params: Record<string, string> = {};
  if (channel) params.channel = channel;
  if (environment) params.environment = environment;
  return adminApi.get('/providers', { params }).then(r => r.data);
};

export const getProvider = (id: string): Promise<ProviderConfig> =>
  adminApi.get(`/providers/${id}`).then(r => r.data);

export const createProvider = (data: CreateProviderRequest): Promise<ProviderConfig> =>
  adminApi.post('/providers', data).then(r => r.data);

export const updateProvider = (id: string, data: Partial<CreateProviderRequest> & { is_enabled?: boolean; is_default?: boolean; rate_limit_per_min?: number; max_retries?: number }): Promise<ProviderConfig> =>
  adminApi.put(`/providers/${id}`, data).then(r => r.data);

export const deleteProvider = (id: string): Promise<void> =>
  adminApi.delete(`/providers/${id}`).then(() => undefined);

export const toggleProvider = (id: string): Promise<{ id: string; is_enabled: boolean }> =>
  adminApi.patch(`/providers/${id}/toggle`).then(r => r.data);

export const setDefaultProvider = (id: string): Promise<{ id: string; is_default: boolean }> =>
  adminApi.patch(`/providers/${id}/set-default`).then(r => r.data);

export const testProvider = (id: string, data: TestProviderRequest): Promise<TestProviderResponse> =>
  adminApi.post(`/providers/${id}/test`, data).then(r => r.data);

export const getProviderHealth = (id: string): Promise<ProviderHealthStatus> =>
  adminApi.get(`/providers/${id}/health`).then(r => r.data);

export const listProviderAuditLogs = (id: string, limit = 50): Promise<ProviderAuditLog[]> =>
  adminApi.get(`/providers/${id}/audit`, { params: { limit } }).then(r => r.data);

export const listAllProviderAuditLogs = (limit = 100): Promise<ProviderAuditLog[]> =>
  adminApi.get('/providers/audit', { params: { limit } }).then(r => r.data);

export const getFallbackChain = (channel: string): Promise<{ channel: string; chain: FallbackChainEntry[] }> =>
  adminApi.get(`/channels/${channel}/fallback`).then(r => r.data);

export const updateFallbackChain = (channel: string, providerIds: string[]): Promise<{ channel: string; chain: FallbackChainEntry[] }> =>
  adminApi.put(`/channels/${channel}/fallback`, { provider_ids: providerIds }).then(r => r.data);
