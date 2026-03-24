import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';

import { AuthProvider } from './contexts/AuthContext';
import { TenantProvider } from './contexts/TenantContext';
import { ProtectedRoute } from './components/ProtectedRoute';

import { AuthLayout } from './layouts/AuthLayout';
import { Login } from './pages/auth/Login';
import { Signup } from './pages/auth/Signup';

import { DashboardLayout } from './layouts/DashboardLayout';
import { DashboardHome } from './pages/DashboardHome';
import { SendForm } from './pages/SendForm';
import { Templates } from './pages/Templates';
import { Accounts } from './pages/Accounts';
import { AdminTenants } from './pages/AdminTenants'; // New
import { ApiKeys } from './pages/ApiKeys';
import { Settings as SettingsPage } from './pages/Settings';
import { SystemStatus } from './pages/SystemStatus'; // New
import { NotificationLogs } from './pages/NotificationLogs'; // New
import { UserManagement } from './pages/UserManagement';
import { Documentation } from './pages/Documentation';
import { Providers } from './pages/Providers';
import { ProviderDetail } from './pages/ProviderDetail';

export default function App() {
  return (
    <AuthProvider>
      <TenantProvider>
        <BrowserRouter>
          <Routes>
            {/* Public Auth Routes */}
            <Route element={<AuthLayout />}>
              <Route path="/login" element={<Login />} />
              <Route path="/signup" element={<Signup />} />
            </Route>

            {/* Protected Dashboard Routes */}
            <Route element={<ProtectedRoute><DashboardLayout /></ProtectedRoute>}>
              <Route path="/" element={<DashboardHome />} />
              <Route path="/send" element={<SendForm />} />
              <Route path="/templates" element={<Templates />} />
              <Route path="/applications" element={<Accounts />} /> {/* For Tenants */}
              <Route path="/tenants" element={<AdminTenants />} />     {/* For Admins */}
              <Route path="/apikeys" element={<ApiKeys />} />
              <Route path="/settings" element={<SettingsPage />} />
              <Route path="/system-status" element={<SystemStatus />} />
              <Route path="/users" element={<UserManagement />} />
              <Route path="/docs" element={<Documentation />} />
              <Route path="/providers" element={<Providers />} />
              <Route path="/providers/:id" element={<ProviderDetail />} />
              <Route path="/logs" element={<NotificationLogs />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </TenantProvider>
    </AuthProvider>
  );
}
