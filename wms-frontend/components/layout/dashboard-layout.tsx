'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect } from 'react';
import {
  LayoutDashboard,
  Boxes,
  Package,
  MapPin,
  ArrowLeftRight,
  Activity,
  LogOut,
} from 'lucide-react';
import { useAuth } from '@/lib/auth';
import { cn } from '@/lib/utils';
import { api } from '@/lib/api';

const nav = [
  { href: '/', label: 'Dashboard', icon: LayoutDashboard },
  { href: '/inventory', label: 'Inventory', icon: Boxes },
  { href: '/inventory/movements', label: 'Movements', icon: Activity },
  { href: '/inventory/transfers', label: 'Transfers', icon: ArrowLeftRight },
  { href: '/products', label: 'Products', icon: Package },
  { href: '/locations', label: 'Locations', icon: MapPin },
];

export function DashboardLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, accessToken, clear } = useAuth();

  // Try to bootstrap session from refresh cookie on first load.
  useEffect(() => {
    let cancelled = false;
    async function boot() {
      if (useAuth.getState().accessToken) return;
      try {
        const res = await api.post<{
          access_token: string;
          access_expires_at: string;
          user: { id: string; email: string; full_name: string; role: string };
        }>('/api/v1/auth/refresh', {});
        if (cancelled) return;
        useAuth.getState().setSession({
          accessToken: res.access_token,
          accessExpiresAt: res.access_expires_at,
          user: res.user,
        });
      } catch {
        // not logged in
      }
    }
    void boot();
    return () => {
      cancelled = true;
    };
  }, []);

  // Redirect to /login if no token after a short grace period.
  useEffect(() => {
    const t = setTimeout(() => {
      if (!useAuth.getState().accessToken) {
        router.replace('/login');
      }
    }, 500);
    return () => clearTimeout(t);
  }, [router]);

  async function onLogout() {
    try {
      await api.post('/api/v1/auth/logout');
    } catch {
      // ignore
    }
    clear();
    router.replace('/login');
  }

  return (
    <div className="flex min-h-screen">
      <aside className="hidden w-60 shrink-0 flex-col border-r border-border bg-surface md:flex">
        <div className="flex items-center gap-2 border-b border-border px-4 py-4">
          <div className="flex h-8 w-8 items-center justify-center rounded-md bg-brand text-white">
            <span className="text-sm font-bold">W</span>
          </div>
          <div>
            <div className="text-sm font-semibold">WMS</div>
            <div className="text-[11px] text-ink-muted">v0.1</div>
          </div>
        </div>
        <nav className="flex-1 space-y-1 p-3">
          {nav.map((item) => {
            const Icon = item.icon;
            const active =
              pathname === item.href ||
              (item.href !== '/' && pathname?.startsWith(item.href));
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  'flex items-center gap-2 rounded-md px-3 py-2 text-sm',
                  active
                    ? 'bg-brand-soft text-brand-dark'
                    : 'text-ink-muted hover:bg-slate-100 hover:text-ink'
                )}
              >
                <Icon className="h-4 w-4" />
                {item.label}
              </Link>
            );
          })}
        </nav>
        <div className="border-t border-border p-3">
          <div className="mb-2 px-2 text-xs">
            <div className="font-medium text-ink">{user?.full_name ?? '—'}</div>
            <div className="text-ink-muted">{user?.email ?? '—'}</div>
            <div className="mt-0.5 text-[10px] uppercase tracking-wide text-ink-subtle">{user?.role}</div>
          </div>
          <button
            onClick={onLogout}
            className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm text-ink-muted hover:bg-slate-100 hover:text-ink"
          >
            <LogOut className="h-4 w-4" />
            Sign out
          </button>
        </div>
      </aside>

      <main className="flex-1">
        <header className="flex items-center justify-between border-b border-border bg-surface px-6 py-3">
          <div className="text-sm text-ink-muted">
            {nav.find((n) => n.href === pathname)?.label ?? 'Dashboard'}
          </div>
          <div className="text-xs text-ink-subtle">
            {accessToken ? '● Connected' : '○ Disconnected'}
          </div>
        </header>
        <div className="p-6">{children}</div>
      </main>
    </div>
  );
}
