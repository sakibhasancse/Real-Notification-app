import { useEffect, useState } from 'react';
import {
  Server, Database, Activity, Wifi, WifiOff, Copy, CheckCircle2,
  Globe, Shield, Zap, RefreshCw,
} from 'lucide-react';
import { ADMIN_API_BASE, API_BASE, WS_URL, DEMO_API_KEY, checkHealth } from '../lib/api';
import { cn } from '../lib/utils';

interface ServiceStatus {
  name: string;
  url: string;
  healthUrl: string;
  ok: boolean | null;
  latencyMs: number | null;
  icon: React.ReactNode;
  color: string;
}

const SERVICES: Omit<ServiceStatus, 'ok' | 'latencyMs'>[] = [
  {
    name: 'Admin API',
    url: ADMIN_API_BASE,
    healthUrl: 'http://localhost:8082/health',
    icon: <Shield className="w-5 h-5" />,
    color: 'text-blue-400',
  },
  {
    name: 'API Service',
    url: API_BASE,
    healthUrl: 'http://localhost:8085/health',
    icon: <Globe className="w-5 h-5" />,
    color: 'text-purple-400',
  },
  {
    name: 'WebSocket Gateway',
    url: WS_URL,
    healthUrl: 'http://localhost:8081/health',
    icon: <Zap className="w-5 h-5" />,
    color: 'text-amber-400',
  },
];

function CopyButton({ text, label }: { text: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };
  return (
    <button
      onClick={copy}
      className={cn(
        'flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-medium transition-colors border',
        copied
          ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
          : 'bg-slate-800 text-slate-400 hover:text-slate-200 border-slate-700 hover:bg-slate-700',
      )}
    >
      {copied ? <CheckCircle2 className="w-3.5 h-3.5" /> : <Copy className="w-3.5 h-3.5" />}
      {copied ? 'Copied' : (label ?? 'Copy')}
    </button>
  );
}

export function SystemStatus() {
  const [services, setServices] = useState<ServiceStatus[]>(
    SERVICES.map((s) => ({ ...s, ok: null, latencyMs: null })),
  );
  const [checking, setChecking] = useState(false);

  const checkAll = async () => {
    setChecking(true);
    const results = await Promise.all(
      SERVICES.map(async (s) => {
        const { ok, latencyMs } = await checkHealth(s.healthUrl);
        return { ...s, ok, latencyMs };
      }),
    );
    setServices(results);
    setChecking(false);
  };

  useEffect(() => { checkAll(); }, []);

  return (
    <div className="space-y-6 max-w-3xl">
      {/* Header */}
      <div>
        <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">
          System Status
        </h1>
        <p className="text-slate-400 mt-1">Global platform configuration and health status</p>
      </div>

      {/* Service Health */}
      <section className="glass-card p-6 space-y-4">
        <div className="flex justify-between items-center">
          <div className="flex items-center gap-2">
            <Activity className="w-5 h-5 text-slate-400" />
            <h2 className="text-lg font-semibold text-slate-200">Service Health</h2>
          </div>
          <button
            onClick={checkAll}
            disabled={checking}
            className="flex items-center gap-1.5 px-3 py-1.5 text-sm text-slate-400 hover:text-slate-200 hover:bg-slate-800 rounded-lg transition-colors border border-slate-700"
          >
            <RefreshCw className={cn('w-4 h-4', checking && 'animate-spin')} />
            {checking ? 'Checking…' : 'Refresh'}
          </button>
        </div>

        <div className="grid gap-3">
          {services.map((svc) => (
            <div
              key={svc.name}
              className="flex items-center justify-between bg-slate-900/60 border border-slate-700/50 rounded-xl px-4 py-3"
            >
              <div className="flex items-center gap-3">
                <div className={cn('p-2 rounded-lg bg-slate-800', svc.color)}>{svc.icon}</div>
                <div>
                  <p className="text-sm font-medium text-slate-200">{svc.name}</p>
                  <p className="text-xs font-mono text-slate-500">{svc.healthUrl}</p>
                </div>
              </div>

              <div className="flex items-center gap-3">
                {svc.latencyMs !== null && (
                  <span className="text-xs text-slate-500 font-mono">{svc.latencyMs}ms</span>
                )}
                <div
                  className={cn(
                    'flex items-center gap-1.5 text-xs font-medium px-2.5 py-1 rounded-full border',
                    svc.ok === null
                      ? 'bg-slate-700/40 text-slate-500 border-slate-700/30'
                      : svc.ok
                      ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                      : 'bg-rose-500/10 text-rose-400 border-rose-500/20',
                  )}
                >
                  {svc.ok === null ? (
                    <>
                      <div className="w-2 h-2 rounded-full bg-slate-600 animate-pulse" />
                      Checking
                    </>
                  ) : svc.ok ? (
                    <>
                      <Wifi className="w-3 h-3" /> Online
                    </>
                  ) : (
                    <>
                      <WifiOff className="w-3 h-3" /> Offline
                    </>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* API Endpoints */}
      <section className="glass-card p-6 space-y-4">
        <div className="flex items-center gap-2">
          <Server className="w-5 h-5 text-slate-400" />
          <h2 className="text-lg font-semibold text-slate-200">API Endpoints</h2>
        </div>

        <div className="space-y-3">
          {[
            { label: 'Admin API Base URL', value: ADMIN_API_BASE },
            { label: 'API Service Base URL', value: API_BASE },
            { label: 'WebSocket URL', value: WS_URL },
          ].map(({ label, value }) => (
            <div key={label}>
              <label className="block text-xs font-medium text-slate-500 uppercase tracking-wider mb-1.5">
                {label}
              </label>
              <div className="flex items-center gap-2">
                <code className="flex-1 bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300 font-mono">
                  {value}
                </code>
                <CopyButton text={value} />
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Default Test Credentials */}
      <section className="glass-card p-6 space-y-4">
        <div className="flex items-center gap-2">
          <Shield className="w-5 h-5 text-slate-400" />
          <h2 className="text-lg font-semibold text-slate-200">Test Credentials</h2>
        </div>

        <p className="text-sm text-slate-500">
          These seed credentials are used in development only. The API key below is pre-seeded in the database.
        </p>

        <div className="space-y-3">
          <div>
            <label className="block text-xs font-medium text-slate-500 uppercase tracking-wider mb-1.5">
              Dev API Key
            </label>
            <div className="flex items-center gap-2">
              <code className="flex-1 bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300 font-mono">
                {DEMO_API_KEY}
              </code>
              <CopyButton text={DEMO_API_KEY} />
            </div>
          </div>
          <div>
            <label className="block text-xs font-medium text-slate-500 uppercase tracking-wider mb-1.5">
              Seed User ID
            </label>
            <div className="flex items-center gap-2">
              <code className="flex-1 bg-slate-900/60 border border-slate-700/50 rounded-lg px-3 py-2 text-sm text-slate-300 font-mono">
                a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11
              </code>
              <CopyButton text="a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" />
            </div>
          </div>
        </div>
      </section>

      {/* About */}
      <section className="glass-card p-6 space-y-3">
        <div className="flex items-center gap-2">
          <Database className="w-5 h-5 text-slate-400" />
          <h2 className="text-lg font-semibold text-slate-200">About</h2>
        </div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          {[
            ['Platform', 'NotifySaaS Dashboard'],
            ['Version', '1.0.0'],
            ['Backend', 'Go + Fiber + Kafka + PostgreSQL + Redis'],
            ['Frontend', 'React + Vite + TypeScript + Tailwind CSS'],
            ['Channels', 'Email · SMS · Push · WebSocket · In-App'],
            ['Architecture', 'Microservices with distributed tracing'],
          ].map(([k, v]) => (
            <div key={k}>
              <p className="text-slate-500 text-xs uppercase tracking-wider mb-0.5">{k}</p>
              <p className="text-slate-300">{v}</p>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
