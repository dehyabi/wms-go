'use client';

import { useQuery } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Boxes, MapPin, Package, ArrowDownUp } from 'lucide-react';
import { api } from '@/lib/api';
import { useAuth } from '@/lib/auth';
import { formatNumber } from '@/lib/utils';

type Summary = {
  total_skus: number;
  total_locations: number;
  total_on_hand: number;
  total_allocated: number;
  total_available: number;
};

export default function DashboardPage() {
  const token = useAuth((s) => s.accessToken);

  const summary = useQuery({
    queryKey: ['inventory', 'summary'],
    queryFn: () => api.get<Summary>('/api/v1/inventory/summary', token ?? undefined),
    enabled: !!token,
  });

  const products = useQuery({
    queryKey: ['products', { page: 1, page_size: 1 }],
    queryFn: () =>
      api.get<{ total: number }>('/api/v1/products?page=1&page_size=1', token ?? undefined),
    enabled: !!token,
  });

  const locations = useQuery({
    queryKey: ['locations', { page: 1, page_size: 1 }],
    queryFn: () =>
      api.get<{ total: number }>('/api/v1/locations?page=1&page_size=1', token ?? undefined),
    enabled: !!token,
  });

  const tiles: { label: string; value: string; hint?: string; icon: React.ComponentType<{ className?: string }> }[] = [
    {
      label: 'Active products',
      value: formatNumber(Number(products.data?.total ?? 0), 0),
      hint: 'Distinct SKUs',
      icon: Package,
    },
    {
      label: 'Locations',
      value: formatNumber(Number(locations.data?.total ?? 0), 0),
      hint: 'Bins configured',
      icon: MapPin,
    },
    {
      label: 'Stock on hand',
      value: formatNumber(summary.data?.total_on_hand ?? 0),
      hint: `Available ${formatNumber(summary.data?.total_available ?? 0)}`,
      icon: Boxes,
    },
    {
      label: 'Allocated',
      value: formatNumber(summary.data?.total_allocated ?? 0),
      hint: 'Reserved for orders',
      icon: ArrowDownUp,
    },
  ];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-lg font-semibold text-ink">Dashboard</h1>
        <p className="text-xs text-ink-muted">Live snapshot of warehouse activity.</p>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {tiles.map((t) => {
          const Icon = t.icon;
          return (
            <Card key={t.label}>
              <CardContent className="flex items-start justify-between p-5">
                <div>
                  <div className="text-[11px] font-medium uppercase tracking-wide text-ink-muted">
                    {t.label}
                  </div>
                  <div className="mt-1 text-2xl font-semibold text-ink">{t.value}</div>
                  {t.hint && <div className="mt-0.5 text-[11px] text-ink-subtle">{t.hint}</div>}
                </div>
                <div className="rounded-md bg-brand-soft p-2 text-brand-dark">
                  <Icon className="h-5 w-5" />
                </div>
              </CardContent>
            </Card>
          );
        })}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Getting started</CardTitle>
        </CardHeader>
        <CardContent>
          <ol className="list-decimal space-y-1 pl-5 text-sm text-ink-muted">
            <li>Add products in the Products page (or run the seed script on the backend).</li>
            <li>Add storage locations.</li>
            <li>Adjust inventory to record receipts and write-offs.</li>
            <li>Transfer stock between locations as you re-bin.</li>
          </ol>
        </CardContent>
      </Card>
    </div>
  );
}
