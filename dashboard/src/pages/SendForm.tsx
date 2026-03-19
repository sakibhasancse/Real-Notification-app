import { useEffect, useState } from 'react';
import { sendTestNotification, listTemplates, DEMO_API_KEY } from '../lib/api';
import type { Template } from '../lib/api';
import { Send, AlertCircle, CheckCircle2, BookOpen, Key } from 'lucide-react';
import { cn } from '../lib/utils';
import { useTenant } from '../contexts/TenantContext';

const CHANNELS = ['email', 'sms', 'push', 'websocket', 'inapp'];

export function SendForm() {
  const { currentTenant } = useTenant();
  const [loading, setLoading] = useState(false);
  const [success, setSuccess] = useState('');
  const [notifId, setNotifId] = useState('');
  const [error, setError] = useState('');

  // Templates
  const [templates, setTemplates] = useState<Template[]>([]);
  const [selectedTemplateId, setSelectedTemplateId] = useState('');

  const [form, setForm] = useState({
    apiKey: DEMO_API_KEY,
    user_id: 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    title: 'Hello from UI',
    message: 'This is a test message from the new dashboard.',
    priority: 'normal',
    channels: ['email', 'websocket'] as string[],
  });

  useEffect(() => {
    if (currentTenant) {
      listTemplates()
        .then((t) => setTemplates(t ?? []))
        .catch(() => {});
    }
  }, [currentTenant]);

  const handleTemplateChange = (id: string) => {
    setSelectedTemplateId(id);
    if (!id) return;
    const t = templates.find((tpl) => tpl.id === id);
    if (t) {
      setForm((prev) => ({
        ...prev,
        title: t.subject || t.name,
        message: t.body,
        channels: t.channel ? [t.channel] : prev.channels,
      }));
    }
  };

  const handleChannelToggle = (ch: string) => {
    setForm((prev) => ({
      ...prev,
      channels: prev.channels.includes(ch)
        ? prev.channels.filter((c) => c !== ch)
        : [...prev.channels, ch],
    }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.apiKey.trim()) {
      setError('An API Key is required to send notifications.');
      return;
    }
    setLoading(true);
    setError('');
    setSuccess('');
    setNotifId('');

    try {
      const res = await sendTestNotification({
        ...form,
        channels: form.channels.length > 0 ? form.channels : undefined,
        template_id: selectedTemplateId || undefined,
      });
      setNotifId(res.id ?? '');
      setSuccess('Notification dispatched successfully to the queue.');
    } catch (err: any) {
      setError(err.message || 'Failed to send');
    } finally {
      setLoading(false);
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
    <div className="max-w-2xl">
      <div className="mb-6">
        <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
          Send Notification
        </h1>
        <p className="text-slate-400 mt-1">Dispatch a test message via the API Service for {currentTenant.name}</p>
      </div>

      <div className="glass p-6 sm:p-8 rounded-xl relative overflow-hidden">
        <div className="absolute -top-24 -right-24 w-64 h-64 bg-blue-500 rounded-full blur-[100px] opacity-10 pointer-events-none" />

        {error && (
          <div className="mb-5 bg-rose-500/10 border border-rose-500/20 text-rose-400 p-4 rounded-lg flex items-start gap-3">
            <AlertCircle className="w-5 h-5 shrink-0" />
            <p className="text-sm">{error}</p>
          </div>
        )}

        {success && (
          <div className="mb-5 bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 p-4 rounded-lg flex items-start gap-3">
            <CheckCircle2 className="w-5 h-5 shrink-0" />
            <div>
              <p className="text-sm font-medium">{success}</p>
              {notifId && (
                <p className="text-xs mt-1 font-mono opacity-80">
                  ID: {notifId}
                </p>
              )}
            </div>
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-5 relative z-10">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-1.5 flex items-center gap-1.5">
                <Key className="w-4 h-4 text-slate-500" /> API Key *
              </label>
              <input
                required
                type="text"
                value={form.apiKey}
                onChange={(e) => setForm({ ...form, apiKey: e.target.value })}
                className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-2.5 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all font-mono text-sm"
                placeholder="nk_..."
              />
            </div>
            {/* Template selector */}
            {templates.length > 0 && (
              <div>
                <label className="block text-sm font-medium text-slate-300 mb-1.5 flex items-center gap-1.5">
                  <BookOpen className="w-4 h-4 text-slate-500" />
                  Use Template (optional)
                </label>
                <select
                  value={selectedTemplateId}
                  onChange={(e) => handleTemplateChange(e.target.value)}
                  className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-2.5 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all appearance-none"
                >
                  <option value="">— No template (manual input) —</option>
                  {templates
                    .filter((t) => t.is_active)
                    .map((t) => (
                      <option key={t.id} value={t.id}>
                        {t.name} ({t.channel})
                      </option>
                    ))}
                </select>
                {selectedTemplateId && (
                  <p className="text-xs text-slate-500 mt-1 absolute">
                    Template pre-filled.
                  </p>
                )}
              </div>
            )}
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-300 mb-1.5">User ID (Recipient)</label>
            <input
              required
              type="text"
              value={form.user_id}
              onChange={(e) => setForm({ ...form, user_id: e.target.value })}
              className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-2.5 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all font-mono text-sm"
              placeholder="UUID"
            />
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-1.5">Title / Subject</label>
              <input
                required
                type="text"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-2.5 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-300 mb-1.5">Priority</label>
              <select
                value={form.priority}
                onChange={(e) => setForm({ ...form, priority: e.target.value })}
                className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-2.5 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all appearance-none"
              >
                {['low', 'normal', 'high', 'critical'].map((p) => (
                  <option key={p} value={p}>{p.charAt(0).toUpperCase() + p.slice(1)}</option>
                ))}
              </select>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-300 mb-1.5">Message Body</label>
            <textarea
              required
              rows={4}
              value={form.message}
              onChange={(e) => setForm({ ...form, message: e.target.value })}
              className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-4 py-3 text-slate-200 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500 transition-all resize-none"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-300 mb-2">Target Channels</label>
            <div className="flex flex-wrap gap-2">
              {CHANNELS.map((ch) => {
                const active = form.channels.includes(ch);
                return (
                  <button
                    key={ch}
                    type="button"
                    onClick={() => handleChannelToggle(ch)}
                    className={cn(
                      'px-4 py-1.5 rounded-full text-sm font-medium transition-all border',
                      active
                        ? 'bg-blue-500/20 text-blue-300 border-blue-500/30'
                        : 'bg-slate-800/50 text-slate-400 border-slate-700 hover:bg-slate-800',
                    )}
                  >
                    {ch.charAt(0).toUpperCase() + ch.slice(1)}
                  </button>
                );
              })}
            </div>
            <p className="text-xs text-slate-500 mt-2">Leave all unselected to use user's default preferences.</p>
          </div>

          <div className="pt-4 border-t border-slate-700/50 flex justify-end">
            <button
              disabled={loading}
              type="submit"
              className="bg-blue-600 hover:bg-blue-500 text-white px-6 py-2.5 rounded-lg font-medium shadow-lg shadow-blue-500/20 transition-all focus:ring-2 focus:ring-blue-500/50 disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
            >
              {loading ? (
                <>
                  <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                  Sending…
                </>
              ) : (
                <>
                  <Send className="w-4 h-4" />
                  Dispatch
                </>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
