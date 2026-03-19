import { cn } from '../lib/utils';

const STATUS_STYLES: Record<string, string> = {
  delivered: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  sent: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  pending: 'bg-amber-500/10 text-amber-400 border-amber-500/20',
  processing: 'bg-blue-500/10 text-blue-400 border-blue-500/20',
  failed: 'bg-rose-500/10 text-rose-400 border-rose-500/20',
  scheduled: 'bg-purple-500/10 text-purple-400 border-purple-500/20',
  active: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
  inactive: 'bg-slate-700/50 text-slate-400 border-slate-600/30',
  revoked: 'bg-rose-500/10 text-rose-400 border-rose-500/20',
  free: 'bg-slate-700/50 text-slate-300 border-slate-600/30',
  pro: 'bg-blue-500/10 text-blue-400 border-blue-500/20',
  enterprise: 'bg-purple-500/10 text-purple-400 border-purple-500/20',
  low: 'bg-slate-700/40 text-slate-400 border-slate-600/30',
  normal: 'bg-blue-500/10 text-blue-400 border-blue-500/20',
  high: 'bg-amber-500/10 text-amber-400 border-amber-500/20',
  critical: 'bg-rose-500/10 text-rose-400 border-rose-500/20',
};

export function StatusBadge({
  value,
  className,
}: {
  value: string;
  className?: string;
}) {
  const styles =
    STATUS_STYLES[value?.toLowerCase()] ??
    'bg-slate-700/40 text-slate-400 border-slate-600/30';

  return (
    <span
      className={cn(
        'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border capitalize',
        styles,
        className,
      )}
    >
      {value}
    </span>
  );
}
