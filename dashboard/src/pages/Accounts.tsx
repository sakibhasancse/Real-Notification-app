import { useEffect, useState, useCallback } from 'react';
import {
  Plus, RefreshCw, Layers,
  Terminal, AlertCircle, CheckCircle2,
} from 'lucide-react';
import { formatDistanceToNow } from 'date-fns';
import {
  listApplications, createApplication,
} from '../lib/api';
import type { Application } from '../lib/api';
import { Modal } from '../components/Modal';
import { StatusBadge } from '../components/StatusBadge';
import { useTenant } from '../contexts/TenantContext';

export function Accounts() {
  const { currentTenant } = useTenant();
  const [apps, setApps] = useState<Application[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Create application modal
  const [createAppOpen, setCreateAppOpen] = useState(false);
  const [appForm, setAppForm] = useState({ name: '', description: '' });
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState('');

  const loadApps = useCallback(async () => {
    if (!currentTenant) return;
    setLoading(true);
    try {
      const data = await listApplications(currentTenant.id);
      setApps(data ?? []);
      setError('');
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  }, [currentTenant]);

  useEffect(() => { loadApps(); }, [loadApps]);

  const handleCreateApp = async () => {
    if (!currentTenant) return;
    setSaving(true);
    setSaveError('');
    try {
      const app = await createApplication(currentTenant.id, appForm);
      setApps((p) => [app, ...p]);
      setCreateAppOpen(false);
      setAppForm({ name: '', description: '' });
    } catch (e: any) {
      setSaveError(e.message);
    } finally {
      setSaving(false);
    }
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
      {/* Header */}
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
            Applications
          </h1>
          <p className="text-slate-400 mt-1">Manage applications for {currentTenant.name}</p>
        </div>
        <div className="flex gap-2">
          <button onClick={loadApps} className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400">
            <RefreshCw className="w-4 h-4" />
          </button>
          <button
            onClick={() => { setAppForm({ name: '', description: '' }); setSaveError(''); setCreateAppOpen(true); }}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm font-medium rounded-lg transition-colors shadow-lg shadow-blue-500/20"
          >
            <Plus className="w-4 h-4" />
            New Application
          </button>
        </div>
      </div>

      {error && (
        <div className="glass-card p-4 border-rose-500/20 bg-rose-500/5 text-rose-400 text-sm">{error}</div>
      )}

      {loading && (
        <div className="glass-card p-12 flex items-center justify-center">
          <div className="w-6 h-6 border-2 border-slate-600 border-t-blue-500 rounded-full animate-spin" />
        </div>
      )}

      {!loading && apps.length === 0 && !error && (
        <div className="glass-card p-16 flex flex-col items-center gap-4 text-slate-500">
          <Layers className="w-12 h-12 opacity-30" />
          <p className="font-medium text-slate-400">No applications yet</p>
          <button
            onClick={() => { setCreateAppOpen(true); }}
            className="mt-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm rounded-lg transition-colors"
          >
            Create First Application
          </button>
        </div>
      )}

      {/* Applications Grid */}
      {!loading && apps.length > 0 && (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {apps.map((app) => (
            <div key={app.id} className="glass-card p-6 flex flex-col hover:border-blue-500/30 transition-colors">
              <div className="flex justify-between items-start mb-4">
                <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-indigo-500/20 to-blue-500/20 border border-indigo-500/20 flex items-center justify-center text-indigo-400">
                  <Terminal className="w-6 h-6" />
                </div>
                <StatusBadge value={app.status} />
              </div>
              <h3 className="text-lg font-bold text-slate-200 mb-1">{app.name}</h3>
              <p className="text-sm text-slate-400 mb-4 line-clamp-2 min-h-[40px]">
                {app.description || 'No description provided.'}
              </p>
              <div className="mt-auto pt-4 border-t border-slate-700/50 flex items-center justify-between text-xs text-slate-500">
                <span className="font-mono bg-slate-800 px-2 py-1 rounded truncate max-w-[140px]">{app.id}</span>
                <span>{formatDistanceToNow(new Date(app.created_at), { addSuffix: true })}</span>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Create Application Modal */}
      <Modal
        open={createAppOpen}
        onClose={() => setCreateAppOpen(false)}
        title="Create Application"
      >
        <div className="space-y-4">
          {saveError && (
            <div className="flex items-center gap-2 bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm p-3 rounded-lg">
              <AlertCircle className="w-4 h-4 shrink-0" />
              {saveError}
            </div>
          )}
          <div>
            <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">App Name *</label>
            <input
              type="text"
              value={appForm.name}
              onChange={(e) => setAppForm({ ...appForm, name: e.target.value })}
              className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40"
              placeholder="E-commerce Store"
            />
          </div>
          <div>
            <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Description</label>
            <textarea
              rows={3}
              value={appForm.description}
              onChange={(e) => setAppForm({ ...appForm, description: e.target.value })}
              className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40 resize-none"
              placeholder="Main application for frontend notifications..."
            />
          </div>
          <div className="flex justify-end gap-3 pt-2 border-t border-slate-700/50">
            <button
              onClick={() => setCreateAppOpen(false)}
              className="px-4 py-2 text-sm text-slate-400 hover:text-slate-200 hover:bg-slate-800 rounded-lg transition-colors"
            >
              Cancel
            </button>
            <button
              onClick={handleCreateApp}
              disabled={saving || !appForm.name}
              className="px-4 py-2 text-sm bg-blue-600 hover:bg-blue-500 text-white font-medium rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {saving ? 'Creating…' : 'Create Application'}
            </button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
