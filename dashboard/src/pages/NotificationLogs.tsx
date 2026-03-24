import { useEffect, useState, useCallback } from 'react';
import { 
  Search, Filter, RefreshCw, ChevronRight, 
  X, Calendar
} from 'lucide-react';
import { formatDistanceToNow } from 'date-fns';
import { fetchNotifications, fetchNotificationDetail, retryNotification } from '../lib/api';
import type { Notification, NotificationDetail } from '../lib/api';
import { StatusBadge } from '../components/StatusBadge';
import { Pagination } from '../components/Pagination';

const STATUSES = ['all', 'pending', 'processing', 'sent', 'delivered', 'failed'];
const CHANNELS = ['all', 'email', 'sms', 'push', 'websocket'];

export function NotificationLogs() {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const [statusFilter, setStatusFilter] = useState('all');
  const [channelFilter, setChannelFilter] = useState('all');
  const [searchTerm, setSearchTerm] = useState('');
  const [detail, setDetail] = useState<NotificationDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const PAGE_SIZE = 15;

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      // Note: Backend might need to support filtering by channel/status/search in this call
      // For now we use the existing fetchNotifications which supports pagination
      const data = await fetchNotifications(page, PAGE_SIZE);
      
      let filtered = data.data || [];
      if (statusFilter !== 'all') {
        filtered = filtered.filter(n => n.status === statusFilter);
      }
      // Note: If channel info is in Notification object, we filter here. 
      // If not, we might need a more advanced API endpoint.
      
      setNotifications(filtered);
      setTotal(data.total);
      setTotalPages(data.total_pages);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  }, [page, statusFilter, channelFilter]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const openDetail = async (n: Notification) => {
    setDetailLoading(true);
    try {
      const d = await fetchNotificationDetail(n.id);
      setDetail(d);
    } catch {
      setDetail({ notification: n, channels: [] });
    } finally {
      setDetailLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">Notification Logs</h1>
          <p className="text-slate-400 mt-1">Audit trail of all delivery attempts across all channels</p>
        </div>
        <button 
          onClick={loadData}
          className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400 flex items-center gap-2 text-sm"
        >
          <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
          Refresh
        </button>
      </div>

      {/* Filters */}
      <div className="glass-card p-4 flex flex-wrap gap-4 items-center">
        <div className="flex-1 min-w-[240px] relative">
          <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
          <input 
            type="text" 
            placeholder="Search by title, recipient or ID..." 
            value={searchTerm}
            onChange={e => setSearchTerm(e.target.value)}
            className="w-full pl-9 pr-4 py-2 bg-slate-900/50 border border-slate-700 rounded-xl text-sm focus:outline-none focus:border-blue-500 transition-all text-slate-200"
          />
        </div>
        
        <div className="flex items-center gap-2">
          <Filter className="w-4 h-4 text-slate-500" />
          <select 
            value={statusFilter}
            onChange={e => setStatusFilter(e.target.value)}
            className="bg-slate-900/50 border border-slate-700 text-slate-300 text-xs rounded-lg px-3 py-2 focus:outline-none focus:ring-1 focus:ring-blue-500/40"
          >
            {STATUSES.map(s => <option key={s} value={s}>Status: {s.charAt(0).toUpperCase() + s.slice(1)}</option>)}
          </select>
          
          <select 
            value={channelFilter}
            onChange={e => setChannelFilter(e.target.value)}
            className="bg-slate-900/50 border border-slate-700 text-slate-300 text-xs rounded-lg px-3 py-2 focus:outline-none focus:ring-1 focus:ring-blue-500/40"
          >
            {CHANNELS.map(c => <option key={c} value={c}>Channel: {c.charAt(0).toUpperCase() + c.slice(1)}</option>)}
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="glass-card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-800/50 text-slate-400 font-medium border-b border-slate-700/50">
              <tr>
                <th className="px-6 py-4">Title & Message</th>
                <th className="px-6 py-4">Recipient</th>
                <th className="px-6 py-4">Status</th>
                <th className="px-6 py-4">Time</th>
                <th className="px-6 py-4 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-700/30">
              {loading && notifications.length === 0 ? (
                <tr>
                   <td colSpan={5} className="px-6 py-12 text-center text-slate-500">
                      <div className="animate-spin w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full mx-auto mb-4"></div>
                      Loading logs...
                   </td>
                </tr>
              ) : notifications.length === 0 ? (
                <tr>
                   <td colSpan={5} className="px-6 py-12 text-center text-slate-500">No logs found matching your filters.</td>
                </tr>
              ) : (
                notifications.map((n) => (
                  <tr key={n.id} className="hover:bg-slate-800/20 transition-colors group">
                    <td className="px-6 py-4">
                      <p className="font-semibold text-slate-200">{n.title}</p>
                      <p className="text-xs text-slate-500 truncate max-w-sm">{n.message}</p>
                    </td>
                    <td className="px-6 py-4 text-slate-400 text-xs font-mono">
                      {n.user_email || n.user_phone || "System User"}
                    </td>
                    <td className="px-6 py-4">
                      <StatusBadge value={n.status} />
                    </td>
                    <td className="px-6 py-4 text-slate-500 text-xs whitespace-nowrap">
                       <div className="flex items-center gap-1.5">
                          <Calendar className="w-3 h-3" />
                          {formatDistanceToNow(new Date(n.created_at), { addSuffix: true })}
                       </div>
                    </td>
                    <td className="px-6 py-4 text-right">
                       <button 
                        onClick={() => openDetail(n)}
                        className="p-1.5 hover:bg-slate-700 rounded-md text-slate-400 hover:text-white transition-all shadow-sm"
                       >
                          <ChevronRight className="w-4 h-4" />
                       </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <div className="p-4 border-t border-slate-700/30">
          <Pagination 
            page={page} 
            totalPages={totalPages} 
            total={total} 
            pageSize={PAGE_SIZE} 
            onPageChange={setPage} 
          />
        </div>
      </div>

      {/* Detail slide-over (same as Home but used here too) */}
      {(detail || detailLoading) && (
        <div className="fixed inset-0 z-50 flex justify-end">
          <div className="absolute inset-0 bg-black/40 backdrop-blur-sm" onClick={() => setDetail(null)} />
          <div className="relative w-full max-w-md bg-dark-900 border-l border-slate-700/60 shadow-2xl flex flex-col h-full">
            <div className="px-5 py-4 border-b border-slate-700/50 flex justify-between items-center bg-slate-900/80">
              <h2 className="font-semibold text-slate-200">Notification Detail</h2>
              <button onClick={() => setDetail(null)} className="p-1.5 rounded-lg hover:bg-slate-700 text-slate-400">
                <X className="w-4 h-4" />
              </button>
            </div>
            
            <div className="flex-1 overflow-y-auto p-6 space-y-6">
               {detailLoading ? (
                  <div className="h-full flex items-center justify-center">
                     <div className="animate-spin w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full"></div>
                  </div>
               ) : detail && (
                  <>
                    <div className="space-y-4">
                      <LogDetailItem label="Status" value={<StatusBadge value={detail.notification.status} />} />
                      <LogDetailItem label="Recipient" value={detail.notification.user_email || detail.notification.user_phone || "N/A"} isMono />
                      <LogDetailItem label="Title" value={detail.notification.title} />
                      <LogDetailItem label="Message" value={detail.notification.message} />
                      <LogDetailItem label="Log ID" value={detail.notification.id} isMono />
                      <LogDetailItem label="Created" value={new Date(detail.notification.created_at).toLocaleString()} />
                    </div>

                    <div className="space-y-3">
                       <h3 className="text-xs font-bold text-slate-500 uppercase tracking-widest">Delivery Channels</h3>
                       {detail.channels.map(ch => (
                          <div key={ch.id} className="p-3 bg-slate-800/40 border border-slate-700/50 rounded-xl space-y-2">
                             <div className="flex justify-between items-center">
                                <span className="text-sm font-semibold text-slate-200 capitalize">{ch.channel}</span>
                                <StatusBadge value={ch.status} />
                             </div>
                             <p className="text-xs text-slate-500">Provider: {ch.provider || 'system'}</p>
                             {ch.last_error && <p className="text-xs text-rose-400 font-mono mt-1">{ch.last_error}</p>}
                          </div>
                       ))}
                    </div>

                    {detail.notification.status === 'failed' && (
                       <button 
                        onClick={() => retryNotification(detail.notification.id)}
                        className="w-full py-3 bg-blue-600 hover:bg-blue-500 text-white rounded-xl font-bold transition-all shadow-lg shadow-blue-500/20 flex items-center justify-center gap-2"
                       >
                          <RefreshCw className="w-4 h-4" />
                          Retry Delivery
                       </button>
                    )}
                  </>
               )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function LogDetailItem({ label, value, isMono = false }: { label: string; value: any; isMono?: boolean }) {
  return (
    <div className="space-y-1">
      <p className="text-[10px] font-bold text-slate-500 uppercase tracking-widest">{label}</p>
      <div className={`text-sm text-slate-200 ${isMono ? 'font-mono bg-slate-800/50 px-2 py-1 rounded inline-block' : ''}`}>
        {value}
      </div>
    </div>
  );
}
