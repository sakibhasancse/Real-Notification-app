import { useEffect, useState, useCallback } from 'react';
import {
  Key, Plus, Trash2, Copy, CheckCircle2, AlertTriangle,
  ChevronRight, RefreshCw, Eye, EyeOff, AlertCircle,
} from 'lucide-react';
import { formatDistanceToNow } from 'date-fns';
import {
  listApplications, createAPIKey, revokeAPIKey, listAPIKeys,
} from '../lib/api';
import type { Application, APIKey, APIKeyWithRaw } from '../lib/api';
import { Modal } from '../components/Modal';
import { StatusBadge } from '../components/StatusBadge';
import { cn } from '../lib/utils';
import { useTenant } from '../contexts/TenantContext';

export function ApiKeys() {
  const { currentTenant } = useTenant();
  const [apps, setApps] = useState<Application[]>([]);
  const [selectedApp, setSelectedApp] = useState<Application | null>(null);
  const [keys, setKeys] = useState<APIKey[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Create key
  const [createOpen, setCreateOpen] = useState(false);
  const [keyName, setKeyName] = useState('');
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState('');
  const [newKey, setNewKey] = useState<APIKeyWithRaw | null>(null);
  const [copied, setCopied] = useState(false);
  const [showRawKey, setShowRawKey] = useState(false);

  // Revoke
  const [revokeTarget, setRevokeTarget] = useState<APIKey | null>(null);
  const [revoking, setRevoking] = useState(false);

  const loadApps = useCallback(async () => {
    if (!currentTenant) return;
    setLoading(true);
    try {
      const data = await listApplications(currentTenant.id);
      setApps(data ?? []);
      if (data?.length > 0 && !selectedApp) {
        handleSelectApp(data[0]);
      }
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  }, [currentTenant, selectedApp]);

  useEffect(() => { loadApps(); }, [loadApps]);

  const handleSelectApp = async (app: Application) => {
    setSelectedApp(app);
    setLoading(true);
    try {
      const data = await listAPIKeys(app.id);
      setKeys(data ?? []);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  const handleCreateKey = async () => {
    if (!selectedApp || !keyName.trim()) return;
    setCreating(true);
    setCreateError('');
    try {
      const k = await createAPIKey(selectedApp.id, keyName.trim());
      setNewKey(k);
      setKeys((prev) => [
        { ...k, key_prefix: k.key_prefix, revoked: false },
        ...prev,
      ]);
      setKeyName('');
    } catch (e: any) {
      setCreateError(e.message);
    } finally {
      setCreating(false);
    }
  };

  const handleRevoke = async () => {
    if (!revokeTarget) return;
    setRevoking(true);
    try {
      await revokeAPIKey(revokeTarget.id);
      setKeys((prev) => prev.map((k) => k.id === revokeTarget.id ? { ...k, revoked: true } : k));
      setRevokeTarget(null);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setRevoking(false);
    }
  };

  const copyToClipboard = async (text: string) => {
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  if (!currentTenant) {
    return (
      <div className="flex items-center justify-center h-64 text-slate-400">
        Loading organization context...
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
            API Keys
          </h1>
          <p className="text-slate-400 mt-1">Manage authentication keys scoped to applications</p>
        </div>
        <button onClick={loadApps} className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400">
          <RefreshCw className="w-4 h-4" />
        </button>
      </div>

      {error && (
        <div className="glass-card p-4 border-rose-500/20 bg-rose-500/5 text-rose-400 text-sm">{error}</div>
      )}

      {/* 2-column layout */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">

        {/* Column 1: Applications */}
        <div className="glass-card overflow-hidden lg:col-span-4 h-fit">
          <div className="px-4 py-3 border-b border-slate-700/50 bg-slate-800/30">
            <h2 className="text-sm font-semibold text-slate-300">1. Select Application</h2>
          </div>
          {loading ? (
            <div className="p-8 flex justify-center">
              <div className="w-5 h-5 border-2 border-slate-600 border-t-blue-500 rounded-full animate-spin" />
            </div>
          ) : apps.length === 0 ? (
            <div className="p-8 text-center text-slate-600 text-sm">
              No applications in this account.<br />Create one in the Applications page.
            </div>
          ) : (
            <div className="divide-y divide-slate-700/30 max-h-[420px] overflow-y-auto">
              {apps.map((app) => (
                <button
                  key={app.id}
                  onClick={() => handleSelectApp(app)}
                  className={cn(
                    'w-full flex items-center justify-between px-4 py-3 text-left transition-colors',
                    selectedApp?.id === app.id
                      ? 'bg-blue-500/10 border-l-2 border-blue-500'
                      : 'hover:bg-slate-800/40',
                  )}
                >
                  <div>
                    <p className="text-sm font-medium text-slate-200">{app.name}</p>
                    {app.description && (
                      <p className="text-xs text-slate-500 line-clamp-1">{app.description}</p>
                    )}
                  </div>
                  <ChevronRight className="w-4 h-4 text-slate-600" />
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Column 2: API Keys */}
        <div className="glass-card overflow-hidden lg:col-span-8">
          <div className="px-4 py-3 border-b border-slate-700/50 bg-slate-800/30 flex justify-between items-center">
            <h2 className="text-sm font-semibold text-slate-300">2. API Keys</h2>
            {selectedApp && (
              <button
                onClick={() => { setCreateError(''); setKeyName(''); setCreateOpen(true); }}
                className="flex items-center gap-1.5 px-3 py-1.5 text-xs text-white font-medium bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors shadow-lg shadow-blue-500/20"
              >
                <Plus className="w-3.5 h-3.5" /> Create Key
              </button>
            )}
          </div>
          {!selectedApp ? (
            <div className="p-12 flex flex-col items-center text-center text-slate-500">
              <Key className="w-12 h-12 opacity-30 mb-4" />
              <p>Select an application to view or manage its API keys.</p>
            </div>
          ) : keys.length === 0 ? (
            <div className="p-12 flex flex-col items-center text-center text-slate-500">
              <Key className="w-12 h-12 opacity-30 mb-4" />
              <p>No keys generated yet.</p>
              <button
                onClick={() => { setCreateError(''); setKeyName(''); setCreateOpen(true); }}
                className="mt-4 px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 text-sm font-medium rounded-lg transition-colors"
              >
                Create your first key
              </button>
            </div>
          ) : (
            <div className="divide-y divide-slate-700/30">
              {keys.map((k) => (
                <div key={k.id} className="p-5 flex items-start justify-between gap-4 hover:bg-slate-800/20 transition-colors">
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-3 mb-2">
                      <div className="w-8 h-8 rounded-lg bg-slate-800 border border-slate-700 flex items-center justify-center shrink-0 text-slate-400">
                        <Key className="w-4 h-4" />
                      </div>
                      <div>
                        <div className="flex items-center gap-2">
                          <p className="text-sm font-medium text-slate-200">{k.name}</p>
                          {k.revoked && <StatusBadge value="revoked" />}
                        </div>
                        <p className="text-xs text-slate-500 mt-0.5">
                          Created {formatDistanceToNow(new Date(k.created_at || Date.now()), { addSuffix: true })}
                        </p>
                      </div>
                    </div>
                    <div className="mt-4 ml-11">
                      <div className="inline-flex items-center gap-2 bg-slate-900/50 border border-slate-700/50 rounded-lg px-3 py-1.5">
                        <span className="text-sm font-mono text-slate-400">{k.key_prefix}••••••••••••••••••••••••</span>
                      </div>
                    </div>
                  </div>
                  {!k.revoked && (
                    <button
                      onClick={() => setRevokeTarget(k)}
                      title="Revoke Key"
                      className="p-2 rounded-lg hover:bg-rose-500/10 text-slate-500 hover:text-rose-400 transition-colors shrink-0 border border-transparent hover:border-rose-500/20"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* ── Create Key Modal ── */}
      <Modal open={createOpen} onClose={() => { setCreateOpen(false); setNewKey(null); }} title="Create API Key">
        {newKey ? (
          <div className="space-y-4">
             <div className="flex items-start gap-3 text-emerald-400 text-sm bg-emerald-500/10 border border-emerald-500/20 p-4 rounded-xl">
              <CheckCircle2 className="w-5 h-5 shrink-0 mt-0.5" />
              <div>
                <strong className="block mb-1 font-medium">Key created successfully</strong>
                Copy it now — it won't be shown again for security reasons.
              </div>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Raw API Key</label>
              <div className="flex items-center gap-2">
                <div className="flex-1 bg-slate-900 border border-slate-700 rounded-lg px-4 py-3 font-mono text-sm text-slate-300 overflow-hidden break-all">
                  {showRawKey ? newKey.key : `${newKey.key.slice(0, 12)}${'•'.repeat(32)}`}
                </div>
                <button
                  onClick={() => setShowRawKey((v) => !v)}
                  className="p-3 rounded-lg border border-slate-700 hover:bg-slate-800 text-slate-400 transition-colors"
                >
                  {showRawKey ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                </button>
                <button
                  onClick={() => copyToClipboard(newKey.key)}
                  className={cn(
                    'flex items-center gap-2 px-4 py-3 rounded-lg text-sm font-medium transition-colors border',
                    copied
                      ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                      : 'bg-blue-600 hover:bg-blue-500 text-white border-transparent',
                  )}
                >
                  {copied ? <CheckCircle2 className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                  {copied ? 'Copied' : 'Copy'}
                </button>
              </div>
            </div>

            <div className="flex justify-end pt-4 border-t border-slate-700/50 mt-6">
              <button
                onClick={() => { setCreateOpen(false); setNewKey(null); setCopied(false); setShowRawKey(false); }}
                className="px-6 py-2.5 text-sm bg-slate-700 hover:bg-slate-600 text-white font-medium rounded-lg transition-colors"
              >
                Done
              </button>
            </div>
          </div>
        ) : (
          <div className="space-y-4">
            {createError && (
              <div className="flex items-center gap-2 bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm p-3 rounded-lg">
                <AlertCircle className="w-4 h-4 shrink-0" />
                {createError}
              </div>
            )}
            <div>
              <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Key Name *</label>
              <input
                type="text"
                value={keyName}
                onChange={(e) => setKeyName(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleCreateKey()}
                className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-4 py-3 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40"
                placeholder="e.g. Production Server Key"
                autoFocus
              />
              <p className="text-xs text-slate-500 mt-2">
                Scoped to: <span className="font-medium text-slate-300">{selectedApp?.name}</span>
              </p>
            </div>
            <div className="flex justify-end gap-3 pt-4 border-t border-slate-700/50 mt-6">
              <button
                onClick={() => setCreateOpen(false)}
                className="px-5 py-2.5 text-sm font-medium text-slate-400 hover:text-slate-200 hover:bg-slate-800 rounded-lg transition-colors"
              >
                Cancel
              </button>
              <button
                onClick={handleCreateKey}
                disabled={creating || !keyName.trim()}
                className="px-5 py-2.5 text-sm bg-blue-600 hover:bg-blue-500 text-white font-medium rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {creating ? 'Generating…' : 'Generate Key'}
              </button>
            </div>
          </div>
        )}
      </Modal>

      {/* ── Revoke Confirmation Modal ── */}
      <Modal open={!!revokeTarget} onClose={() => setRevokeTarget(null)} title="Revoke API Key" size="sm">
        <div className="space-y-4">
          <div className="flex gap-4 p-4 bg-amber-500/10 border border-amber-500/20 rounded-xl">
            <AlertTriangle className="w-6 h-6 text-amber-500 shrink-0 mt-0.5" />
            <div className="text-sm text-slate-300">
              <p>Are you sure you want to revoke <strong className="text-white bg-slate-800 px-1.5 py-0.5 rounded">{revokeTarget?.name}</strong>?</p>
              <p className="text-amber-500/80 mt-2 text-xs">Any services using this key will immediately stop working. This action cannot be undone.</p>
            </div>
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button
              onClick={() => setRevokeTarget(null)}
              className="px-4 py-2 text-sm font-medium text-slate-400 hover:text-slate-200 hover:bg-slate-800 rounded-lg transition-colors"
            >
              Cancel
            </button>
            <button
              onClick={handleRevoke}
              disabled={revoking}
              className="px-4 py-2 text-sm bg-rose-600 hover:bg-rose-500 text-white font-medium rounded-lg transition-colors disabled:opacity-50"
            >
              {revoking ? 'Revoking…' : 'Revoke Key'}
            </button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
