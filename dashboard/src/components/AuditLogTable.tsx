import { formatDistanceToNow } from 'date-fns';
import { User, Activity, Pencil, Trash2, ToggleLeft, TestTube2, RotateCcw, Star, Link2 } from 'lucide-react';
import { type ProviderAuditLog } from '../services/provider.service';
import { cn } from '../lib/utils';

interface AuditLogTableProps {
  logs: ProviderAuditLog[];
  loading?: boolean;
}

const ACTION_CONFIG: Record<string, { icon: React.ReactNode; color: string; label: string }> = {
  created:              { icon: <Pencil className="w-3 h-3" />,    color: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20', label: 'Created' },
  updated:              { icon: <Pencil className="w-3 h-3" />,    color: 'text-blue-400 bg-blue-500/10 border-blue-500/20',         label: 'Updated' },
  deleted:              { icon: <Trash2 className="w-3 h-3" />,    color: 'text-rose-400 bg-rose-500/10 border-rose-500/20',         label: 'Deleted' },
  enabled:              { icon: <ToggleLeft className="w-3 h-3" />,color: 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20',label: 'Enabled' },
  disabled:             { icon: <ToggleLeft className="w-3 h-3" />,color: 'text-slate-400 bg-slate-700/50 border-slate-600/30',      label: 'Disabled' },
  tested:               { icon: <TestTube2 className="w-3 h-3" />, color: 'text-purple-400 bg-purple-500/10 border-purple-500/20',   label: 'Tested' },
  rotated:              { icon: <RotateCcw className="w-3 h-3" />, color: 'text-amber-400 bg-amber-500/10 border-amber-500/20',      label: 'Credentials Rotated' },
  set_default:          { icon: <Star className="w-3 h-3" />,      color: 'text-amber-400 bg-amber-500/10 border-amber-500/20',      label: 'Set as Default' },
  fallback_chain_updated:{ icon: <Link2 className="w-3 h-3" />,   color: 'text-cyan-400 bg-cyan-500/10 border-cyan-500/20',         label: 'Fallback Chain Updated' },
};

export function AuditLogTable({ logs, loading }: AuditLogTableProps) {
  if (loading) {
    return (
      <div className="space-y-2">
        {[...Array(5)].map((_, i) => (
          <div key={i} className="h-12 rounded-lg bg-slate-800/50 animate-pulse" />
        ))}
      </div>
    );
  }

  if (logs.length === 0) {
    return (
      <div className="text-center py-10 text-slate-500">
        <Activity className="w-8 h-8 mx-auto mb-2 opacity-30" />
        <p className="text-sm">No audit events recorded yet</p>
      </div>
    );
  }

  return (
    <div className="space-y-2">
      {logs.map(log => {
        const cfg = ACTION_CONFIG[log.action] || {
          icon: <Activity className="w-3 h-3" />,
          color: 'text-slate-400 bg-slate-700/50 border-slate-600/30',
          label: log.action,
        };

        return (
          <div
            key={log.id}
            className="flex items-start gap-3 p-3 rounded-xl bg-slate-800/30 border border-slate-700/30 hover:border-slate-600/50 transition-colors"
          >
            {/* Action badge */}
            <span className={cn('flex items-center gap-1 px-2 py-1 rounded-lg border text-xs font-medium shrink-0', cfg.color)}>
              {cfg.icon}
              {cfg.label}
            </span>

            {/* Details */}
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2">
                <User className="w-3 h-3 text-slate-500" />
                <span className="text-xs text-slate-300 font-medium">{log.changed_by}</span>
              </div>
              {log.diff && Object.keys(log.diff).length > 0 && (
                <p className="text-xs text-slate-600 mt-0.5 truncate">
                  {Object.keys(log.diff).join(', ')}
                </p>
              )}
            </div>

            {/* Timestamp */}
            <span className="text-xs text-slate-600 shrink-0 whitespace-nowrap">
              {formatDistanceToNow(new Date(log.created_at), { addSuffix: true })}
            </span>
          </div>
        );
      })}
    </div>
  );
}
