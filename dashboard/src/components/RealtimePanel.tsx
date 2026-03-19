import { useEffect, useState } from 'react';
import { WS_URL, API_BASE } from '../lib/api';
import { formatDistanceToNow } from 'date-fns';
import { Bell, Wifi, WifiOff } from 'lucide-react';
import { cn } from '../lib/utils';

export function RealtimePanel() {
  const [messages, setMessages] = useState<any[]>([]);
  const [connected, setConnected] = useState(false);
  const [userId] = useState('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'); // Default seed user

  useEffect(() => {
    let ws: WebSocket;

    const connect = async () => {
      try {
        const res = await fetch(`${API_BASE}/auth/token`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ user_id: userId })
        });
        const { token } = await res.json();

        ws = new WebSocket(`${WS_URL}?token=${token}`);
        
        ws.onopen = () => setConnected(true);
        ws.onclose = () => setConnected(false);
        ws.onmessage = (e) => {
          const msg = JSON.parse(e.data);
          // Only add actual notifications, ignore pings
          if (msg.event !== 'ping' && msg.event !== 'pong' && msg.type !== 'system') {
             setMessages(prev => [msg, ...prev].slice(0, 50));
             
             // Optionally trigger a browser notification here
             if (Notification.permission === 'granted') {
               new Notification(msg.title || 'New Notification', { body: msg.message });
             }
          }
        };
      } catch (err) {
        console.error('WS Connect error:', err);
      }
    };

    connect();
    
    // Request permission for OS notifications
    if ('Notification' in window && Notification.permission === 'default') {
      Notification.requestPermission();
    }

    return () => {
      if (ws) ws.close();
    };
  }, [userId]);

  return (
    <div className="w-80 border-l border-slate-800 bg-dark-900/50 backdrop-blur-xl h-screen flex flex-col fixed right-0 top-0 z-40">
      <div className="p-4 border-b border-slate-800 flex justify-between items-center bg-slate-900/80">
        <div className="flex items-center gap-2">
          <Bell className="w-5 h-5 text-slate-300" />
          <h2 className="font-semibold text-slate-200">Live Feed</h2>
        </div>
        <div className={cn(
          "flex items-center gap-1.5 text-xs font-medium px-2 py-1 rounded-full border",
          connected ? "bg-emerald-500/10 text-emerald-400 border-emerald-500/20" : "bg-rose-500/10 text-rose-400 border-rose-500/20"
        )}>
          {connected ? <Wifi className="w-3 h-3" /> : <WifiOff className="w-3 h-3" />}
          {connected ? 'Live' : 'Offline'}
        </div>
      </div>

      <div className="flex-1 overflow-y-auto p-4 space-y-3">
        {messages.length === 0 ? (
          <div className="text-center text-slate-500 mt-10 text-sm">
            Waiting for real-time events...
          </div>
        ) : null}
        
        {messages.map((msg, i) => (
          <div key={i} className="bg-slate-800/60 border border-slate-700/50 p-3 rounded-lg shadow-sm animate-in fade-in slide-in-from-right-4">
            <div className="flex justify-between items-start mb-1">
              <span className="text-xs font-medium text-blue-400 uppercase tracking-wider">{msg.channel || 'websocket'}</span>
              <span className="text-xs text-slate-500">
                {msg.timestamp ? formatDistanceToNow(new Date(msg.timestamp), { addSuffix: true }) : 'just now'}
              </span>
            </div>
            <p className="text-sm font-medium text-slate-200 mb-1 leading-tight">{msg.title}</p>
            <p className="text-sm text-slate-400 line-clamp-2 leading-relaxed">{msg.message}</p>
          </div>
        ))}
      </div>
    </div>
  );
}
