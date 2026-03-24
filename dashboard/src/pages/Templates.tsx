import { useEffect, useState, useCallback } from 'react';
import { Plus, Edit2, Eye, ToggleLeft, ToggleRight, BookOpen, RefreshCw, Mail, MessageSquare, Bell, Zap, Laptop } from 'lucide-react';
import { cn } from '../lib/utils';
import { listTemplates, createTemplate, updateTemplate, previewTemplate, listApplications } from '../lib/api';
import type { Template, Application } from '../lib/api';
import { Modal } from '../components/Modal';
import { StatusBadge } from '../components/StatusBadge';
// Removed unused formatDistanceToNow
import { useTenant } from '../contexts/TenantContext';

const CHANNELS = [
  { value: 'email', label: 'Email', icon: <Mail className="w-4 h-4" /> },
  { value: 'sms', label: 'SMS', icon: <MessageSquare className="w-4 h-4" /> },
  { value: 'push', label: 'Push', icon: <Bell className="w-4 h-4" /> },
  { value: 'websocket', label: 'WebSocket', icon: <Zap className="w-4 h-4" /> },
  { value: 'inapp', label: 'In-App', icon: <Laptop className="w-4 h-4" /> },
];

interface FormState {
  application_id: string;
  name: string;
  channel: string;
  subject: string;
  body: string;
  body_html: string;
  is_active: boolean;
}

const EMPTY_FORM: FormState = {
  application_id: '',
  name: '',
  channel: 'email',
  subject: '',
  body: '',
  body_html: '',
  is_active: true,
};

export function Templates() {
  const { currentTenant } = useTenant();
  const [apps, setApps] = useState<Application[]>([]);
  const [templates, setTemplates] = useState<Template[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Modals
  const [createOpen, setCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState<Template | null>(null);
  const [previewTarget, setPreviewTarget] = useState<Template | null>(null);
  const [previewRendered, setPreviewRendered] = useState('');
  const [previewVars, setPreviewVars] = useState('');

  // Form
  const [form, setForm] = useState<FormState>(EMPTY_FORM);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState('');

  const loadData = useCallback(async () => {
    if (!currentTenant) return;
    setLoading(true);
    try {
      const [appData, tmplData] = await Promise.all([
        listApplications(currentTenant.id),
        listTemplates() // Gets all templates for this tenant due to X-Tenant-ID header
      ]);
      setApps(appData ?? []);
      setTemplates(tmplData ?? []);
      setError('');
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  }, [currentTenant]);

  useEffect(() => { loadData(); }, [loadData]);

  const openCreate = () => {
    setForm({ ...EMPTY_FORM, application_id: apps.length > 0 ? apps[0].id : '' });
    setSaveError('');
    setCreateOpen(true);
  };

  const openEdit = (t: Template) => {
    setEditTarget(t);
    setForm({
      application_id: t.application_id,
      name: t.name,
      channel: t.channel,
      subject: t.subject,
      body: t.body,
      body_html: t.body_html,
      is_active: t.is_active,
    });
    setSaveError('');
  };

  const openPreview = async (t: Template) => {
    setPreviewTarget(t);
    setPreviewRendered(t.body);
    setPreviewVars('');
  };

  const handleRunPreview = async () => {
    if (!previewTarget) return;
    try {
      let vars: Record<string, string> = {};
      previewVars
        .split('\n')
        .filter(Boolean)
        .forEach((line) => {
          const [k, ...rest] = line.split('=');
          if (k) vars[k.trim()] = rest.join('=').trim();
        });
      const { rendered } = await previewTemplate(previewTarget.body, vars);
      setPreviewRendered(rendered);
    } catch (e: any) {
      setPreviewRendered('Error: ' + e.message);
    }
  };

  const handleCreate = async () => {
    if (!currentTenant) return;
    setSaving(true);
    setSaveError('');
    try {
      await createTemplate({ ...form, account_id: currentTenant.id });
      setCreateOpen(false);
      loadData();
    } catch (e: any) {
      setSaveError(e.message);
    } finally {
      setSaving(false);
    }
  };

  const handleEdit = async () => {
    if (!editTarget) return;
    setSaving(true);
    setSaveError('');
    try {
      await updateTemplate(editTarget.id, form);
      setEditTarget(null);
      loadData();
    } catch (e: any) {
      setSaveError(e.message);
    } finally {
      setSaving(false);
    }
  };

  const toggleActive = async (t: Template) => {
    try {
      await updateTemplate(t.id, { ...t, is_active: !t.is_active });
      loadData();
    } catch {/* ignore */}
  };

  // Helper to get app name
  const getAppName = (appId: string) => apps.find(a => a.id === appId)?.name || appId.slice(0, 8);

  if (!currentTenant) {
    return <div className="flex items-center justify-center p-12 text-slate-500">Loading context...</div>;
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
            Templates
          </h1>
          <p className="text-slate-400 mt-1">Reusable notification templates with variable slots</p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={loadData}
            className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400"
          >
            <RefreshCw className="w-4 h-4" />
          </button>
          <button
            onClick={openCreate}
            disabled={apps.length === 0}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm font-medium rounded-lg transition-colors shadow-lg shadow-blue-500/20 disabled:opacity-50"
            title={apps.length === 0 ? "Create an application first" : ""}
          >
            <Plus className="w-4 h-4" />
            New Template
          </button>
        </div>
      </div>

      {apps.length === 0 && !loading && (
        <div className="glass-card p-4 border-amber-500/20 bg-amber-500/5 text-amber-500 text-sm flex items-center justify-between">
          <span>You need to create an Application before you can create templates.</span>
        </div>
      )}

      {/* Error */}
      {error && (
        <div className="glass-card p-4 border-rose-500/20 bg-rose-500/5 text-rose-400 text-sm">
          {error}
        </div>
      )}

      {/* Loading */}
      {loading && (
        <div className="glass-card p-12 flex items-center justify-center">
          <div className="w-6 h-6 border-2 border-slate-600 border-t-blue-500 rounded-full animate-spin" />
        </div>
      )}

      {/* Empty */}
      {!loading && templates.length === 0 && !error && (
        <div className="glass-card p-16 flex flex-col items-center gap-4 text-slate-500">
          <BookOpen className="w-12 h-12 opacity-30" />
          <p className="font-medium text-slate-400">No templates yet</p>
          <p className="text-sm">Create your first notification template to get started.</p>
          {apps.length > 0 && (
            <button
              onClick={openCreate}
              className="mt-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm rounded-lg transition-colors"
            >
              Create Template
            </button>
          )}
        </div>
      )}

      {/* Table */}
      {!loading && templates.length > 0 && (
        <div className="glass-card overflow-hidden">
          <div className="overflow-x-auto w-full">
            <table className="w-full text-sm text-left">
              <thead className="bg-slate-800/50 text-slate-400 font-medium border-b border-slate-700/50">
                <tr>
                  <th className="px-6 py-3 whitespace-nowrap">Name</th>
                  <th className="px-6 py-3 whitespace-nowrap">Application</th>
                  <th className="px-6 py-3 whitespace-nowrap">Channel</th>
                  <th className="px-6 py-3 min-w-[150px]">Subject</th>
                  <th className="px-6 py-3 whitespace-nowrap text-center">Status</th>
                  <th className="px-6 py-3 text-right whitespace-nowrap">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-700/30">
                {templates.map((t) => {
                  const chIcon = CHANNELS.find((c) => c.value === t.channel);
                  return (
                    <tr key={t.id} className="hover:bg-slate-800/20 transition-colors">
                      <td className="px-6 py-4">
                        <p className="font-medium text-slate-200">{t.name}</p>
                        <p className="text-xs text-slate-500 font-mono truncate max-w-[120px]">{t.id.slice(0, 8)}…</p>
                      </td>
                      <td className="px-6 py-4">
                        <span className="inline-flex items-center px-2 py-1 rounded bg-slate-800 text-xs font-medium text-slate-300">
                          {getAppName(t.application_id)}
                        </span>
                      </td>
                      <td className="px-6 py-4">
                        <span className="flex items-center gap-1.5 text-slate-300">
                          <span className="text-slate-500">{chIcon?.icon}</span>
                          <span className="hidden sm:inline">{chIcon?.label ?? t.channel}</span>
                        </span>
                      </td>
                      <td className="px-6 py-4 text-slate-400 max-w-[200px] truncate">
                        {t.subject || <span className="italic text-slate-600">—</span>}
                      </td>
                      <td className="px-6 py-4 text-center">
                        <StatusBadge value={t.is_active ? 'active' : 'inactive'} />
                      </td>
                      <td className="px-6 py-4">
                        <div className="flex items-center justify-end gap-1">
                          <button
                            onClick={() => openPreview(t)}
                            title="Preview"
                            className="p-1.5 rounded-lg hover:bg-slate-700 text-slate-500 hover:text-slate-300 transition-colors"
                          >
                            <Eye className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => openEdit(t)}
                            title="Edit"
                            className="p-1.5 rounded-lg hover:bg-slate-700 text-slate-500 hover:text-slate-300 transition-colors"
                          >
                            <Edit2 className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => toggleActive(t)}
                            title={t.is_active ? 'Deactivate' : 'Activate'}
                            className="p-1.5 rounded-lg hover:bg-slate-700 transition-colors"
                          >
                            {t.is_active ? (
                              <ToggleRight className="w-4 h-4 text-emerald-400" />
                            ) : (
                              <ToggleLeft className="w-4 h-4 text-slate-600" />
                            )}
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* ── Create Modal ── */}
      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="New Template" size="lg">
        <TemplateForm
          form={form}
          setForm={setForm}
          apps={apps}
          saveError={saveError}
          saving={saving}
          onSubmit={handleCreate}
          onCancel={() => setCreateOpen(false)}
          submitLabel="Create Template"
        />
      </Modal>

      {/* ── Edit Modal ── */}
      <Modal
        open={!!editTarget}
        onClose={() => setEditTarget(null)}
        title={`Edit: ${editTarget?.name ?? ''}`}
        size="lg"
      >
        <TemplateForm
          form={form}
          setForm={setForm}
          apps={apps}
          saveError={saveError}
          saving={saving}
          onSubmit={handleEdit}
          onCancel={() => setEditTarget(null)}
          submitLabel="Save Changes"
          isEdit={true}
        />
      </Modal>

      <Modal
        open={!!previewTarget}
        onClose={() => setPreviewTarget(null)}
        title={`Preview: ${previewTarget?.name ?? ''}`}
        size="xl"
      >
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 p-1">
          {/* Left: Variables Editor */}
          <div className="space-y-4">
            <div>
              <div className="flex justify-between items-center mb-2">
                <label className="text-xs font-bold text-slate-500 uppercase tracking-widest">
                  Test Variables
                </label>
                <span className="text-[10px] text-slate-600 font-mono">KEY=value</span>
              </div>
              <textarea
                rows={8}
                className="w-full bg-slate-950 border border-slate-700/50 rounded-xl px-4 py-3 text-slate-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/20 font-mono resize-none transition-all"
                placeholder={'name=John Doe\ncompany=NotifySaaS\nplan=Enterprise'}
                value={previewVars}
                onChange={(e) => setPreviewVars(e.target.value)}
              />
            </div>
            
            <button
              onClick={handleRunPreview}
              className="w-full px-4 py-3 bg-blue-600 hover:bg-blue-500 text-white rounded-xl font-bold transition-all shadow-lg shadow-blue-500/20 flex items-center justify-center gap-2 group"
            >
              <Zap className="w-4 h-4 group-hover:fill-current transition-all" />
              Render Preview
            </button>
            
            <div className="p-4 bg-slate-800/30 border border-slate-700/30 rounded-xl">
               <h4 className="text-[10px] font-bold text-slate-500 uppercase tracking-widest mb-2 flex items-center gap-1.5">
                  <Laptop className="w-3 h-3" /> Tip
               </h4>
               <p className="text-xs text-slate-400 leading-relaxed">
                  Use Go template syntax like <code className="text-blue-400">{"{{.name}}"}</code> in your body to inject variables.
               </p>
            </div>
          </div>

          {/* Right: Rendered Output */}
          <div className="flex flex-col h-full min-h-[400px]">
            <label className="text-xs font-bold text-slate-500 uppercase tracking-widest mb-2">
              Live Preview
            </label>
            <div className="flex-1 bg-slate-900 border border-slate-700 rounded-2xl overflow-hidden flex flex-col shadow-inner">
               <div className="px-4 py-2 border-b border-slate-800 bg-slate-800/30 flex items-center gap-2">
                  <div className="w-2 h-2 rounded-full bg-rose-500/50" />
                  <div className="w-2 h-2 rounded-full bg-amber-500/50" />
                  <div className="w-2 h-2 rounded-full bg-emerald-500/50" />
                  <span className="ml-auto text-[10px] text-slate-500 font-mono uppercase tracking-tighter">
                     {previewTarget?.channel} View
                  </span>
               </div>
               <div className="flex-1 p-6 overflow-y-auto font-sans leading-relaxed text-slate-200">
                  {previewRendered ? (
                    <div dangerouslySetInnerHTML={{ __html: previewRendered.replace(/\n/g, '<br/>') }} />
                  ) : (
                    <div className="h-full flex flex-col items-center justify-center text-slate-600 italic gap-2 animate-pulse">
                       <Eye className="w-8 h-8 opacity-20" />
                       <p className="text-sm">Render your template to see it here</p>
                    </div>
                  )}
               </div>
            </div>
          </div>
        </div>
      </Modal>
    </div>
  );
}

// ── Shared form component ─────────────────────────────────────────────────────

interface TemplateFormProps {
  form: FormState;
  setForm: (f: FormState) => void;
  apps: Application[];
  saveError: string;
  saving: boolean;
  onSubmit: () => void;
  onCancel: () => void;
  submitLabel: string;
  isEdit?: boolean;
}

function TemplateForm({ form, setForm, apps, saveError, saving, onSubmit, onCancel, submitLabel, isEdit }: TemplateFormProps) {
  const set = (k: keyof FormState, v: string | boolean) =>
    setForm({ ...form, [k]: v });

  return (
    <div className="space-y-4">
      {saveError && (
        <div className="bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm p-3 rounded-lg">
          {saveError}
        </div>
      )}

      <div>
        <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Application *</label>
        <select
          value={form.application_id}
          onChange={(e) => set('application_id', e.target.value)}
          disabled={isEdit}
          className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40 appearance-none disabled:opacity-50"
        >
          {apps.map((a) => (
            <option key={a.id} value={a.id}>{a.name}</option>
          ))}
        </select>
      </div>

      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Name *</label>
          <input
            type="text"
            required
            value={form.name}
            onChange={(e) => set('name', e.target.value)}
            className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40"
            placeholder="e.g. Welcome Email"
          />
        </div>
        <div>
          <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Channel *</label>
          <select
            value={form.channel}
            onChange={(e) => set('channel', e.target.value)}
            className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40 appearance-none"
          >
            {CHANNELS.map((c) => (
              <option key={c.value} value={c.value}>{c.label}</option>
            ))}
          </select>
        </div>
      </div>

      <div>
        <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">Subject</label>
        <input
          type="text"
          value={form.subject}
          onChange={(e) => set('subject', e.target.value)}
          className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40"
          placeholder="e.g. Welcome to {{company}}"
        />
      </div>

      <div>
        <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">
          Body * <span className="text-slate-600 normal-case">(supports Go template syntax: {'{{.name}}'})</span>
        </label>
        <textarea
          required
          rows={5}
          value={form.body}
          onChange={(e) => set('body', e.target.value)}
          className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40 resize-none font-mono"
          placeholder={'Hi {{.name}},\n\nWelcome aboard!'}
        />
      </div>

      <div>
        <label className="block text-xs font-medium text-slate-400 mb-1.5 uppercase tracking-wider">HTML Body (optional)</label>
        <textarea
          rows={4}
          value={form.body_html}
          onChange={(e) => set('body_html', e.target.value)}
          className="w-full bg-slate-900/60 border border-slate-700 rounded-lg px-3 py-2.5 text-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500/40 resize-none font-mono"
          placeholder="<p>Hi <b>{{.name}}</b></p>"
        />
      </div>

      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={() => set('is_active', !form.is_active)}
          className={cn(
            'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
            form.is_active ? 'bg-blue-600' : 'bg-slate-700',
          )}
        >
          <span
            className={cn(
               'inline-block h-4 w-4 transform rounded-full bg-white transition-transform',
               form.is_active ? 'translate-x-6' : 'translate-x-1',
            )}
          />
        </button>
        <span className="text-sm text-slate-300">Active</span>
      </div>

      <div className="flex justify-end gap-3 pt-2 border-t border-slate-700/50 mt-4">
        <button
          onClick={onCancel}
          className="px-4 py-2 text-sm text-slate-400 hover:text-slate-200 hover:bg-slate-800 rounded-lg transition-colors"
        >
          Cancel
        </button>
        <button
          onClick={onSubmit}
          disabled={saving || !form.name || !form.body || !form.application_id}
          className="px-4 py-2 text-sm bg-blue-600 hover:bg-blue-500 text-white font-medium rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {saving ? 'Saving…' : submitLabel}
        </button>
      </div>
    </div>
  );
}
