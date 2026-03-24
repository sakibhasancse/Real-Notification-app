import { useEffect, useState, useCallback } from 'react';
import { 
  Building, Search, Plus, 
  Trash2, Edit2, Filter, 
  RefreshCw, TrendingUp, Activity
} from 'lucide-react';
import { ADMIN_API_BASE, createAccount } from '../lib/api';
import { formatDistanceToNow } from 'date-fns';
import { Modal } from '../components/Modal';

interface Account {
  id: string;
  name: string;
  email: string;
  plan: string;
  status: string;
  quota_per_day: number;
  created_at: string;
}

export function AdminTenants() {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  
  // Modal State
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingAccount, setEditingAccount] = useState<Account | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    plan: 'free',
    quota_per_day: 1000
  });
  const [isSubmitting, setIsSubmitting] = useState(false);

  const loadAccounts = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetch(`${ADMIN_API_BASE}/accounts`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      });
      if (res.ok) {
        const data = await res.json();
        setAccounts(data || []);
      }
    } catch (err) {
      console.error('Failed to load accounts', err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadAccounts();
  }, [loadAccounts]);

  const handleOpenModal = (acc: Account | null = null) => {
    if (acc) {
      setEditingAccount(acc);
      setFormData({
        name: acc.name,
        email: acc.email,
        plan: acc.plan,
        quota_per_day: acc.quota_per_day
      });
    } else {
      setEditingAccount(null);
      setFormData({
        name: '',
        email: '',
        plan: 'free',
        quota_per_day: 1000
      });
    }
    setIsModalOpen(true);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);
    try {
      if (editingAccount) {
        // Update logic (if API supports it)
        const res = await fetch(`${ADMIN_API_BASE}/accounts/${editingAccount.id}`, {
          method: 'PUT',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${localStorage.getItem('token')}`
          },
          body: JSON.stringify(formData)
        });
        if (!res.ok) throw new Error('Failed to update');
      } else {
        await createAccount(formData);
      }
      setIsModalOpen(false);
      loadAccounts();
    } catch (err) {
      alert('Error saving organization');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm('Are you sure? This will delete the organization and all its data.')) return;
    try {
      const res = await fetch(`${ADMIN_API_BASE}/accounts/${id}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      });
      if (res.ok) loadAccounts();
    } catch (err) {
      console.error(err);
    }
  };

  const filteredAccounts = accounts.filter(a => 
    a.name.toLowerCase().includes(searchTerm.toLowerCase()) || 
    a.email.toLowerCase().includes(searchTerm.toLowerCase())
  );

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-slate-400 bg-clip-text text-transparent">Organizations</h1>
          <p className="text-slate-400 mt-1">Manage tenant accounts and subscriptions</p>
        </div>
        <div className="flex gap-3">
          <button 
            onClick={loadAccounts}
            className="p-2 hover:bg-slate-800 rounded-lg transition-colors text-slate-400"
          >
            <RefreshCw className={`w-5 h-5 ${loading ? 'animate-spin' : ''}`} />
          </button>
          <button 
            onClick={() => handleOpenModal()}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded-lg font-medium transition-all shadow-lg shadow-blue-500/20"
          >
            <Plus className="w-4 h-4" />
            New Organization
          </button>
        </div>
      </div>

      {/* Stats Overview */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="glass-card p-4 flex items-center gap-4">
          <div className="w-12 h-12 rounded-xl bg-blue-500/10 flex items-center justify-center text-blue-400">
            <Building className="w-6 h-6" />
          </div>
          <div>
            <p className="text-sm text-slate-500 font-medium">Total Accounts</p>
            <p className="text-2xl font-bold text-white">{accounts.length}</p>
          </div>
        </div>
        <div className="glass-card p-4 flex items-center gap-4">
          <div className="w-12 h-12 rounded-xl bg-emerald-500/10 flex items-center justify-center text-emerald-400">
            <TrendingUp className="w-6 h-6" />
          </div>
          <div>
            <p className="text-sm text-slate-500 font-medium">Active Plans</p>
            <p className="text-2xl font-bold text-white">
              {accounts.filter(a => a.plan !== 'free').length}
            </p>
          </div>
        </div>
        <div className="glass-card p-4 flex items-center gap-4">
          <div className="w-12 h-12 rounded-xl bg-amber-500/10 flex items-center justify-center text-amber-400">
            <Activity className="w-6 h-6" />
          </div>
          <div>
            <p className="text-sm text-slate-500 font-medium">Total Quota</p>
            <p className="text-2xl font-bold text-white">
              {(accounts.reduce((acc, a) => acc + a.quota_per_day, 0) / 1000).toFixed(0)}k/day
            </p>
          </div>
        </div>
      </div>

      <div className="glass-card overflow-hidden flex flex-col">
        <div className="p-5 border-b border-slate-700/50 bg-slate-800/30 flex justify-between items-center">
          <div className="flex items-center gap-2">
            <Filter className="w-5 h-5 text-slate-400" />
            <h2 className="text-lg font-semibold text-slate-200">All Organizations</h2>
          </div>
          <div className="relative">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
            <input 
              type="text" 
              placeholder="Search by name or email..." 
              value={searchTerm}
              onChange={e => setSearchTerm(e.target.value)}
              className="pl-9 pr-4 py-2 bg-slate-800/50 border border-slate-700 rounded-lg text-sm focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500 transition-all text-slate-200 w-64"
            />
          </div>
        </div>

        <div className="overflow-x-auto">
          {loading && accounts.length === 0 ? (
            <div className="p-12 text-center text-slate-500">
              <div className="animate-spin w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full mx-auto mb-4"></div>
              Loading organizations...
            </div>
          ) : filteredAccounts.length === 0 ? (
            <div className="p-12 text-center text-slate-500">No organizations found.</div>
          ) : (
            <table className="w-full text-sm text-left">
              <thead className="bg-slate-800/50 text-slate-400 font-medium">
                <tr>
                  <th className="px-6 py-4">Organization</th>
                  <th className="px-6 py-4">Plan</th>
                  <th className="px-6 py-4">Status</th>
                  <th className="px-6 py-4">Daily Quota</th>
                  <th className="px-6 py-4">Created</th>
                  <th className="px-6 py-4 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-700/30">
                {filteredAccounts.map((a) => (
                  <tr key={a.id} className="hover:bg-slate-800/20 transition-colors group">
                    <td className="px-6 py-4">
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-slate-800 font-medium flex items-center justify-center text-blue-400 border border-slate-700">
                          {a.name?.[0]}
                        </div>
                        <div>
                          <p className="font-semibold text-slate-200">{a.name}</p>
                          <p className="text-xs text-slate-500">{a.email}</p>
                        </div>
                      </div>
                    </td>
                    <td className="px-6 py-4">
                      <span className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold border capitalize ${
                        a.plan === 'enterprise' 
                          ? 'bg-purple-500/10 text-purple-400 border-purple-500/20' 
                          : a.plan === 'pro'
                          ? 'bg-blue-500/10 text-blue-400 border-blue-500/20'
                          : 'bg-slate-500/10 text-slate-400 border-slate-500/20'
                      }`}>
                        {a.plan}
                      </span>
                    </td>
                    <td className="px-6 py-4">
                      <span className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold border ${
                        a.status === 'active' 
                          ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' 
                          : 'bg-rose-500/10 text-rose-400 border-rose-500/20'
                      }`}>
                        {a.status}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-slate-300 font-mono text-xs">
                       {a.quota_per_day.toLocaleString()}
                    </td>
                    <td className="px-6 py-4 text-slate-500 text-xs">
                       {a.created_at ? formatDistanceToNow(new Date(a.created_at), { addSuffix: true }) : 'N/A'}
                    </td>
                    <td className="px-6 py-4 text-right">
                      <div className="flex justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                        <button 
                          onClick={() => handleOpenModal(a)}
                          className="p-1.5 hover:bg-slate-700 rounded-md text-slate-400 hover:text-blue-400 transition-all"
                        >
                          <Edit2 className="w-4 h-4" />
                        </button>
                        <button 
                          onClick={() => handleDelete(a.id)}
                          className="p-1.5 hover:bg-slate-700 rounded-md text-slate-400 hover:text-rose-400 transition-all"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>

      {/* Organization Modal */}
      <Modal 
        open={isModalOpen} 
        onClose={() => setIsModalOpen(false)} 
        title={editingAccount ? 'Edit Organization' : 'New Organization'}
      >
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <label className="text-sm font-medium text-slate-300">Organization Name</label>
            <input 
              required
              value={formData.name}
              onChange={e => setFormData({...formData, name: e.target.value})}
              placeholder="Acme Corp"
              className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-3 py-2 text-sm text-slate-200 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div className="space-y-1.5">
            <label className="text-sm font-medium text-slate-300">Contact Email</label>
            <input 
              type="email"
              required
              value={formData.email}
              onChange={e => setFormData({...formData, email: e.target.value})}
              placeholder="admin@acme.com"
              className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-3 py-2 text-sm text-slate-200 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
             <div className="space-y-1.5">
                <label className="text-sm font-medium text-slate-300">Plan</label>
                <select 
                  value={formData.plan}
                  onChange={e => setFormData({...formData, plan: e.target.value})}
                  className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-3 py-2 text-sm text-slate-200 focus:outline-none focus:border-blue-500"
                >
                  <option value="free">Free</option>
                  <option value="pro">Pro</option>
                  <option value="enterprise">Enterprise</option>
                </select>
             </div>
             <div className="space-y-1.5">
                <label className="text-sm font-medium text-slate-300">Daily Quota</label>
                <input 
                  type="number"
                  required
                  value={formData.quota_per_day}
                  onChange={e => setFormData({...formData, quota_per_day: parseInt(e.target.value)})}
                  className="w-full bg-slate-900/50 border border-slate-700 rounded-lg px-3 py-2 text-sm text-slate-200 focus:outline-none focus:border-blue-500"
                />
             </div>
          </div>

          <div className="flex gap-3 pt-4">
            <button 
              type="button"
              onClick={() => setIsModalOpen(false)}
              className="flex-1 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg font-medium transition-all"
            >
              Cancel
            </button>
            <button 
              type="submit"
              disabled={isSubmitting}
              className="flex-1 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded-lg font-medium transition-all disabled:opacity-50 flex items-center justify-center gap-2"
            >
              {isSubmitting && <div className="w-4 h-4 border-2 border-white/30 border-t-white animate-spin rounded-full"></div>}
              {editingAccount ? 'Save Changes' : 'Create Organization'}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
