import { useState } from 'react';
import { GripVertical, ArrowUp, ArrowDown, Save, Loader2, CheckCircle2 } from 'lucide-react';
import { updateFallbackChain, type FallbackChainEntry } from '../services/provider.service';
import { cn } from '../lib/utils';

interface FallbackChainEditorProps {
  channel: string;
  chain: FallbackChainEntry[];
  onUpdated: (chain: FallbackChainEntry[]) => void;
}

export function FallbackChainEditor({ channel, chain: initialChain, onUpdated }: FallbackChainEditorProps) {
  const [items, setItems] = useState(initialChain);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);

  const move = (from: number, to: number) => {
    const next = [...items];
    const [item] = next.splice(from, 1);
    next.splice(to, 0, item);
    setItems(next);
    setSaved(false);
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      const result = await updateFallbackChain(channel, items.map(i => i.provider_id));
      onUpdated(result.chain);
      setItems(result.chain);
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    } catch {
      // silent
    } finally {
      setSaving(false);
    }
  };

  const LABELS = ['Primary', 'Secondary', 'Tertiary', 'Quaternary'];

  return (
    <div className="space-y-3">
      {items.length === 0 && (
        <p className="text-sm text-slate-500 py-4 text-center">No providers configured for this channel.</p>
      )}
      {items.map((entry, index) => (
        <div
          key={entry.provider_id}
          className={cn(
            'flex items-center gap-3 p-3 rounded-xl border transition-all',
            entry.is_enabled
              ? 'bg-slate-800/60 border-slate-700/50'
              : 'bg-slate-900/40 border-slate-800/40 opacity-60',
          )}
        >
          <GripVertical className="w-4 h-4 text-slate-600 shrink-0 cursor-grab" />

          <div className="flex flex-col gap-0.5 w-20 shrink-0">
            <span className={cn(
              'text-xs font-bold px-2 py-0.5 rounded-full text-center',
              index === 0 ? 'bg-blue-500/20 text-blue-400' :
              index === 1 ? 'bg-emerald-500/20 text-emerald-400' :
              index === 2 ? 'bg-amber-500/20 text-amber-400' :
              'bg-slate-700 text-slate-400'
            )}>
              {LABELS[index] || `#${index + 1}`}
            </span>
          </div>

          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-slate-200 truncate">{entry.provider_name}</p>
            <p className="text-xs text-slate-500 uppercase">{entry.provider_type}</p>
          </div>

          <div className={cn(
            'w-2 h-2 rounded-full shrink-0',
            entry.is_enabled ? 'bg-emerald-400' : 'bg-slate-600'
          )} />

          <div className="flex flex-col gap-1">
            <button
              onClick={() => index > 0 && move(index, index - 1)}
              disabled={index === 0}
              className="p-1 rounded hover:bg-slate-700 text-slate-500 hover:text-slate-300 disabled:opacity-30 disabled:cursor-not-allowed"
            >
              <ArrowUp className="w-3 h-3" />
            </button>
            <button
              onClick={() => index < items.length - 1 && move(index, index + 1)}
              disabled={index === items.length - 1}
              className="p-1 rounded hover:bg-slate-700 text-slate-500 hover:text-slate-300 disabled:opacity-30 disabled:cursor-not-allowed"
            >
              <ArrowDown className="w-3 h-3" />
            </button>
          </div>
        </div>
      ))}

      {items.length > 0 && (
        <button
          onClick={handleSave}
          disabled={saving}
          className={cn(
            'w-full py-2.5 rounded-xl text-sm font-medium flex items-center justify-center gap-2 transition-all',
            saved
              ? 'bg-emerald-500/20 border border-emerald-500/30 text-emerald-400'
              : 'bg-blue-600 hover:bg-blue-500 text-white'
          )}
        >
          {saving ? <Loader2 className="w-4 h-4 animate-spin" /> :
           saved ? <CheckCircle2 className="w-4 h-4" /> :
           <Save className="w-4 h-4" />}
          {saving ? 'Saving...' : saved ? 'Saved!' : 'Save Fallback Order'}
        </button>
      )}
    </div>
  );
}
