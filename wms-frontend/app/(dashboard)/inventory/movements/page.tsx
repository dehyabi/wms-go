'use client';

import { useMemo, useState } from 'react';
import { useMovements, useInventory } from '@/lib/queries';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, THead, TBody, TR, TH, TD, EmptyState } from '@/components/ui/table';
import { Input, Select } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Search } from 'lucide-react';
import { formatDateTime, formatNumber } from '@/lib/utils';

export default function MovementsPage() {
  const { data: movements } = useMovements();
  const { data: inventory } = useInventory();
  const [search, setSearch] = useState('');
  const [type, setType] = useState<string>('');

  const locationById = useMemo(() => {
    const m = new Map<string, string>();
    (inventory?.items ?? []).forEach((i) => m.set(i.location_id, i.location_code));
    return m;
  }, [inventory]);

  const rows = useMemo(() => {
    const items = movements?.items ?? [];
    return items.filter((m) => {
      if (type && m.movement_type !== type) return false;
      if (!search) return true;
      const s = search.toLowerCase();
      return (
        m.reference.toLowerCase().includes(s) ||
        m.reason.toLowerCase().includes(s) ||
        (locationById.get(m.location_id) ?? '').toLowerCase().includes(s)
      );
    });
  }, [movements, search, type, locationById]);

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-lg font-semibold">Stock movements</h1>
        <p className="text-xs text-ink-muted">Immutable audit log of all quantity changes.</p>
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="absolute left-2 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-subtle" />
              <Input
                placeholder="Search reference, reason or location"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-8"
              />
            </div>
            <Select value={type} onChange={(e) => setType(e.target.value)} className="w-48">
              <option value="">All movement types</option>
              <option value="RECEIPT">RECEIPT</option>
              <option value="PUTAWAY">PUTAWAY</option>
              <option value="PICK">PICK</option>
              <option value="TRANSFER">TRANSFER</option>
              <option value="ADJUSTMENT">ADJUSTMENT</option>
              <option value="SHIPMENT">SHIPMENT</option>
            </Select>
          </div>
        </CardHeader>
        <CardContent className="p-0">
          {rows.length === 0 ? (
            <EmptyState title="No movements" description="Adjustments and transfers will appear here." />
          ) : (
            <Table>
              <THead>
                <TR>
                  <TH>When</TH>
                  <TH>Type</TH>
                  <TH>Direction</TH>
                  <TH className="text-right">Quantity</TH>
                  <TH>Location</TH>
                  <TH>Reference</TH>
                  <TH>Reason</TH>
                </TR>
              </THead>
              <TBody>
                {rows.map((m) => (
                  <TR key={m.id}>
                    <TD className="text-xs text-ink-muted">{formatDateTime(m.performed_at)}</TD>
                    <TD>
                      <Badge tone="info">{m.movement_type}</Badge>
                    </TD>
                    <TD>
                      <Badge tone={m.direction === 'IN' ? 'success' : 'warning'}>
                        {m.direction === 'IN' ? '+ IN' : '− OUT'}
                      </Badge>
                    </TD>
                    <TD className="text-right tabular-nums">{formatNumber(m.quantity)} {m.uom}</TD>
                    <TD className="font-mono text-xs">{locationById.get(m.location_id) ?? m.location_id.slice(0, 8)}</TD>
                    <TD className="font-mono text-xs">{m.reference || '—'}</TD>
                    <TD className="text-ink-muted">{m.reason || '—'}</TD>
                  </TR>
                ))}
              </TBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
