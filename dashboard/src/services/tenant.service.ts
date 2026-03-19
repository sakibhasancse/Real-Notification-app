import { listAccounts, getAccount as apiGetAccount } from '../lib/api';

export interface Tenant {
  id: string;
  name: string;
  status: 'active' | 'suspended' | 'pending';
  plan: 'free' | 'pro' | 'enterprise';
  createdAt: string;
}

export const tenantService = {
  getTenants: async (): Promise<Tenant[]> => {
    try {
      const accounts = await listAccounts();
      return accounts.map(a => ({
        id: a.id,
        name: a.name,
        status: a.status as any,
        plan: a.plan as any,
        createdAt: a.created_at || new Date().toISOString()
      }));
    } catch (e) {
      console.error('Failed to parse tenants:', e);
      return [];
    }
  },
  
  getTenant: async (id: string): Promise<Tenant> => {
    const a = await apiGetAccount(id);
    return {
      id: a.id,
      name: a.name,
      status: a.status as any,
      plan: a.plan as any,
      createdAt: a.created_at || new Date().toISOString()
    };
  }
};
