import { useEffect, useState, useCallback } from 'react';
import { formatDistanceToNow } from 'date-fns';
import {
  fetchNotifications, fetchNotificationDetail, retryNotification,
} from '../lib/api';
import type { StatSummary, Notification, NotificationDetail } from '../lib/api';
import { fetchStats } from '../lib/api';
import {
  Activity, Mail, MessageSquare, Bell, Zap, RefreshCw,
  Send, CheckCircle2, XCircle, ChevronRight, X,
} from 'lucide-react';
import { cn } from '../lib/utils';
import { StatusBadge } from '../components/StatusBadge';
import { Pagination } from '../components/Pagination';
import { useTenant } from '../contexts/TenantContext';
import { RealtimePanel } from '../components/RealtimePanel';

const STATUSES = ['all', 'pending', 'processing', 'sent', 'delivered', 'failed'];

export function DashboardHome() {
  const { currentTenant } = useTenant();
  const [stats, setStats] = useState<StatSummary | null>(null);
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const [statusFilter, setStatusFilter] = useState('all');
  const [detail, setDetail] = useState<NotificationDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const PAGE_SIZE = 10;

  const loadData = useCallback(async () => {
    if (!currentTenant) return;
    try {
      setLoading(true);
      const [s, n] = await Promise.all([
        fetchStats(), // Note: backend needs to scope by X-Tenant-ID header
        fetchNotifications(page, PAGE_SIZE),
      ]);
      setStats(s);
      
      const data = n.data || [];
      const filtered =
        statusFilter === 'all'
          ? data
          : data.filter((x) => x.status === statusFilter);
      setNotifications(filtered);
      setTotal(n.total);
      setTotalPages(n.total_pages);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  }, [page, statusFilter, currentTenant]);

  useEffect(() => {
    if (currentTenant) {
      loadData();
      const interval = setInterval(loadData, 10000);
      return () => clearInterval(interval);
    }
  }, [loadData, currentTenant]);

  const openDetail = async (n: Notification) => {
    setDetailLoading(true);
    try {
      const d = await fetchNotificationDetail(n.id);
      setDetail(d);
    } catch {
      // Fallback: show minimal
      setDetail({ notification: n, channels: [] });
    } finally {
      setDetailLoading(false);
    }
  };

  if (loading && !stats) return (
    <div className="flex items-center justify-center h-64 text-slate-400">
      <div className="text-center space-y-2">
        <div className="w-8 h-8 border-2 border-slate-600 border-t-blue-500 rounded-full animate-spin mx-auto" />
        <p>Loading metrics...</p>
      </div>
    </div>
  );

  if (!stats) return (
    <div className="flex items-center justify-center h-64">
      <div className="glass-card p-8 text-center space-y-3 max-w-sm">
        <p className="text-lg font-semibold text-slate-300">Unable to connect to API</p>
        <p className="text-sm text-slate-500">Make sure the admin API is running on port 8082.</p>
        <button onClick={loadData} className="mt-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-sm rounded-lg transition-colors">
          Retry
        </button>
      </div>
    </div>
  );

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">Overview</h1>
          <p className="text-slate-400 mt-1">Platform delivery metrics and performance</p>
        </div>
        <button onClick={loadData} className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400 flex items-center gap-2 text-sm">
          <RefreshCw className="w-4 h-4" /> Refresh
        </button>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard title="Total Sent" value={stats.total_sent} icon={<Send />} color="text-blue-500" />
        <StatCard title="Delivered" value={stats.total_delivered} icon={<CheckCircle2 />} color="text-emerald-500" />
        <StatCard title="Failed" value={stats.total_failed} icon={<XCircle />} color="text-rose-500" />
        <StatCard title="Delivery Rate" value={`${stats.delivery_rate.toFixed(1)}%`} icon={<Activity />} color="text-purple-500" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Channel Breakdown */}
        <div className="glass-card p-6 lg:col-span-1">
          <h2 className="text-lg font-semibold mb-4 text-slate-200">Volume by Channel</h2>
          <div className="space-y-4">
            <ChannelBar name="Email" icon={<Mail className="w-4 h-4" />} count={stats.by_channel['email'] || 0} total={stats.total_sent} color="bg-blue-500" />
            <ChannelBar name="SMS" icon={<MessageSquare className="w-4 h-4" />} count={stats.by_channel['sms'] || 0} total={stats.total_sent} color="bg-emerald-500" />
            <ChannelBar name="Push" icon={<Bell className="w-4 h-4" />} count={stats.by_channel['push'] || 0} total={stats.total_sent} color="bg-amber-500" />
            <ChannelBar name="WebSocket" icon={<Zap className="w-4 h-4" />} count={stats.by_channel['websocket'] || 0} total={stats.total_sent} color="bg-purple-500" />
          </div>
        </div>

        {/* Recent Activity */}
        <div className="glass-card p-0 lg:col-span-2 overflow-hidden flex flex-col">
          <div className="p-5 border-b border-slate-700/50 bg-slate-800/30 flex justify-between items-center">
            <h2 className="text-lg font-semibold text-slate-200">Recent Deliveries</h2>
            <select
              value={statusFilter}
              onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}
              className="bg-slate-800 border border-slate-700 text-slate-300 text-xs rounded-lg px-2 py-1.5 focus:outline-none focus:ring-1 focus:ring-blue-500/40 appearance-none"
            >
              {STATUSES.map((s) => (
                <option key={s} value={s}>{s.charAt(0).toUpperCase() + s.slice(1)}</option>
              ))}
            </select>
          </div>

          <div className="overflow-x-auto flex-1">
            {notifications.length === 0 ? (
              <div className="p-8 text-center text-slate-600 text-sm">
                No notifications{statusFilter !== 'all' ? ` with status "${statusFilter}"` : ''}.
              </div>
            ) : (
              <table className="w-full text-sm text-left">
                <thead className="bg-slate-800/50 text-slate-400 font-medium">
                  <tr>
                    <th className="px-5 py-3">Message</th>
                    <th className="px-5 py-3">Recipient</th>
                    <th className="px-5 py-3">Status</th>
                    <th className="px-5 py-3">Time</th>
                    <th className="px-5 py-3"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-700/30">
                  {notifications.map((n) => (
                    <tr key={n.id} className="hover:bg-slate-800/20 transition-colors group">
                      <td className="px-5 py-3.5">
                        <p className="text-slate-200 font-medium max-w-[180px] truncate">{n.title}</p>
                        <p className="text-xs text-slate-600 truncate max-w-[160px]">{n.message}</p>
                      </td>
                      <td className="px-5 py-3.5 text-slate-400 text-xs font-mono">
                        {n.user_email || n.user_phone || n.id.slice(0, 8) + '…'}
                      </td>
                      <td className="px-5 py-3.5">
                        <StatusBadge value={n.status} />
                      </td>
                      <td className="px-5 py-3.5 text-slate-500 whitespace-nowrap text-xs">
                        {formatDistanceToNow(new Date(n.created_at), { addSuffix: true })}
                      </td>
                      <td className="px-5 py-3.5 text-right">
                        <div className="flex items-center justify-end gap-2">
                          {n.status === 'failed' && (
                            <button
                              onClick={() => { retryNotification(n.id); loadData(); }}
                              className="text-xs text-blue-400 hover:text-blue-300"
                            >
                              Retry
                            </button>
                          )}
                          <button
                            onClick={() => openDetail(n)}
                            className="p-1 rounded hover:bg-slate-700 text-slate-600 hover:text-slate-300 transition-colors"
                          >
                            <ChevronRight className="w-3.5 h-3.5" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>

          <div className="px-5 py-3 border-t border-slate-700/30">
            <Pagination
              page={page}
              totalPages={totalPages}
              total={total}
              pageSize={PAGE_SIZE}
              onPageChange={(p) => setPage(p)}
            />
          </div>
        </div>
      </div>

      {/* Notification Detail Slide-over */}
      {(detail || detailLoading) && (
        <div className="fixed inset-0 z-50 flex justify-end">
          <div className="absolute inset-0 bg-black/40 backdrop-blur-sm" onClick={() => setDetail(null)} />
          <div className="relative w-full max-w-md bg-dark-900 border-l border-slate-700/60 shadow-2xl flex flex-col h-full overflow-hidden">
            <div className="px-5 py-4 border-b border-slate-700/50 flex justify-between items-center bg-slate-900/80">
              <h2 className="font-semibold text-slate-200">Notification Detail</h2>
              <button onClick={() => setDetail(null)} className="p-1.5 rounded-lg hover:bg-slate-700 text-slate-400">
                <X className="w-4 h-4" />
              </button>
            </div>

            {detailLoading && (
              <div className="flex-1 flex items-center justify-center">
                <div className="w-6 h-6 border-2 border-slate-600 border-t-blue-500 rounded-full animate-spin" />
              </div>
            )}

            {detail && !detailLoading && (
              <div className="flex-1 overflow-y-auto p-5 space-y-6">
                {/* Metadata */}
                <div className="space-y-3">
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Title</p>
                    <p className="text-slate-200 font-medium">{detail.notification.title}</p>
                  </div>
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Message</p>
                    <p className="text-slate-400 text-sm whitespace-pre-wrap">{detail.notification.message}</p>
                  </div>
                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Status</p>
                      <StatusBadge value={detail.notification.status} />
                    </div>
                    <div>
                      <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Priority</p>
                      <StatusBadge value={detail.notification.priority} />
                    </div>
                  </div>
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Notification ID</p>
                    <p className="text-xs font-mono text-slate-500">{detail.notification.id}</p>
                  </div>
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-1">Created</p>
                    <p className="text-xs text-slate-500">
                      {formatDistanceToNow(new Date(detail.notification.created_at), { addSuffix: true })}
                    </p>
                  </div>
                </div>

                {/* Channel deliveries */}
                {detail.channels.length > 0 && (
                  <div>
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider mb-3">Channel Deliveries</p>
                    <div className="space-y-2">
                      {detail.channels.map((ch) => (
                        <div
                          key={ch.id}
                          className="bg-slate-800/60 border border-slate-700/50 rounded-xl p-3 space-y-1.5"
                        >
                          <div className="flex items-center justify-between">
                            <span className="text-sm font-medium text-slate-300 capitalize">{ch.channel}</span>
                            <StatusBadge value={ch.status} />
                          </div>
                          {ch.provider && (
                            <p className="text-xs text-slate-500">Provider: {ch.provider}</p>
                          )}
                          <p className="text-xs text-slate-600">
                            Attempts: {ch.attempts}
                            {ch.sent_at && ` · Sent ${formatDistanceToNow(new Date(ch.sent_at), { addSuffix: true })}`}
                          </p>
                          {ch.last_error && (
                            <p className="text-xs text-rose-400 bg-rose-500/10 border border-rose-500/20 rounded-lg p-2 mt-1">
                              {ch.last_error}
                            </p>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      )}

      {/* Live Feed specifically for the Home Page */}
      <RealtimePanel />
    </div>
  );
}

function StatCard({ title, value, icon, color }: { title: string; value: string | number; icon: React.ReactNode; color: string }) {
  return (
    <div className="glass-card p-6 flex flex-col relative overflow-hidden group">
      <div className="flex justify-between items-start z-10">
        <p className="text-sm font-medium text-slate-400">{title}</p>
        <div className={cn('p-2 rounded-lg bg-slate-800/80 border border-slate-700/50', color)}>{icon}</div>
      </div>
      <p className="text-3xl font-bold text-white mt-4 z-10">{value}</p>
      <div className={cn('absolute -bottom-6 -right-6 w-24 h-24 rounded-full blur-2xl opacity-10 group-hover:opacity-20 transition-opacity', color.replace('text-', 'bg-'))} />
    </div>
  );
}

function ChannelBar({ name, icon, count, total, color }: { name: string; icon: React.ReactNode; count: number; total: number; color: string }) {
  const percent = total > 0 ? (count / total) * 100 : 0;
  return (
    <div className="space-y-2">
      <div className="flex justify-between text-sm">
        <div className="flex items-center gap-2 text-slate-300">
          <span className="text-slate-500">{icon}</span>
          {name}
        </div>
        <span className="text-slate-400">{count.toLocaleString()}</span>
      </div>
      <div className="h-2 w-full bg-slate-800 rounded-full overflow-hidden">
        <div className={cn('h-full rounded-full transition-all', color)} style={{ width: `${percent}%` }} />
      </div>
    </div>
  );
}
