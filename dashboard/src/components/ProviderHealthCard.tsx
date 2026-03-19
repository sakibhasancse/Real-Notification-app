import { formatDistanceToNow } from 'date-fns';
import { CheckCircle2, XCircle, Clock, Activity } from 'lucide-react';
import { type ProviderHealthStatus } from '../services/provider.service';
import { cn } from '../lib/utils';

interface ProviderHealthCardProps {
  health?: ProviderHealthStatus | null;
  compact?: boolean;
}

export function ProviderHealthCard({ health, compact = false }: ProviderHealthCardProps) {
  if (!health) {
    return (
      <div className="flex items-center gap-2 text-xs text-slate-500">
        <div className="w-2 h-2 rounded-full bg-slate-600" />
        No health data
      </div>
    );
  }

  const totalCalls = health.success_count_24h + health.failure_count_24h;
  const successRate = totalCalls > 0
    ? Math.round((health.success_count_24h / totalCalls) * 100)
    : null;

  const statusConfig = {
    active: { dot: 'bg-emerald-400', text: 'text-emerald-400', label: 'Active' },
    error: { dot: 'bg-rose-400 animate-pulse', text: 'text-rose-400', label: 'Error' },
    unknown: { dot: 'bg-slate-500', text: 'text-slate-400', label: 'Unknown' },
  };

  const cfg = statusConfig[health.status as keyof typeof statusConfig] || statusConfig.unknown;

  if (compact) {
    return (
      <div className="flex items-center gap-2">
        <div className={cn('w-2 h-2 rounded-full shrink-0', cfg.dot)} />
        <span className={cn('text-xs font-medium', cfg.text)}>{cfg.label}</span>
        {successRate !== null && (
          <span className="text-xs text-slate-500 ml-1">{successRate}% (24h)</span>
        )}
      </div>
    );
  }

  return (
    <div className="rounded-xl bg-slate-800/50 border border-slate-700/40 p-4 space-y-4">
      {/* Status row */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <div className={cn('w-2.5 h-2.5 rounded-full', cfg.dot)} />
          <span className={cn('text-sm font-semibold', cfg.text)}>{cfg.label}</span>
        </div>
        {successRate !== null && (
          <span className="text-sm font-bold text-slate-200">{successRate}%</span>
        )}
      </div>

      {/* Success rate bar */}
      {totalCalls > 0 && (
        <div>
          <div className="flex justify-between text-xs text-slate-500 mb-1.5">
            <span className="flex items-center gap-1"><Activity className="w-3 h-3" /> 24h calls</span>
            <span>{totalCalls} total</span>
          </div>
          <div className="h-1.5 bg-slate-700 rounded-full overflow-hidden">
            <div
              className="h-full bg-emerald-500 rounded-full transition-all"
              style={{ width: `${successRate}%` }}
            />
          </div>
          <div className="flex justify-between text-xs mt-1">
            <span className="text-emerald-400">{health.success_count_24h} success</span>
            <span className="text-rose-400">{health.failure_count_24h} failed</span>
          </div>
        </div>
      )}

      {/* Last success/failure */}
      <div className="grid grid-cols-2 gap-3">
        <div className="space-y-1">
          <p className="text-xs text-slate-500 flex items-center gap-1">
            <CheckCircle2 className="w-3 h-3 text-emerald-500" /> Last success
          </p>
          <p className="text-xs text-slate-300">
            {health.last_success_at
              ? formatDistanceToNow(new Date(health.last_success_at), { addSuffix: true })
              : 'Never'}
          </p>
        </div>
        <div className="space-y-1">
          <p className="text-xs text-slate-500 flex items-center gap-1">
            <XCircle className="w-3 h-3 text-rose-500" /> Last failure
          </p>
          <p className="text-xs text-slate-300">
            {health.last_failure_at
              ? formatDistanceToNow(new Date(health.last_failure_at), { addSuffix: true })
              : 'Never'}
          </p>
        </div>
      </div>

      {/* Error message */}
      {health.last_error && (
        <div className="flex items-start gap-2 p-2.5 bg-rose-500/10 border border-rose-500/20 rounded-lg">
          <XCircle className="w-3.5 h-3.5 text-rose-400 shrink-0 mt-0.5" />
          <p className="text-xs text-rose-300 leading-relaxed">{health.last_error}</p>
        </div>
      )}

      {/* Last checked */}
      {health.updated_at && (
        <p className="text-xs text-slate-600 flex items-center gap-1">
          <Clock className="w-3 h-3" />
          Checked {formatDistanceToNow(new Date(health.updated_at), { addSuffix: true })}
        </p>
      )}
    </div>
  );
}
