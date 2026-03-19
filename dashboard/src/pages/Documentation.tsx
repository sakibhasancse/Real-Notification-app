import { BookOpen, Code, Terminal, Zap, Bell, Shield, BarChart3, Globe, Check } from 'lucide-react';
import { useAuth } from '../contexts/AuthContext';
import { useTenant } from '../contexts/TenantContext';

export function Documentation() {
  const { user } = useAuth();
  const { currentTenant } = useTenant();

  const sections = [
    {
      title: 'Authentication',
      icon: <Shield className="w-6 h-6 text-emerald-400" />,
      content: 'All API requests must include your API Key in the `X-API-Key` header. You can manage your keys in the API Keys section.'
    },
    {
      title: 'Channels',
      icon: <Bell className="w-6 h-6 text-blue-400" />,
      content: 'We support Email, SMS, and Push notifications. Configure providers in Settings to enable each channel.'
    },
    {
      title: 'Templates',
      icon: <Code className="w-6 h-6 text-purple-400" />,
      content: 'Use Handlebars-style templates like `{{Name}}` to personalize messages dynamically across all channels.'
    },
    {
      title: 'Analytics',
      icon: <BarChart3 className="w-6 h-6 text-amber-400" />,
      content: 'Track delivery rates, open rates, and failures in real-time. Use the Overview dashboard for deep insights.'
    }
  ];

  return (
    <div className="space-y-12 max-w-5xl pb-20">
      <div className="relative">
        <div className="absolute -left-4 top-0 bottom-0 w-1 bg-gradient-to-b from-blue-500 to-transparent rounded-full shadow-[0_0_15px_rgba(59,130,246,0.5)]"></div>
        <h1 className="text-4xl font-extrabold tracking-tight text-white sm:text-5xl">
          Developer <span className="bg-gradient-to-r from-blue-400 to-emerald-400 bg-clip-text text-transparent">Documentation</span>
        </h1>
        <p className="mt-4 text-xl text-slate-400 max-w-3xl">
          Everything you need to integrate our lightning-fast notification infrastructure into your application.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {sections.map((s, i) => (
          <div key={i} className="glass-card p-6 border border-slate-700/50 hover:border-blue-500/30 transition-all hover:bg-slate-800/40 group">
            <div className="mb-4 group-hover:scale-110 transition-transform">{s.icon}</div>
            <h3 className="text-lg font-bold text-slate-100 mb-2">{s.title}</h3>
            <p className="text-sm text-slate-400 leading-relaxed">{s.content}</p>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2 space-y-8">
          <section className="glass-card p-8 space-y-6">
            <div className="flex items-center gap-3 border-b border-slate-700/50 pb-4">
              <Zap className="w-6 h-6 text-blue-400" />
              <h2 className="text-2xl font-bold text-slate-200">Quick Start: Send your first message</h2>
            </div>

            <div className="space-y-4">
              <p className="text-slate-300">
                The fastest way to send a notification is via our REST API. Below is an example using cURL. 
                Replace <code className="text-blue-400 font-mono">YOUR_API_KEY</code> with a key from your 
                <a href="/apikeys" className="text-blue-400 hover:underline mx-1">API Key Dashboard</a>.
              </p>
              
              <div className="bg-slate-900 rounded-xl p-5 border border-slate-700 shadow-inner overflow-hidden">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-xs font-bold text-slate-500 uppercase tracking-widest flex items-center gap-2">
                    <Terminal className="w-3 h-3" /> cURL Command
                  </span>
                  <div className="flex gap-1.5">
                    <div className="w-2.5 h-2.5 rounded-full bg-slate-700"></div>
                    <div className="w-2.5 h-2.5 rounded-full bg-slate-700"></div>
                    <div className="w-2.5 h-2.5 rounded-full bg-slate-700"></div>
                  </div>
                </div>
                <pre className="text-sm font-mono text-blue-100 overflow-x-auto whitespace-pre-wrap">
{`curl -X POST http://localhost:8085/api/v1/notifications \\
  -H "Content-Type: application/json" \\
  -H "X-API-Key: YOUR_API_KEY" \\
  -d '{
    "user_id": "user-123",
    "title": "Ahoy ${user?.firstName || 'Developer'}!",
    "message": "This is your first notification from ${currentTenant?.name || 'the system'}.",
    "priority": "high",
    "channels": ["email", "push"]
  }'`}
                </pre>
              </div>
            </div>
          </section>

          <section className="glass-card p-8 space-y-6">
            <div className="flex items-center gap-3 border-b border-slate-700/50 pb-4">
              <Globe className="w-6 h-6 text-emerald-400" />
              <h2 className="text-2xl font-bold text-slate-200">Real-time Feed Integration</h2>
            </div>
            <p className="text-slate-300">
              Want to show notifications inside your own UI? Connect to our WebSocket gateway to receive 
              incoming notifications instantly for the current user.
            </p>
            <div className="bg-slate-900 rounded-xl p-5 border border-slate-700 shadow-inner">
               <pre className="text-sm font-mono text-emerald-100 overflow-x-auto">
{`const socket = new WebSocket('ws://localhost:8081/ws/${currentTenant?.id || 'tenant-id'}/user-123');

socket.onmessage = (event) => {
  const notification = JSON.parse(event.data);
  console.log('New notification:', notification.title);
};`}
               </pre>
            </div>
          </section>
        </div>

        <div className="space-y-6">
          <div className="p-6 bg-gradient-to-br from-blue-600/20 to-purple-600/20 border border-blue-500/20 rounded-2xl">
            <h4 className="text-lg font-bold text-white mb-3">API Limits</h4>
            <ul className="space-y-3 text-sm text-slate-400">
              <li className="flex items-start gap-2">
                <Check className="w-4 h-4 text-blue-500 shrink-0 mt-0.5" />
                <span><strong className="text-slate-200">Free Plan:</strong> 1,000 requests/day</span>
              </li>
              <li className="flex items-start gap-2">
                <Check className="w-4 h-4 text-blue-500 shrink-0 mt-0.5" />
                <span><strong className="text-slate-200">Bulk Sends:</strong> Up to 50 recipients per call</span>
              </li>
              <li className="flex items-start gap-2">
                <Check className="w-4 h-4 text-blue-500 shrink-0 mt-0.5" />
                <span><strong className="text-slate-200">Rate Limit:</strong> 10 requests per second</span>
              </li>
            </ul>
          </div>

          <div className="p-6 glass-card space-y-4">
            <h4 className="text-lg font-bold text-white">Need Help?</h4>
            <p className="text-sm text-slate-400">
              Our engineering team is available 24/7 to help you with your integration.
            </p>
            <button className="w-full py-2 bg-slate-700 hover:bg-slate-600 text-white rounded-lg text-sm font-medium transition-colors">
              Contact Support
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
