import { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Mail, MessageSquare, Bell, Plus, RefreshCw, Settings2,
  Star, AlertCircle, CheckCircle2, ToggleLeft, ToggleRight,
  ChevronRight, Plug, Loader2,
} from 'lucide-react';
import {
  listProviders, toggleProvider, setDefaultProvider, getFallbackChain,
  type ProviderConfig, PROVIDER_TYPES_BY_CHANNEL,
} from '../services/provider.service';
import { ProviderForm } from '../components/ProviderForm';
import { FallbackChainEditor } from '../components/FallbackChainEditor';
import { ProviderHealthCard } from '../components/ProviderHealthCard';
import { cn } from '../lib/utils';

type Channel = 'email' | 'sms' | 'push';

const CHANNELS: { value: Channel; label: string; icon: React.ReactNode; color: string }[] = [
  { value: 'email', label: 'Email',           icon: <Mail className="w-5 h-5" />,          color: 'blue' },
  { value: 'sms',   label: 'SMS',             icon: <MessageSquare className="w-5 h-5" />, color: 'emerald' },
  { value: 'push',  label: 'Push',            icon: <Bell className="w-5 h-5" />,          color: 'amber' },
];

const PROVIDER_TYPE_LABELS: Record<string, string> = Object.fromEntries(
  Object.values(PROVIDER_TYPES_BY_CHANNEL)
    .flat()
    .map(p => [p.value, p.label])
);

export function Providers() {
  const navigate = useNavigate();
  const [activeChannel, setActiveChannel] = useState<Channel>('email');
  const [providers, setProviders] = useState<ProviderConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [chainData, setChainData] = useState<Record<string, { chain: import('../services/provider.service').FallbackChainEntry[] }>>({});
  const [showFallback, setShowFallback] = useState<Channel | null>(null);

  const loadProviders = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listProviders();
      setProviders(data);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { loadProviders(); }, [loadProviders]);

  const loadChain = async (channel: Channel) => {
    try {
      const data = await getFallbackChain(channel);
      setChainData(prev => ({ ...prev, [channel]: data }));
    } catch {
      // silent
    }
  };

  const handleToggle = async (p: ProviderConfig) => {
    await toggleProvider(p.id);
    setProviders(prev =>
      prev.map(x => x.id === p.id ? { ...x, is_enabled: !x.is_enabled } : x)
    );
  };

  const handleSetDefault = async (p: ProviderConfig) => {
    await setDefaultProvider(p.id);
    setProviders(prev =>
      prev.map(x =>
        x.channel === p.channel
          ? { ...x, is_default: x.id === p.id }
          : x
      )
    );
  };

  const channelProviders = providers.filter(p => p.channel === activeChannel);

  const statusConfig: Record<string, { color: string; label: string }> = {
    active:   { color: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20', label: 'Active' },
    inactive: { color: 'text-slate-400 bg-slate-700/30 border-slate-600/20',       label: 'Inactive' },
    error:    { color: 'text-rose-400 bg-rose-500/10 border-rose-500/20',           label: 'Error' },
    unknown:  { color: 'text-slate-500 bg-slate-800/30 border-slate-700/20',        label: 'Unknown' },
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
            Providers
          </h1>
          <p className="text-slate-400 mt-1">Configure and manage notification delivery providers</p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={loadProviders}
            className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400 flex items-center gap-2 text-sm"
          >
            <RefreshCw className="w-4 h-4" />
          </button>
          <button
            onClick={() => setShowForm(true)}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded-lg text-sm font-medium transition-colors shadow-lg shadow-blue-500/20"
          >
            <Plus className="w-4 h-4" />
            Add Provider
          </button>
        </div>
      </div>

      {/* Channel Tabs */}
      <div className="flex gap-1 p-1 bg-slate-800/50 rounded-xl border border-slate-700/30">
        {CHANNELS.map(ch => (
          <button
            key={ch.value}
            onClick={() => setActiveChannel(ch.value)}
            className={cn(
              'flex-1 flex items-center justify-center gap-2 py-2.5 px-4 rounded-lg text-sm font-medium transition-all',
              activeChannel === ch.value
                ? 'bg-slate-700 text-white shadow-sm'
                : 'text-slate-400 hover:text-slate-200'
            )}
          >
            <span className={activeChannel === ch.value ? `text-${ch.color}-400` : 'text-slate-600'}>
              {ch.icon}
            </span>
            {ch.label}
            <span className={cn(
              'ml-1 px-1.5 py-0.5 rounded-full text-xs font-bold',
              activeChannel === ch.value ? 'bg-slate-600 text-slate-300' : 'bg-slate-800 text-slate-600'
            )}>
              {providers.filter(p => p.channel === ch.value).length}
            </span>
          </button>
        ))}
      </div>

      {/* Provider Grid */}
      {loading ? (
        <div className="flex items-center justify-center h-48 text-slate-500">
          <Loader2 className="w-6 h-6 animate-spin mr-2" />
          Loading providers...
        </div>
      ) : channelProviders.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-56 glass-card gap-4">
          <Plug className="w-12 h-12 text-slate-700" />
          <div className="text-center">
            <p className="text-slate-300 font-semibold">No {activeChannel} providers configured</p>
            <p className="text-slate-500 text-sm mt-1">Add a provider to start sending {activeChannel} notifications</p>
          </div>
          <button
            onClick={() => setShowForm(true)}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded-lg text-sm font-medium"
          >
            <Plus className="w-4 h-4" />
            Add {CHANNELS.find(c => c.value === activeChannel)?.label} Provider
          </button>
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-4">
          {channelProviders.map(p => {
            const sc = statusConfig[p.status] || statusConfig.unknown;
            return (
              <div
                key={p.id}
                className={cn(
                  'glass-card p-5 space-y-4 relative overflow-hidden group cursor-pointer hover:border-slate-600/60 transition-all',
                  !p.is_enabled && 'opacity-60'
                )}
                onClick={() => navigate(`/providers/${p.id}`)}
              >
                {/* Default badge */}
                {p.is_default && (
                  <div className="absolute top-3 right-3">
                    <span className="flex items-center gap-1 px-2 py-0.5 bg-amber-500/20 border border-amber-500/30 rounded-full text-xs text-amber-400 font-medium">
                      <Star className="w-2.5 h-2.5" />
                      Default
                    </span>
                  </div>
                )}

                {/* Header */}
                <div className="flex items-start gap-3">
                  <div className={cn(
                    'p-2.5 rounded-xl border shrink-0',
                    p.channel === 'email' ? 'bg-blue-500/10 border-blue-500/20 text-blue-400' :
                    p.channel === 'sms' ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-400' :
                    'bg-amber-500/10 border-amber-500/20 text-amber-400'
                  )}>
                    {p.channel === 'email' ? <Mail className="w-5 h-5" /> :
                     p.channel === 'sms' ? <MessageSquare className="w-5 h-5" /> :
                     <Bell className="w-5 h-5" />}
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-base font-semibold text-slate-200 truncate pr-16">{p.name}</p>
                    <p className="text-xs text-slate-500 mt-0.5 uppercase tracking-wide">
                      {PROVIDER_TYPE_LABELS[p.provider_type] || p.provider_type}
                    </p>
                  </div>
                </div>

                {/* Status row */}
                <div className="flex items-center justify-between">
                  <span className={cn('text-xs font-medium px-2 py-0.5 rounded-full border', sc.color)}>
                    {sc.label}
                  </span>
                  <span className={cn(
                    'text-xs px-2 py-0.5 rounded-full border',
                    p.environment === 'production' ? 'bg-purple-500/10 border-purple-500/20 text-purple-400' :
                    p.environment === 'staging' ? 'bg-amber-500/10 border-amber-500/20 text-amber-400' :
                    'bg-slate-700/50 border-slate-600/30 text-slate-500'
                  )}>
                    {p.environment}
                  </span>
                </div>

                {/* Health row */}
                {p.health && (
                  <ProviderHealthCard health={p.health} compact />
                )}

                {/* Stats row */}
                <div className="grid grid-cols-3 gap-2 pt-1 border-t border-slate-700/30">
                  <div className="text-center">
                    <p className="text-xs text-slate-600">Rate limit</p>
                    <p className="text-xs font-bold text-slate-300">{p.rate_limit_per_min}/min</p>
                  </div>
                  <div className="text-center">
                    <p className="text-xs text-slate-600">Retries</p>
                    <p className="text-xs font-bold text-slate-300">{p.max_retries}</p>
                  </div>
                  <div className="text-center">
                    <p className="text-xs text-slate-600">Strategy</p>
                    <p className="text-xs font-bold text-slate-300 capitalize">{p.retry_strategy.slice(0, 3)}</p>
                  </div>
                </div>

                {/* Actions row */}
                <div className="flex items-center gap-2 pt-1" onClick={e => e.stopPropagation()}>
                  {/* Toggle */}
                  <button
                    onClick={() => handleToggle(p)}
                    title={p.is_enabled ? 'Disable' : 'Enable'}
                    className={cn('flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border',
                      p.is_enabled
                        ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-400 hover:bg-emerald-500/20'
                        : 'bg-slate-800 border-slate-700 text-slate-500 hover:text-slate-300'
                    )}
                  >
                    {p.is_enabled ? <ToggleRight className="w-3.5 h-3.5" /> : <ToggleLeft className="w-3.5 h-3.5" />}
                    {p.is_enabled ? 'Enabled' : 'Disabled'}
                  </button>

                  {/* Set default */}
                  {!p.is_default && (
                    <button
                      onClick={() => handleSetDefault(p)}
                      className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium bg-slate-800 border border-slate-700 text-slate-500 hover:text-amber-400 hover:border-amber-500/30 transition-all"
                    >
                      <Star className="w-3 h-3" />
                      Set Default
                    </button>
                  )}

                  <button
                    onClick={() => navigate(`/providers/${p.id}`)}
                    className="ml-auto p-1.5 rounded-lg hover:bg-slate-700 text-slate-600 hover:text-slate-300 transition-colors"
                  >
                    <ChevronRight className="w-4 h-4" />
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Fallback Chain Section */}
      {channelProviders.length > 1 && (
        <div className="glass-card p-6 space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-base font-semibold text-slate-200 flex items-center gap-2">
                <Settings2 className="w-4 h-4 text-slate-400" />
                Fallback Chain — {CHANNELS.find(c => c.value === activeChannel)?.label}
              </h2>
              <p className="text-xs text-slate-500 mt-0.5">
                Define the order in which providers are tried on failure
              </p>
            </div>
            {!showFallback && (
              <button
                onClick={async () => {
                  await loadChain(activeChannel);
                  setShowFallback(activeChannel);
                }}
                className="text-sm text-blue-400 hover:text-blue-300 transition-colors"
              >
                Configure →
              </button>
            )}
          </div>

          {showFallback === activeChannel && chainData[activeChannel] && (
            <FallbackChainEditor
              channel={activeChannel}
              chain={chainData[activeChannel].chain}
              onUpdated={chain => setChainData(prev => ({ ...prev, [activeChannel]: { chain } }))}
            />
          )}
        </div>
      )}

      {/* Channel Health Summary */}
      <div className="grid grid-cols-3 gap-4">
        {CHANNELS.map(ch => {
          const cProviders = providers.filter(p => p.channel === ch.value);
          const activeCount = cProviders.filter(p => p.status === 'active').length;
          const errorCount = cProviders.filter(p => p.status === 'error').length;
          return (
            <button
              key={ch.value}
              onClick={() => setActiveChannel(ch.value)}
              className={cn(
                'glass-card p-4 text-left hover:border-slate-600/60 transition-all',
                activeChannel === ch.value && 'border-blue-500/30 bg-blue-500/5'
              )}
            >
              <div className="flex items-center gap-2 mb-3">
                <span className={`text-${ch.color}-400`}>{ch.icon}</span>
                <span className="text-sm font-medium text-slate-300">{ch.label}</span>
              </div>
              <div className="flex items-center gap-3 text-xs">
                <span className="flex items-center gap-1 text-emerald-400">
                  <CheckCircle2 className="w-3 h-3" /> {activeCount} active
                </span>
                {errorCount > 0 && (
                  <span className="flex items-center gap-1 text-rose-400">
                    <AlertCircle className="w-3 h-3" /> {errorCount} error
                  </span>
                )}
                <span className="text-slate-600">{cProviders.length} total</span>
              </div>
            </button>
          );
        })}
      </div>

      {/* Add Provider Form */}
      {showForm && (
        <ProviderForm
          channel={activeChannel}
          onClose={() => setShowForm(false)}
          onSaved={p => {
            setProviders(prev => [...prev, p]);
            setShowForm(false);
          }}
        />
      )}
    </div>
  );
}
