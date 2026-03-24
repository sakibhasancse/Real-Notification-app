import { useState } from 'react';
import {
  Palette, Globe, Shield, Save, 
  CreditCard, Bell, 
} from 'lucide-react';
import { useTenant } from '../contexts/TenantContext';

export function Settings() {
  const { currentTenant } = useTenant();
  const [saving, setSaving] = useState(false);

  // Form states (mocked for now)
  const [branding, setBranding] = useState({
    primaryColor: '#3b82f6',
    logoUrl: '',
    fontFamily: 'Inter',
  });

  const [notifications, setNotifications] = useState({
    webhookUrl: '',
    senderEmail: 'notifications@yourdomain.com',
    senderName: currentTenant?.name || 'NotifySaaS',
  });

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    // Simulate API call
    await new Promise(r => setTimeout(r, 1000));
    setSaving(false);
  };

  if (!currentTenant) return null;

  return (
    <div className="space-y-6 max-w-4xl">
      {/* Header */}
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
            Settings
          </h1>
          <p className="text-slate-400 mt-1">Configure {currentTenant.name} workspace details</p>
        </div>
        <button
          onClick={handleSave}
          disabled={saving}
          className="flex items-center gap-2 px-6 py-2.5 bg-blue-600 hover:bg-blue-500 text-white font-semibold rounded-xl transition-all shadow-lg shadow-blue-500/20 disabled:opacity-50"
        >
          {saving ? (
            <div className="w-5 h-5 border-2 border-white/30 border-t-white rounded-full animate-spin" />
          ) : (
            <Save className="w-5 h-5" />
          )}
          {saving ? 'Saving...' : 'Save Changes'}
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Left Column - Navigation */}
        <div className="lg:col-span-1 space-y-1">
          <SettingsNavLink active icon={<Palette />} label="Branding & Design" />
          <SettingsNavLink icon={<Globe />} label="Domain & Emails" />
          <SettingsNavLink icon={<Bell />} label="Webhooks & Events" />
          <SettingsNavLink icon={<Shield />} label="Security & Access" />
          <SettingsNavLink icon={<CreditCard />} label="Billing & Plan" />
        </div>

        {/* Right Column - Forms */}
        <div className="lg:col-span-2 space-y-6">
          {/* Branding Section */}
          <section className="glass-card p-6 space-y-6">
            <div>
              <h2 className="text-lg font-semibold text-slate-200">Branding & Design</h2>
              <p className="text-sm text-slate-500">Customize how your notifications look to your users.</p>
            </div>

            <div className="grid grid-cols-2 gap-6">
              <div className="space-y-2">
                <label className="text-sm font-medium text-slate-400">Primary Color</label>
                <div className="flex gap-2">
                  <input
                    type="color"
                    value={branding.primaryColor}
                    onChange={(e) => setBranding({ ...branding, primaryColor: e.target.value })}
                    className="w-10 h-10 rounded-lg border-none bg-transparent cursor-pointer"
                  />
                  <input
                    type="text"
                    value={branding.primaryColor}
                    onChange={(e) => setBranding({ ...branding, primaryColor: e.target.value })}
                    className="flex-1 bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300 font-mono"
                  />
                </div>
              </div>

              <div className="space-y-2">
                <label className="text-sm font-medium text-slate-400">Font Family</label>
                <select
                  value={branding.fontFamily}
                  onChange={(e) => setBranding({ ...branding, fontFamily: e.target.value })}
                  className="w-full bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300"
                >
                  <option>Inter</option>
                  <option>Roboto</option>
                  <option>System UI</option>
                  <option>Monospace</option>
                </select>
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium text-slate-400">Workspace Logo URL</label>
              <input
                type="text"
                placeholder="https://example.com/logo.png"
                value={branding.logoUrl}
                onChange={(e) => setBranding({ ...branding, logoUrl: e.target.value })}
                className="w-full bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300"
              />
            </div>
          </section>

          {/* Email Settings */}
          <section className="glass-card p-6 space-y-6">
            <div>
              <h2 className="text-lg font-semibold text-slate-200">Sender Information</h2>
              <p className="text-sm text-slate-500">The name and email address your users will see.</p>
            </div>

            <div className="space-y-4">
              <div className="space-y-2">
                <label className="text-sm font-medium text-slate-400">Default Sender Name</label>
                <input
                  type="text"
                  value={notifications.senderName}
                  onChange={(e) => setNotifications({ ...notifications, senderName: e.target.value })}
                  className="w-full bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300"
                />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium text-slate-400">Default Reply-To Email</label>
                <input
                  type="email"
                  value={notifications.senderEmail}
                  onChange={(e) => setNotifications({ ...notifications, senderEmail: e.target.value })}
                  className="w-full bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300"
                />
              </div>
            </div>
          </section>
          
          {/* Webhooks Section */}
          <section className="glass-card p-6 space-y-6">
            <div>
              <h2 className="text-lg font-semibold text-slate-200">Webhooks</h2>
              <p className="text-sm text-slate-500">Receive real-time events when message status changes.</p>
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium text-slate-400">Webhook URL</label>
              <input
                type="text"
                placeholder="https://your-api.com/webhooks/notify"
                value={notifications.webhookUrl}
                onChange={(e) => setNotifications({ ...notifications, webhookUrl: e.target.value })}
                className="w-full bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300 font-mono"
              />
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}

function SettingsNavLink({ icon, label, active = false }: { icon: React.ReactNode; label: string; active?: boolean }) {
  return (
    <button
      className={`w-full flex items-center gap-3 px-4 py-3 rounded-xl text-sm font-medium transition-all ${
        active 
          ? 'bg-blue-600/10 text-blue-400 border border-blue-600/20' 
          : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50 border border-transparent'
      }`}
    >
      <span className={active ? 'text-blue-500' : 'text-slate-500'}>{icon}</span>
      {label}
    </button>
  );
}
