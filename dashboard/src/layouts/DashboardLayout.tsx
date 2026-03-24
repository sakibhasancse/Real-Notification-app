import { useState } from 'react';
import { Outlet, Link, useLocation } from 'react-router-dom';
import {
  LayoutDashboard, Send, Settings, BookOpen, Users, Key,
  Menu, X, LogOut, ChevronDown, Plug,
} from 'lucide-react';
import { cn } from '../lib/utils';
import { useAuth } from '../contexts/AuthContext';
import { useTenant } from '../contexts/TenantContext';

export function DashboardLayout() {
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const location = useLocation();
  const { user, logout } = useAuth();
  const { currentTenant, tenants, setCurrentTenant } = useTenant();

  const adminLinks = [
    { to: '/', label: 'System Overview', icon: <LayoutDashboard className="w-5 h-5" /> },
    { to: '/tenants', label: 'Organizations', icon: <Users className="w-5 h-5" /> },
    { to: '/providers', label: 'Global Providers', icon: <Plug className="w-5 h-5" /> },
    { to: '/users', label: 'Global Users', icon: <Users className="w-5 h-5" /> },
    { to: '/system-status', label: 'System Status', icon: <Settings className="w-5 h-5" /> },
  ];

  const tenantLinks = [
    { to: '/', label: 'Overview', icon: <LayoutDashboard className="w-5 h-5" /> },
    { to: '/applications', label: 'Applications', icon: <Users className="w-5 h-5" /> },
    { to: '/templates', label: 'Templates', icon: <BookOpen className="w-5 h-5" /> },
    { to: '/apikeys', label: 'API Keys', icon: <Key className="w-5 h-5" /> },
    { to: '/providers', label: 'Providers', icon: <Plug className="w-5 h-5" /> },
    { to: '/send', label: 'Send Test', icon: <Send className="w-5 h-5" /> },
    { to: '/logs', label: 'Notification Logs', icon: <LayoutDashboard className="w-5 h-5" /> },
    { to: '/settings', label: 'Settings', icon: <Settings className="w-5 h-5" /> },
  ];

  const commonLinks = [
    { to: '/docs', label: 'Documentation', icon: <BookOpen className="w-5 h-5" /> },
  ];

  const isAdmin = user?.role === 'ADMIN';
  const sidebarLinks = isAdmin ? adminLinks : tenantLinks;

  const isActive = (to: string) =>
    to === '/' ? location.pathname === '/' : location.pathname.startsWith(to);

  const closeMobileMenu = () => setIsMobileMenuOpen(false);

  return (
    <div className="min-h-screen bg-dark-900 bg-[url('https://www.transparenttextures.com/patterns/cubes.png')] flex">
      {/* Mobile sidebar backdrop */}
      {isMobileMenuOpen && (
        <div 
          className="fixed inset-0 z-40 bg-black/50 lg:hidden" 
          onClick={closeMobileMenu}
        />
      )}

      {/* Sidebar - Hidden on mobile by default, shown when toggled */}
      <aside className={cn(
        "fixed inset-y-0 left-0 bg-dark-900 border-r border-slate-800 z-50 flex flex-col w-64 transform transition-transform duration-200 ease-in-out lg:translate-x-0",
        isMobileMenuOpen ? "translate-x-0" : "-translate-x-full"
      )}>
        <div className="h-16 flex items-center justify-between px-6 border-b border-slate-800">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center text-white font-bold text-sm shadow-lg shadow-blue-500/20">
              N
            </div>
            <span className="font-bold text-lg text-slate-200 tracking-tight">NotifySaaS</span>
          </div>
          <button 
            className="lg:hidden text-slate-400 hover:text-white"
            onClick={closeMobileMenu}
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <nav className="flex-1 px-4 py-6 space-y-1.5 overflow-y-auto">
          <div className="text-xs font-semibold text-slate-500 uppercase tracking-wider mb-4 px-2">
            {isAdmin ? 'System Admin' : 'Tenant Dashboard'}
          </div>

          {sidebarLinks.map((link) => (
            <Link
              key={link.to}
              to={link.to}
              onClick={closeMobileMenu}
              className={cn(
                'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all group',
                isActive(link.to)
                  ? 'bg-blue-500/10 text-blue-400'
                  : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50',
              )}
            >
              <span
                className={cn(
                  'transition-colors',
                  isActive(link.to) ? 'text-blue-500' : 'text-slate-500 group-hover:text-slate-400',
                )}
              >
                {link.icon}
              </span>
              {link.label}
            </Link>
          ))}

          <div className="text-xs font-semibold text-slate-500 uppercase tracking-wider mt-8 mb-4 px-2">Resources</div>

          {commonLinks.map((link) => (
            <Link
              key={link.to}
              to={link.to}
              onClick={closeMobileMenu}
              className={cn(
                'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all group',
                isActive(link.to)
                  ? 'bg-blue-500/10 text-blue-400'
                  : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50',
              )}
            >
              <span
                className={cn(
                  'transition-colors',
                  isActive(link.to) ? 'text-blue-500' : 'text-slate-500 group-hover:text-slate-400',
                )}
              >
                {link.icon}
              </span>
              {link.label}
            </Link>
          ))}
        </nav>

        <div className="p-4 border-t border-slate-800">
          <div className="flex items-center gap-3 px-3 py-2 text-sm text-slate-400">
            <div className="w-8 h-8 rounded-full bg-slate-800 border border-slate-700 font-medium flex items-center justify-center uppercase">
              {user?.firstName?.[0] || user?.email?.[0] || 'U'}
            </div>
            <div className="flex-1 min-w-0">
              <p className="font-medium text-slate-200 truncate">{user?.firstName} {user?.lastName}</p>
              <p className="text-xs truncate">{user?.email}</p>
            </div>
            <button 
              onClick={logout}
              className="p-1 hover:text-red-400 hover:bg-red-400/10 rounded"
              title="Logout"
            >
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content Area */}
      <div className="flex-1 flex flex-col min-h-screen lg:ml-64 w-full">
        {/* Header */}
        <header className="h-16 px-4 sm:px-6 lg:px-8 flex items-center justify-between border-b border-slate-800/50 bg-dark-900/80 backdrop-blur-sm sticky top-0 z-20">
          <div className="flex items-center gap-4">
            <button 
              className="lg:hidden text-slate-400 hover:text-white"
              onClick={() => setIsMobileMenuOpen(true)}
            >
              <Menu className="w-6 h-6" />
            </button>
            
            {/* Tenant Selector Dropdown (Simplified for now) */}
            <div className="relative group">
              <button className="flex items-center gap-2 text-sm font-medium text-slate-300 hover:text-white">
                {currentTenant?.name || 'Select Organization'}
                <ChevronDown className="w-4 h-4 text-slate-500" />
              </button>
              
              <div className="absolute left-0 top-full mt-2 w-48 rounded-md shadow-lg bg-slate-800 ring-1 ring-black ring-opacity-5 hidden group-hover:block transition-all">
                <div className="py-1" role="menu" aria-orientation="vertical" aria-labelledby="options-menu">
                  {tenants.map(tenant => (
                    <button
                      key={tenant.id}
                      onClick={() => setCurrentTenant(tenant)}
                      className={cn(
                        "block px-4 py-2 text-sm w-full text-left hover:bg-slate-700 hover:text-white",
                        currentTenant?.id === tenant.id ? "text-blue-400 font-medium" : "text-slate-300"
                      )}
                      role="menuitem"
                    >
                      {tenant.name}
                    </button>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </header>

        {/* Page Content */}
        <main className="flex-1 p-4 sm:p-6 lg:p-8 overflow-y-auto max-w-7xl mx-auto w-full">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
