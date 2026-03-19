import { useState, useEffect } from 'react';
import { X, Eye, EyeOff, Loader2, CheckCircle2, AlertCircle, RotateCcw } from 'lucide-react';
import {
  PROVIDER_FIELDS, PROVIDER_TYPES_BY_CHANNEL,
  createProvider, updateProvider,
  type ProviderConfig, type CreateProviderRequest,
} from '../services/provider.service';
import { cn } from '../lib/utils';

interface ProviderFormProps {
  channel?: 'email' | 'sms' | 'push';
  provider?: ProviderConfig | null;
  onClose: () => void;
  onSaved: (p: ProviderConfig) => void;
}

const CHANNELS = [
  { value: 'email', label: 'Email' },
  { value: 'sms', label: 'SMS' },
  { value: 'push', label: 'Push' },
] as const;

export function ProviderForm({ channel: initialChannel, provider, onClose, onSaved }: ProviderFormProps) {
  const isEdit = !!provider;

  const [channel, setChannel] = useState<'email' | 'sms' | 'push'>(
    provider?.channel || initialChannel || 'email'
  );
  const [providerType, setProviderType] = useState(provider?.provider_type || '');
  const [name, setName] = useState(provider?.name || '');
  const [credentials, setCredentials] = useState<Record<string, string>>({});
  const [isEnabled, setIsEnabled] = useState(provider?.is_enabled ?? true);
  const [isDefault, setIsDefault] = useState(provider?.is_default ?? false);
  const [environment, setEnvironment] = useState(provider?.environment || 'production');
  const [rateLimitPerMin, setRateLimitPerMin] = useState(provider?.rate_limit_per_min || 1000);
  const [maxRetries, setMaxRetries] = useState(provider?.max_retries || 3);
  const [retryStrategy, setRetryStrategy] = useState(provider?.retry_strategy || 'exponential');
  const [showFields, setShowFields] = useState<Record<string, boolean>>({});
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const types = PROVIDER_TYPES_BY_CHANNEL[channel] || [];
  const fields = PROVIDER_FIELDS[providerType] || [];

  // When channel changes, reset provider type
  useEffect(() => {
    if (!isEdit) {
      setProviderType('');
      setCredentials({});
    }
  }, [channel, isEdit]);

  // When providerType changes, reset credentials
  useEffect(() => {
    if (!isEdit) setCredentials({});
  }, [providerType, isEdit]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!name.trim()) return setError('Name is required');
    if (!providerType) return setError('Provider type is required');

    setSaving(true);
    try {
      const payload: CreateProviderRequest = {
        channel,
        provider_type: providerType,
        name: name.trim(),
        credentials,
        is_enabled: isEnabled,
        is_default: isDefault,
        environment,
        rate_limit_per_min: rateLimitPerMin,
        max_retries: maxRetries,
        retry_strategy: retryStrategy,
      };

      let result: ProviderConfig;
      if (isEdit) {
        result = await updateProvider(provider!.id, payload);
      } else {
        result = await createProvider(payload);
      }
      onSaved(result);
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Failed to save provider';
      setError(msg);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-end">
      <div className="absolute inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className="relative w-full max-w-lg bg-slate-900 border-l border-slate-700/60 shadow-2xl flex flex-col h-full overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-700/50 flex justify-between items-center bg-slate-800/50">
          <div>
            <h2 className="font-semibold text-slate-200 text-lg">
              {isEdit ? 'Edit Provider' : 'Add Provider'}
            </h2>
            <p className="text-xs text-slate-500 mt-0.5">Configure credentials and delivery settings</p>
          </div>
          <button onClick={onClose} className="p-1.5 rounded-lg hover:bg-slate-700 text-slate-400">
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="flex-1 overflow-y-auto p-6 space-y-6">
          {/* Channel + Type */}
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Channel</label>
              <select
                value={channel}
                onChange={e => setChannel(e.target.value as typeof channel)}
                disabled={isEdit}
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 disabled:opacity-50"
              >
                {CHANNELS.map(c => (
                  <option key={c.value} value={c.value}>{c.label}</option>
                ))}
              </select>
            </div>

            <div>
              <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Provider Type</label>
              <select
                value={providerType}
                onChange={e => setProviderType(e.target.value)}
                disabled={isEdit}
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 disabled:opacity-50"
              >
                <option value="">Select type...</option>
                {types.map(t => (
                  <option key={t.value} value={t.value}>{t.label}</option>
                ))}
              </select>
            </div>
          </div>

          {/* Name */}
          <div>
            <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Display Name</label>
            <input
              type="text"
              value={name}
              onChange={e => setName(e.target.value)}
              placeholder="e.g. Primary SMTP Server"
              className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 placeholder-slate-600"
            />
          </div>

          {/* Credentials */}
          {fields.length > 0 && (
            <div className="space-y-4">
              <div className="flex items-center gap-2">
                <div className="h-px flex-1 bg-slate-700/50" />
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">Credentials</span>
                <div className="h-px flex-1 bg-slate-700/50" />
              </div>

              {fields.map(field => (
                <div key={field.key}>
                  <label className="text-xs font-medium text-slate-400 mb-1.5 block">{field.label}</label>
                  <div className="relative">
                    <input
                      type={field.sensitive && !showFields[field.key] ? 'password' : 'text'}
                      value={credentials[field.key] || ''}
                      onChange={e => setCredentials(prev => ({ ...prev, [field.key]: e.target.value }))}
                      placeholder={field.placeholder || (isEdit && field.sensitive ? '(unchanged — enter to rotate)' : '')}
                      className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 placeholder-slate-600 pr-10"
                    />
                    {field.sensitive && (
                      <button
                        type="button"
                        onClick={() => setShowFields(prev => ({ ...prev, [field.key]: !prev[field.key] }))}
                        className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-500 hover:text-slate-300"
                      >
                        {showFields[field.key] ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Settings divider */}
          <div className="flex items-center gap-2">
            <div className="h-px flex-1 bg-slate-700/50" />
            <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">Settings</span>
            <div className="h-px flex-1 bg-slate-700/50" />
          </div>

          {/* Environment */}
          <div>
            <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Environment</label>
            <div className="flex gap-2">
              {(['development', 'staging', 'production'] as const).map(env => (
                <button
                  key={env}
                  type="button"
                  onClick={() => setEnvironment(env)}
                  className={cn(
                    'flex-1 py-2 rounded-lg text-xs font-medium border transition-all capitalize',
                    environment === env
                      ? 'bg-blue-500/20 border-blue-500/50 text-blue-400'
                      : 'bg-slate-800 border-slate-700 text-slate-500 hover:text-slate-300'
                  )}
                >
                  {env}
                </button>
              ))}
            </div>
          </div>

          {/* Rate Limit & Retry */}
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Rate Limit (req/min)</label>
              <input
                type="number"
                value={rateLimitPerMin}
                onChange={e => setRateLimitPerMin(Number(e.target.value))}
                min={1}
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50"
              />
            </div>
            <div>
              <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Max Retries</label>
              <input
                type="number"
                value={maxRetries}
                onChange={e => setMaxRetries(Number(e.target.value))}
                min={0}
                max={10}
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50"
              />
            </div>
          </div>

          {/* Retry Strategy */}
          <div>
            <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-2 block">Retry Strategy</label>
            <div className="flex gap-2">
              {(['linear', 'exponential', 'fixed'] as const).map(s => (
                <button
                  key={s}
                  type="button"
                  onClick={() => setRetryStrategy(s)}
                  className={cn(
                    'flex-1 py-2 rounded-lg text-xs font-medium border transition-all capitalize',
                    retryStrategy === s
                      ? 'bg-purple-500/20 border-purple-500/50 text-purple-400'
                      : 'bg-slate-800 border-slate-700 text-slate-500 hover:text-slate-300'
                  )}
                >
                  {s}
                </button>
              ))}
            </div>
          </div>

          {/* Toggles */}
          <div className="space-y-3">
            <ToggleRow
              label="Enabled"
              description="Allow this provider to send notifications"
              value={isEnabled}
              onChange={setIsEnabled}
              color="blue"
            />
            <ToggleRow
              label="Set as Default"
              description="Use this provider as the primary for its channel"
              value={isDefault}
              onChange={setIsDefault}
              color="emerald"
            />
          </div>

          {error && (
            <div className="flex items-center gap-2 p-3 bg-rose-500/10 border border-rose-500/20 rounded-lg text-sm text-rose-400">
              <AlertCircle className="w-4 h-4 shrink-0" />
              {error}
            </div>
          )}
        </form>

        {/* Footer */}
        <div className="px-6 py-4 border-t border-slate-700/50 bg-slate-800/30 flex gap-3">
          <button
            type="button"
            onClick={onClose}
            className="flex-1 py-2.5 rounded-lg text-sm font-medium bg-slate-800 text-slate-400 hover:text-slate-200 border border-slate-700 transition-colors"
          >
            Cancel
          </button>
          <button
            onClick={handleSubmit}
            disabled={saving}
            className="flex-1 py-2.5 rounded-lg text-sm font-medium bg-blue-600 hover:bg-blue-500 text-white transition-colors disabled:opacity-50 flex items-center justify-center gap-2"
          >
            {saving ? <Loader2 className="w-4 h-4 animate-spin" /> : isEdit ? <RotateCcw className="w-4 h-4" /> : <CheckCircle2 className="w-4 h-4" />}
            {saving ? 'Saving...' : isEdit ? 'Update Provider' : 'Add Provider'}
          </button>
        </div>
      </div>
    </div>
  );
}

function ToggleRow({ label, description, value, onChange, color }: {
  label: string;
  description: string;
  value: boolean;
  onChange: (v: boolean) => void;
  color: string;
}) {
  return (
    <div className="flex items-center justify-between p-3 bg-slate-800/50 rounded-lg border border-slate-700/50">
      <div>
        <p className="text-sm font-medium text-slate-300">{label}</p>
        <p className="text-xs text-slate-500">{description}</p>
      </div>
      <button
        type="button"
        onClick={() => onChange(!value)}
        className={cn(
          'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 transition-colors duration-200 ease-in-out focus:outline-none',
          value ? `bg-${color}-500 border-${color}-500` : 'bg-slate-700 border-slate-700'
        )}
      >
        <span
          className={cn(
            'inline-block h-4 w-4 transform rounded-full bg-white shadow transition duration-200 ease-in-out',
            value ? 'translate-x-4' : 'translate-x-0'
          )}
        />
      </button>
    </div>
  );
}
