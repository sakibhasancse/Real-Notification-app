import React, { useState, useEffect } from 'react';
import { 
  Bell, Settings, Shield, Zap, 
  Wifi, WifiOff, MessageSquare, Mail,
  History, User, Smartphone, Send
} from 'lucide-react';

const API_BASE = 'http://localhost:8085/api/v1';
const WS_URL = 'ws://localhost:8081/ws';

export default function App() {
  const [userId, setUserId] = useState('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11');
  const [connected, setConnected] = useState(false);
  const [notifications, setNotifications] = useState<any[]>([]);
  const [inAppMessages, setInAppMessages] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let ws: WebSocket;

    const connect = async () => {
      if (!userId) return;
      try {
        setLoading(true);
        // 1. Get token
        const res = await fetch(`${API_BASE}/auth/token`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ user_id: userId })
        });
        if (!res.ok) throw new Error('Failed to get token');
        const { token } = await res.json();

        // 2. Connect WebSocket
        ws = new WebSocket(`${WS_URL}?token=${token}`);
        
        ws.onopen = () => {
          setConnected(true);
          setLoading(false);
        };
        ws.onclose = () => setConnected(false);
        ws.onerror = () => {
          setLoading(false);
          setConnected(false);
        };

        ws.onmessage = (e) => {
          const msg = JSON.parse(e.data);
          if (msg.event === 'ping') return;
          
          setNotifications(prev => [msg, ...prev].slice(0, 50));
          
          // Native browser notification
          if (Notification.permission === 'granted') {
             new Notification(msg.title || 'New Notification', { body: msg.message });
          }
        };

        // 3. Initial load of In-App messages
        loadInApp(token);

      } catch (err) {
        console.error('Connection error:', err);
        setLoading(false);
      }
    };

    const loadInApp = async (token: string) => {
       try {
         const res = await fetch(`${API_BASE}/inapp/messages`, {
           headers: {
             'Authorization': `Bearer ${token}`
           }
         });
         if (res.ok) {
           const { data } = await res.json();
           setInAppMessages(data || []);
         }
       } catch (err) {
          console.error('Failed to load in-app messages', err);
       }
    };

    connect();

    if ('Notification' in window && Notification.permission === 'default') {
      Notification.requestPermission();
    }

    return () => {
      if (ws) ws.close();
    };
  }, [userId]);

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans selection:bg-blue-500/30">
      {/* Background decoration */}
      <div className="fixed inset-0 overflow-hidden pointer-events-none">
        <div className="absolute top-0 right-0 w-[500px] h-[500px] bg-blue-600/10 blur-[120px] rounded-full -translate-y-1/2 translate-x-1/2" />
        <div className="absolute bottom-0 left-0 w-[500px] h-[500px] bg-purple-600/10 blur-[120px] rounded-full translate-y-1/2 -translate-x-1/2" />
      </div>

      <div className="relative z-10 max-w-5xl mx-auto px-6 py-12">
        {/* Header */}
        <header className="flex flex-col md:flex-row md:items-center justify-between gap-6 mb-12">
          <div className="flex items-center gap-4">
            <div className="w-12 h-12 rounded-2xl bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center shadow-lg shadow-blue-500/20">
              <Smartphone className="w-7 h-7 text-white" />
            </div>
            <div>
              <h1 className="text-2xl font-bold tracking-tight text-white">Demo App</h1>
              <p className="text-slate-500 text-sm font-medium">Testing End-User Notification Experience</p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-3">
             <div className="flex items-center gap-2 px-3 py-1.5 bg-slate-900/80 border border-slate-800 rounded-lg">
                <User className="w-4 h-4 text-slate-500" />
                <span className="text-xs font-mono text-slate-400">{userId.slice(0, 8)}...</span>
             </div>
             
             <div className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg border text-xs font-semibold shadow-sm transition-all ${
               connected 
                 ? "bg-emerald-500/10 text-emerald-400 border-emerald-500/20" 
                 : "bg-rose-500/10 text-rose-400 border-rose-500/20"
             }`}>
               {connected ? <Wifi className="w-3.5 h-3.5" /> : <WifiOff className="w-3.5 h-3.5" />}
               {connected ? 'Live Sync Active' : 'Offline'}
             </div>
          </div>
        </header>

        <main className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Left Column - Subscription info & In-App Messages */}
          <div className="lg:col-span-1 space-y-6">
             <section className="bg-slate-900/40 border border-slate-800 rounded-2xl p-6 backdrop-blur-sm">
                <div className="flex items-center gap-2 mb-4">
                   <Settings className="w-5 h-5 text-blue-400" />
                   <h2 className="font-semibold text-slate-200">Device Settings</h2>
                </div>
                <div className="space-y-4">
                   <div className="space-y-1.5">
                      <label className="text-xs font-medium text-slate-500 uppercase tracking-widest">Target User ID</label>
                      <input 
                        type="text" 
                        value={userId}
                        onChange={(e) => setUserId(e.target.value)}
                        className="w-full bg-slate-950 border border-slate-800 rounded-xl px-4 py-2.5 text-sm font-mono text-blue-400 focus:outline-none focus:border-blue-500/50 transition-colors shadow-inner"
                        placeholder="a0eebc99-..."
                      />
                   </div>
                   <p className="text-xs text-slate-500 leading-relaxed italic">
                      Sending a notification from the Admin Panel to this User ID will trigger events here.
                   </p>
                </div>
             </section>

             <section className="bg-slate-900/40 border border-slate-800 rounded-2xl p-0 backdrop-blur-sm overflow-hidden flex flex-col min-h-[400px]">
                <div className="p-4 border-b border-slate-800 bg-slate-900/20 flex justify-between items-center">
                   <div className="flex items-center gap-2">
                      <Shield className="w-5 h-5 text-indigo-400" />
                      <h2 className="font-semibold text-slate-200">In-App Inbox</h2>
                   </div>
                   <span className="bg-indigo-500/10 text-indigo-400 text-[10px] font-bold px-2 py-0.5 rounded-full uppercase border border-indigo-500/20 tracking-tighter">
                      {inAppMessages.length} Messages
                   </span>
                </div>
                
                <div className="flex-1 overflow-y-auto p-4 space-y-3">
                   {inAppMessages.length === 0 ? (
                      <div className="h-full flex flex-col items-center justify-center text-slate-600 gap-2 opacity-50">
                         <History className="w-10 h-10 stroke-[1.5]" />
                         <p className="text-sm">Inbox empty</p>
                      </div>
                   ) : (
                      inAppMessages.map((msg, i) => (
                         <div key={msg.id || i} className="p-3.5 bg-slate-800/30 border border-slate-700/30 rounded-xl hover:bg-slate-800/50 transition-all cursor-default group shadow-sm">
                            <div className="flex justify-between items-start mb-1.5">
                               <p className="text-sm font-bold text-slate-200 group-hover:text-white transition-colors leading-tight">{msg.title}</p>
                               {!msg.is_read && <div className="w-2 h-2 rounded-full bg-blue-500 ring-4 ring-blue-500/10" />}
                            </div>
                            <p className="text-xs text-slate-400 line-clamp-2 leading-relaxed mb-3">{msg.message}</p>
                            <span className="text-[10px] text-slate-500 font-medium">just now</span>
                         </div>
                      ))
                   )}
                </div>
             </section>
          </div>

          {/* Right Column - Real-time Logs */}
          <div className="lg:col-span-2">
             <section className="bg-slate-900/40 border border-slate-800 rounded-3xl p-0 backdrop-blur-sm overflow-hidden shadow-2xl flex flex-col h-[700px]">
                <div className="p-6 border-b border-slate-800 bg-slate-900/20 flex justify-between items-center">
                   <div className="flex items-center gap-3">
                      <Zap className="w-6 h-6 text-amber-500 fill-amber-500/10" />
                      <div>
                        <h2 className="font-bold text-lg text-white">Live Event Monitor</h2>
                        <p className="text-xs text-slate-500 font-medium">Active WebSocket stream</p>
                      </div>
                   </div>
                   <button 
                    onClick={() => setNotifications([])}
                    className="text-xs font-semibold text-slate-500 hover:text-slate-300 transition-colors uppercase tracking-widest px-3 py-1 hover:bg-slate-800 rounded-lg"
                   >
                     Clear Logs
                   </button>
                </div>

                <div className="flex-1 overflow-y-auto p-6 space-y-4">
                   {notifications.length === 0 ? (
                      <div className="h-full flex flex-col items-center justify-center text-slate-600 space-y-4">
                         <div className="flex gap-2">
                            <div className="w-2 h-2 rounded-full bg-blue-500/40 animate-bounce [animation-delay:-0.3s]" />
                            <div className="w-2 h-2 rounded-full bg-blue-500/40 animate-bounce [animation-delay:-0.15s]" />
                            <div className="w-2 h-2 rounded-full bg-blue-500/40 animate-bounce" />
                         </div>
                         <p className="text-sm font-medium tracking-wide">Awaiting your first notification...</p>
                         <p className="text-xs text-slate-700 max-w-[200px] text-center leading-relaxed">
                            Try sending a test message from the Admin Panel to User ID: <span className="text-blue-500/60 font-mono">{userId.slice(0,8)}</span>
                         </p>
                      </div>
                   ) : (
                      notifications.map((notif, i) => (
                         <div key={i} className="flex gap-4 animate-in slide-in-from-bottom-2 duration-300">
                            <div className="flex flex-col items-center">
                               <div className="w-10 h-10 rounded-xl bg-slate-800 border border-slate-700 flex items-center justify-center shrink-0 shadow-sm">
                                  {notif.channel === 'email' ? <Mail className="w-5 h-5 text-blue-400" /> : 
                                   notif.channel === 'sms' ? <MessageSquare className="w-5 h-5 text-emerald-400" /> :
                                   notif.channel === 'push' ? <Smartphone className="w-5 h-5 text-purple-400" /> :
                                   <Bell className="w-5 h-5 text-blue-400" />}
                               </div>
                               <div className="w-px flex-1 bg-slate-800 my-2" />
                            </div>
                            <div className="flex-1 pb-6">
                               <div className="flex justify-between items-start mb-1">
                                  <div className="flex items-center gap-2">
                                     <span className="text-[10px] font-bold uppercase tracking-widest text-slate-500">{notif.channel || 'WS Event'}</span>
                                     <span className="w-1 h-1 rounded-full bg-slate-700" />
                                     <span className="text-[10px] font-mono text-slate-500">{new Date().toLocaleTimeString()}</span>
                                  </div>
                               </div>
                               <div className="bg-slate-800/40 border border-slate-700/40 p-5 rounded-2xl shadow-sm hover:border-slate-700 transition-colors">
                                  <h3 className="font-bold text-slate-100 mb-1.5">{notif.title}</h3>
                                  <p className="text-sm text-slate-400 leading-relaxed">{notif.message}</p>
                                  {notif.id && (
                                     <div className="mt-4 pt-4 border-t border-slate-700/50 flex items-center justify-between">
                                        <div className="flex items-center gap-1.5 px-2 py-0.5 bg-slate-900 rounded-full border border-slate-800">
                                           <span className="text-[8px] font-bold text-slate-600 uppercase tracking-tighter">ID</span>
                                           <span className="text-[10px] font-mono text-slate-500">{notif.id.slice(0, 12)}...</span>
                                        </div>
                                        <div className="flex items-center gap-1.5">
                                           <span className="text-[10px] font-semibold text-emerald-500/80">RECEIVED</span>
                                           <div className="w-1.5 h-1.5 rounded-full bg-emerald-500 shadow-[0_0_8px_rgba(16,185,129,0.5)]" />
                                        </div>
                                     </div>
                                  )}
                               </div>
                            </div>
                         </div>
                      ))
                   )}
                </div>
             </section>
          </div>
        </main>

        <footer className="mt-16 pt-8 border-t border-slate-900 text-center">
           <div className="flex items-center justify-center gap-2 text-slate-600 text-sm font-medium">
              <span>NotifySaaS SDK</span>
              <span className="w-1 h-1 rounded-full bg-slate-800" />
              <span>Version 1.2.4 (Beta)</span>
           </div>
        </footer>
      </div>
    </div>
  );
}
