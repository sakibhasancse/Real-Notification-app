import { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  ArrowLeft, Edit2, Trash2, Send, Activity, Clock, RefreshCw,
  CheckCircle2, XCircle, Loader2, TestTube2, Eye, EyeOff,
  ToggleLeft, ToggleRight, Star, AlertCircle, Shield, RotateCcw,
} from 'lucide-react';
import {
  getProvider, testProvider, listProviderAuditLogs, getProviderHealth,
  toggleProvider, setDefaultProvider, deleteProvider,
  PROVIDER_FIELDS,
  type ProviderConfig, type TestProviderResponse, type ProviderAuditLog,
} from '../services/provider.service';
import { ProviderHealthCard } from '../components/ProviderHealthCard';
import { AuditLogTable } from '../components/AuditLogTable';
import { ProviderForm } from '../components/ProviderForm';
import { cn } from '../lib/utils';

// PROVIDER_TYPE_LABELS_MAP isn't defined — use inline
const TYPE_LABELS: Record<string, string> = {
  smtp: 'SMTP', ses: 'Amazon SES', sendgrid: 'SendGrid',
  twilio: 'Twilio', messagebird: 'MessageBird',
  fcm: 'Firebase Cloud Messaging', apns: 'Apple Push (APNS)',
};

type Tab = 'overview' | 'credentials' | 'test' | 'audit';

export function ProviderDetail() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [provider, setProvider] = useState<ProviderConfig | null>(null);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState<Tab>('overview');

  // Test panel
  const [testTo, setTestTo] = useState('');
  const [testSubject, setTestSubject] = useState('Test Notification');
  const [testMessage, setTestMessage] = useState('This is a test notification from NotifySaaS.');
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<TestProviderResponse | null>(null);

  // Audit
  const [auditLogs, setAuditLogs] = useState<ProviderAuditLog[]>([]);
  const [auditLoading, setAuditLoading] = useState(false);

  // Edit
  const [showEdit, setShowEdit] = useState(false);

  // Credential rotation state
  const [showCredentials, setShowCredentials] = useState<Record<string, boolean>>({});

  const load = useCallback(async () => {
    if (!id) return;
    setLoading(true);
    try {
      const p = await getProvider(id);
      setProvider(p);
    } catch {
      navigate('/providers');
    } finally {
      setLoading(false);
    }
  }, [id, navigate]);

  useEffect(() => { load(); }, [load]);

  const loadAudit = useCallback(async () => {
    if (!id) return;
    setAuditLoading(true);
    try {
      const logs = await listProviderAuditLogs(id);
      setAuditLogs(logs);
    } finally {
      setAuditLoading(false);
    }
  }, [id]);

  useEffect(() => {
    if (activeTab === 'audit') loadAudit();
  }, [activeTab, loadAudit]);

  const handleToggle = async () => {
    if (!provider) return;
    await toggleProvider(provider.id);
    setProvider(prev => prev ? { ...prev, is_enabled: !prev.is_enabled } : prev);
  };

  const handleSetDefault = async () => {
    if (!provider) return;
    await setDefaultProvider(provider.id);
    setProvider(prev => prev ? { ...prev, is_default: true } : prev);
  };

  const handleDelete = async () => {
    if (!provider || !confirm(`Delete "${provider.name}"? This cannot be undone.`)) return;
    await deleteProvider(provider.id);
    navigate('/providers');
  };

  const handleTest = async () => {
    if (!provider) return;
    setTesting(true);
    setTestResult(null);
    try {
      const result = await testProvider(provider.id, {
        to: testTo,
        subject: testSubject,
        message: testMessage,
      });
      setTestResult(result);
      // Refresh health after test
      const health = await getProviderHealth(provider.id);
      setProvider(prev => prev ? { ...prev, health } : prev);
    } catch {
      setTestResult({ success: false, latency_ms: 0, message: 'Request failed', provider_id: provider.id, error: 'Could not reach API' });
    } finally {
      setTesting(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64 text-slate-500">
        <Loader2 className="w-6 h-6 animate-spin mr-2" />
        Loading provider...
      </div>
    );
  }

  if (!provider) return null;

  const credFields = PROVIDER_FIELDS[provider.provider_type] || [];
  const tabs: { value: Tab; label: string; icon: React.ReactNode }[] = [
    { value: 'overview',    label: 'Overview',     icon: <Activity className="w-3.5 h-3.5" /> },
    { value: 'credentials', label: 'Credentials',  icon: <Shield className="w-3.5 h-3.5" /> },
    { value: 'test',        label: 'Test',          icon: <TestTube2 className="w-3.5 h-3.5" /> },
    { value: 'audit',       label: 'Audit Log',     icon: <Clock className="w-3.5 h-3.5" /> },
  ];

  return (
    <div className="space-y-6">
      {/* Back + Header */}
      <div>
        <button
          onClick={() => navigate('/providers')}
          className="flex items-center gap-1.5 text-sm text-slate-500 hover:text-slate-300 mb-4 transition-colors"
        >
          <ArrowLeft className="w-4 h-4" />
          Back to Providers
        </button>

        <div className="flex items-start justify-between gap-4">
          <div className="flex items-center gap-4">
            {/* Channel icon */}
            <div className={cn(
              'p-3 rounded-xl border',
              provider.channel === 'email' ? 'bg-blue-500/10 border-blue-500/20 text-blue-400' :
              provider.channel === 'sms'   ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-400' :
              'bg-amber-500/10 border-amber-500/20 text-amber-400'
            )}>
              {provider.channel === 'email' ? <Send className="w-6 h-6" /> :
               provider.channel === 'sms'   ? <Send className="w-6 h-6" /> :
               <Send className="w-6 h-6" />}
            </div>
            <div>
              <div className="flex items-center gap-2 flex-wrap">
                <h1 className="text-2xl font-bold text-slate-200">{provider.name}</h1>
                {provider.is_default && (
                  <span className="flex items-center gap-1 px-2 py-0.5 bg-amber-500/20 border border-amber-500/30 rounded-full text-xs text-amber-400 font-medium">
                    <Star className="w-2.5 h-2.5" /> Default
                  </span>
                )}
                {/* Status dot */}
                <span className={cn(
                  'flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium border',
                  provider.status === 'active'   ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' :
                  provider.status === 'error'    ? 'bg-rose-500/10 text-rose-400 border-rose-500/20' :
                  'bg-slate-700/30 text-slate-400 border-slate-600/20'
                )}>
                  <span className={cn('w-1.5 h-1.5 rounded-full', provider.status === 'active' ? 'bg-emerald-400' : provider.status === 'error' ? 'bg-rose-400 animate-pulse' : 'bg-slate-500')} />
                  {provider.status}
                </span>
              </div>
              <div className="flex items-center gap-3 mt-1 text-sm text-slate-500">
                <span>{TYPE_LABELS[provider.provider_type] || provider.provider_type}</span>
                <span>·</span>
                <span className="capitalize">{provider.channel}</span>
                <span>·</span>
                <span className={cn(
                  'capitalize px-1.5 py-0.5 rounded text-xs',
                  provider.environment === 'production' ? 'text-purple-400' :
                  provider.environment === 'staging'    ? 'text-amber-400' : 'text-slate-500'
                )}>{provider.environment}</span>
              </div>
            </div>
          </div>

          {/* Action buttons */}
          <div className="flex gap-2 shrink-0">
            <button
              onClick={handleToggle}
              className={cn(
                'flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium border transition-all',
                provider.is_enabled
                  ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-400 hover:bg-emerald-500/20'
                  : 'bg-slate-800 border-slate-700 text-slate-400 hover:text-slate-200'
              )}
            >
              {provider.is_enabled ? <ToggleRight className="w-4 h-4" /> : <ToggleLeft className="w-4 h-4" />}
              {provider.is_enabled ? 'Enabled' : 'Disabled'}
            </button>
            {!provider.is_default && (
              <button
                onClick={handleSetDefault}
                className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium border bg-slate-800 border-slate-700 text-slate-400 hover:text-amber-400 transition-all"
              >
                <Star className="w-4 h-4" />
                Set Default
              </button>
            )}
            <button
              onClick={() => setShowEdit(true)}
              className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium border bg-slate-800 border-slate-700 text-slate-400 hover:text-slate-200 transition-all"
            >
              <Edit2 className="w-4 h-4" />
              Edit
            </button>
            <button
              onClick={handleDelete}
              className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium border bg-rose-500/10 border-rose-500/20 text-rose-400 hover:bg-rose-500/20 transition-all"
            >
              <Trash2 className="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="flex gap-1 border-b border-slate-700/50">
        {tabs.map(tab => (
          <button
            key={tab.value}
            onClick={() => setActiveTab(tab.value)}
            className={cn(
              'flex items-center gap-2 px-4 py-2.5 text-sm font-medium border-b-2 transition-all -mb-px',
              activeTab === tab.value
                ? 'border-blue-500 text-blue-400'
                : 'border-transparent text-slate-500 hover:text-slate-300'
            )}
          >
            {tab.icon}
            {tab.label}
          </button>
        ))}
      </div>

      {/* Tab Content */}
      {activeTab === 'overview' && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Config summary */}
          <div className="lg:col-span-2 space-y-4">
            <div className="glass-card p-5">
              <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider mb-4">Configuration</h3>
              <div className="grid grid-cols-2 gap-4">
                {[
                  { label: 'Channel',        value: provider.channel },
                  { label: 'Provider Type',  value: TYPE_LABELS[provider.provider_type] || provider.provider_type },
                  { label: 'Environment',    value: provider.environment },
                  { label: 'Rate Limit',     value: `${provider.rate_limit_per_min} req/min` },
                  { label: 'Max Retries',    value: String(provider.max_retries) },
                  { label: 'Retry Strategy', value: provider.retry_strategy },
                  { label: 'Fallback Order', value: provider.fallback_order === 0 ? 'Primary' : `#${provider.fallback_order + 1}` },
                  { label: 'Enabled',        value: provider.is_enabled ? 'Yes' : 'No' },
                ].map(item => (
                  <div key={item.label} className="space-y-1">
                    <p className="text-xs text-slate-500 uppercase tracking-wider">{item.label}</p>
                    <p className="text-sm font-medium text-slate-200 capitalize">{item.value}</p>
                  </div>
                ))}
              </div>
              <div className="mt-4 pt-4 border-t border-slate-700/30 text-xs text-slate-600">
                ID: <span className="font-mono">{provider.id}</span>
              </div>
            </div>
          </div>

          {/* Health card */}
          <div className="space-y-4">
            <div className="glass-card p-5">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider">Health</h3>
                <button
                  onClick={async () => {
                    const h = await getProviderHealth(provider.id);
                    setProvider(prev => prev ? { ...prev, health: h } : prev);
                  }}
                  className="text-slate-600 hover:text-slate-400 transition-colors"
                >
                  <RefreshCw className="w-3.5 h-3.5" />
                </button>
              </div>
              <ProviderHealthCard health={provider.health} />
            </div>
          </div>
        </div>
      )}

      {activeTab === 'credentials' && (
        <div className="glass-card p-5 space-y-5 max-w-2xl">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider">Credentials</h3>
              <p className="text-xs text-slate-600 mt-0.5">Values are masked. Click <RotateCcw className="inline w-3 h-3" /> Edit to rotate credentials.</p>
            </div>
            <button
              onClick={() => setShowEdit(true)}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium bg-blue-600 hover:bg-blue-500 text-white transition-colors"
            >
              <RotateCcw className="w-3 h-3" />
              Rotate Credentials
            </button>
          </div>

          {credFields.length === 0 && (
            <p className="text-slate-500 text-sm">No credential fields defined for this provider type.</p>
          )}
          {credFields.map(field => (
            <div key={field.key}>
              <label className="text-xs font-medium text-slate-400 uppercase tracking-wider mb-1.5 block">{field.label}</label>
              <div className="relative">
                <input
                  type={field.sensitive && !showCredentials[field.key] ? 'password' : 'text'}
                  value={provider.credentials?.[field.key] || '(not set)'}
                  readOnly
                  className="w-full bg-slate-800/50 border border-slate-700/50 text-slate-400 rounded-lg px-3 py-2.5 text-sm focus:outline-none cursor-not-allowed pr-10"
                />
                {field.sensitive && (
                  <button
                    onClick={() => setShowCredentials(prev => ({ ...prev, [field.key]: !prev[field.key] }))}
                    className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-500 hover:text-slate-300"
                  >
                    {showCredentials[field.key] ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  </button>
                )}
              </div>
            </div>
          ))}

          <div className="flex items-center gap-2 text-xs text-slate-600 p-3 bg-slate-800/30 rounded-lg border border-slate-700/30">
            <Shield className="w-3.5 h-3.5 text-blue-400" />
            Credentials are encrypted with AES-256-GCM at rest and never returned in plaintext.
          </div>
        </div>
      )}

      {activeTab === 'test' && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 max-w-4xl">
          {/* Test form */}
          <div className="glass-card p-5 space-y-4">
            <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider">Send Test Notification</h3>

            <div>
              <label className="text-xs font-medium text-slate-400 mb-1.5 block">
                {provider.channel === 'email' ? 'To Email' : provider.channel === 'sms' ? 'To Phone Number' : 'Device Token / Topic'}
              </label>
              <input
                type="text"
                value={testTo}
                onChange={e => setTestTo(e.target.value)}
                placeholder={
                  provider.channel === 'email' ? 'test@example.com' :
                  provider.channel === 'sms'   ? '+1234567890' :
                  'device-token or /topics/test'
                }
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 placeholder-slate-600"
              />
            </div>

            {provider.channel === 'email' && (
              <div>
                <label className="text-xs font-medium text-slate-400 mb-1.5 block">Subject</label>
                <input
                  type="text"
                  value={testSubject}
                  onChange={e => setTestSubject(e.target.value)}
                  className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50"
                />
              </div>
            )}

            <div>
              <label className="text-xs font-medium text-slate-400 mb-1.5 block">Message</label>
              <textarea
                value={testMessage}
                onChange={e => setTestMessage(e.target.value)}
                rows={3}
                className="w-full bg-slate-800 border border-slate-700 text-slate-200 rounded-lg px-3 py-2.5 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500/50 resize-none"
              />
            </div>

            <button
              onClick={handleTest}
              disabled={testing || !testTo}
              className="w-full py-2.5 bg-blue-600 hover:bg-blue-500 text-white rounded-lg text-sm font-medium flex items-center justify-center gap-2 transition-colors disabled:opacity-50"
            >
              {testing ? <Loader2 className="w-4 h-4 animate-spin" /> : <TestTube2 className="w-4 h-4" />}
              {testing ? 'Testing...' : 'Send Test'}
            </button>

            <p className="text-xs text-slate-600">
              Note: Tests run a connectivity check (SMTP dial / HTTP ping) — actual delivery requires valid credentials and recipient.
            </p>
          </div>

          {/* Result panel */}
          <div className="glass-card p-5 space-y-4">
            <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider">Response Log</h3>

            {!testResult && !testing && (
              <div className="flex flex-col items-center justify-center h-32 text-slate-600">
                <TestTube2 className="w-8 h-8 mb-2 opacity-30" />
                <p className="text-sm">Run a test to see the response</p>
              </div>
            )}

            {testing && (
              <div className="flex flex-col items-center justify-center h-32 text-slate-500 gap-3">
                <Loader2 className="w-8 h-8 animate-spin text-blue-500" />
                <p className="text-sm">Testing connectivity...</p>
              </div>
            )}

            {testResult && (
              <div className="space-y-4">
                {/* Status */}
                <div className={cn(
                  'flex items-center justify-between p-4 rounded-xl border',
                  testResult.success
                    ? 'bg-emerald-500/10 border-emerald-500/30'
                    : 'bg-rose-500/10 border-rose-500/30'
                )}>
                  <div className="flex items-center gap-3">
                    {testResult.success
                      ? <CheckCircle2 className="w-6 h-6 text-emerald-400" />
                      : <XCircle className="w-6 h-6 text-rose-400" />
                    }
                    <div>
                      <p className={cn('font-semibold', testResult.success ? 'text-emerald-300' : 'text-rose-300')}>
                        {testResult.success ? 'Connectivity OK' : 'Test Failed'}
                      </p>
                      <p className="text-xs text-slate-500 mt-0.5">{testResult.message}</p>
                    </div>
                  </div>
                  <div className="text-right">
                    <p className={cn('text-lg font-bold', testResult.success ? 'text-emerald-400' : 'text-rose-400')}>
                      {testResult.latency_ms}ms
                    </p>
                    <p className="text-xs text-slate-600">latency</p>
                  </div>
                </div>

                {/* Error details */}
                {testResult.error && (
                  <div className="p-3 bg-rose-500/10 border border-rose-500/20 rounded-xl">
                    <p className="text-xs font-semibold text-rose-400 mb-1 flex items-center gap-1">
                      <AlertCircle className="w-3.5 h-3.5" /> Error Details
                    </p>
                    <p className="text-xs text-rose-300 font-mono leading-relaxed">{testResult.error}</p>
                  </div>
                )}

                {/* Raw JSON */}
                <details className="group">
                  <summary className="text-xs text-slate-500 cursor-pointer hover:text-slate-300 select-none">
                    View raw response
                  </summary>
                  <pre className="mt-2 p-3 bg-slate-900 rounded-lg text-xs text-slate-400 overflow-auto font-mono border border-slate-700/50">
                    {JSON.stringify(testResult, null, 2)}
                  </pre>
                </details>
              </div>
            )}
          </div>
        </div>
      )}

      {activeTab === 'audit' && (
        <div className="glass-card p-5 space-y-4 max-w-3xl">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-400 uppercase tracking-wider">Audit Log</h3>
            <button
              onClick={loadAudit}
              className="text-slate-600 hover:text-slate-400 transition-colors"
            >
              <RefreshCw className="w-3.5 h-3.5" />
            </button>
          </div>
          <AuditLogTable logs={auditLogs} loading={auditLoading} />
        </div>
      )}

      {/* Edit form */}
      {showEdit && (
        <ProviderForm
          provider={provider}
          onClose={() => setShowEdit(false)}
          onSaved={p => {
            setProvider(p);
            setShowEdit(false);
          }}
        />
      )}
    </div>
  );
}
