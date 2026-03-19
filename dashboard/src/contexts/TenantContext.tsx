import React, { createContext, useContext, useState, useEffect } from 'react';
import { tenantService } from '../services/tenant.service';
import type { Tenant } from '../services/tenant.service';
import { useAuth } from './AuthContext';

interface TenantContextType {
  currentTenant: Tenant | null;
  tenants: Tenant[];
  isLoading: boolean;
  setCurrentTenant: (tenant: Tenant) => void;
  refreshTenants: () => Promise<void>;
}

const TenantContext = createContext<TenantContextType | undefined>(undefined);

export const TenantProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { isAuthenticated } = useAuth();
  const [currentTenant, setCurrentTenantState] = useState<Tenant | null>(null);
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [isLoading, setIsLoading] = useState(false);

  const fetchTenants = async () => {
    if (!isAuthenticated) return;
    
    setIsLoading(true);
    try {
      const data = await tenantService.getTenants();
      setTenants(data);
      
      const savedTenantId = localStorage.getItem('tenantId');
      if (data.length > 0) {
        const found = data.find(t => t.id === savedTenantId);
        if (found) {
          setCurrentTenantState(found);
        } else {
          setCurrentTenantState(data[0]);
          localStorage.setItem('tenantId', data[0].id);
        }
      }
    } catch (error) {
      console.error('Failed to load tenants', error);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchTenants();
  }, [isAuthenticated]);

  const setCurrentTenant = (tenant: Tenant) => {
    setCurrentTenantState(tenant);
    localStorage.setItem('tenantId', tenant.id);
  };

  return (
    <TenantContext.Provider value={{
      currentTenant,
      tenants,
      isLoading,
      setCurrentTenant,
      refreshTenants: fetchTenants
    }}>
      {children}
    </TenantContext.Provider>
  );
};

export const useTenant = () => {
  const context = useContext(TenantContext);
  if (context === undefined) {
    throw new Error('useTenant must be used within a TenantProvider');
  }
  return context;
};
