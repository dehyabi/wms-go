'use client';

import { useMemo, useState } from 'react';
import {
  useInventory,
  useAdjustInventory,
  useInventorySummary,
  describeError,
  InventoryRow,
} from '@/lib/queries';
import { Button } from '@/components/ui/button';
import { Input, Label, Select } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, THead, TBody, TR, TH, TD, EmptyState } from '@/components/ui/table';
import { Dialog } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { Search, Sliders, ArrowDownUp } from 'lucide-react';
import Link from 'next/link';
import { formatNumber } from '@/lib/utils';

export default function InventoryPage() {
  const [search, setSearch] = useState('');
  const { data, isLoading } = useInventory();
  const summary = useInventorySummary();
  const adjust = useAdjustInventory();

  const [adjustFor, setAdjustFor] = useState<InventoryRow | null>(null);
  const [direction, setDirection] = useState<'IN' | 'OUT'>('IN');
  const [quantity, setQuantity] = useState('0');
  const [reason, setReason] = useState('');
  const [error, setError] = useState<string | null>(null);

  const items = data?.items ?? [];
  const filtered = useMemo(() => {
    const s = search.toLowerCase();
    if (!s) return items;
    return items.filter(
      (i) =>
        i.product_sku.toLowerCase().includes(s) ||
        i.product_name.toLowerCase().includes(s) ||
        i.location_code.toLowerCase().includes(s)
    );
  }, [items, search]);

  function openAdjust(row: InventoryRow, dir: 'IN' | 'OUT') {
    setAdjustFor(row);
    setDirection(dir);
    setQuantity('0');
    setReason('');
    setError(null);
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!adjustFor) return;
    setError(null);
    const qty = Number(quantity);
    if (!Number.isFinite(qty) || qty <= 0) {
      setError('Quantity must be a positive number');
      return;
    }
    try {
      await adjust.mutateAsync({
        product_id: adjustFor.product_id,
        location_id: adjustFor.location_id,
        quantity: qty,
        direction,
        reason: reason || undefined,
      });
      setAdjustFor(null);
    } catch (err) {
      setError(describeError(err));
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-lg font-semibold">Inventory</h1>
          <p className="text-xs text-ink-muted">
            {summary.data
              ? `${formatNumber(summary.data.total_on_hand)} on hand · ${formatNumber(summary.data.total_available)} available`
              : 'Loading…'}
          </p>
        </div>
        <Link href="/inventory/transfers">
          <Button variant="secondary">
            <ArrowDownUp className="h-4 w-4" /> New transfer
          </Button>
        </Link>
      </div>

      <Card>
        <CardHeader>
          <div className="flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="absolute left-2 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-subtle" />
              <Input
                placeholder="Search SKU, name or location"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-8"
              />
            </div>
          </div>
        </CardHeader>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="p-6 text-center text-sm text-ink-muted">Loading…</div>
          ) : filtered.length === 0 ? (
            <EmptyState
              title="No stock yet"
              description="Create products and locations, then adjust inventory to receive stock."
            />
          ) : (
            <Table>
              <THead>
                <TR>
                  <TH>SKU</TH>
                  <TH>Product</TH>
                  <TH>Location</TH>
                  <TH className="text-right">On hand</TH>
                  <TH className="text-right">Allocated</TH>
                  <TH className="text-right">Available</TH>
                  <TH className="w-44 text-right">Actions</TH>
                </TR>
              </THead>
              <TBody>
                {filtered.map((row) => {
                  const available = row.quantity_on_hand - row.quantity_allocated;
                  return (
                    <TR key={row.id}>
                      <TD className="font-mono text-xs">{row.product_sku}</TD>
                      <TD>{row.product_name}</TD>
                      <TD className="font-mono text-xs">{row.location_code}</TD>
                      <TD className="text-right tabular-nums">{formatNumber(row.quantity_on_hand)}</TD>
                      <TD className="text-right tabular-nums">{formatNumber(row.quantity_allocated)}</TD>
                      <TD className="text-right tabular-nums">
                        <Badge tone={available <= 0 ? 'warning' : 'success'}>{formatNumber(available)}</Badge>
                      </TD>
                      <TD>
                        <div className="flex justify-end gap-1">
                          <Button size="sm" variant="ghost" onClick={() => openAdjust(row, 'IN')}>
                            + Receive
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => openAdjust(row, 'OUT')}
                            disabled={available <= 0}
                          >
                            − Issue
                          </Button>
                        </div>
                      </TD>
                    </TR>
                  );
                })}
              </TBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog
        open={!!adjustFor}
        onClose={() => setAdjustFor(null)}
        title={direction === 'IN' ? 'Receive stock' : 'Issue stock'}
        description={
          adjustFor
            ? `${adjustFor.product_sku} @ ${adjustFor.location_code}`
            : undefined
        }
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" type="button" onClick={() => setAdjustFor(null)}>
              Cancel
            </Button>
            <Button type="submit" form="adjust-form" disabled={adjust.isPending}>
              Confirm
            </Button>
          </div>
        }
      >
        <form id="adjust-form" onSubmit={onSubmit} className="space-y-3">
          <div>
            <Label htmlFor="direction">Direction</Label>
            <Select
              id="direction"
              value={direction}
              onChange={(e) => setDirection(e.target.value as 'IN' | 'OUT')}
            >
              <option value="IN">IN — receive / increase</option>
              <option value="OUT">OUT — issue / decrease</option>
            </Select>
          </div>
          <div>
            <Label htmlFor="qty">Quantity</Label>
            <Input
              id="qty"
              type="number"
              step="0.01"
              min="0"
              value={quantity}
              onChange={(e) => setQuantity(e.target.value)}
              required
            />
          </div>
          <div>
            <Label htmlFor="reason">Reason</Label>
            <Input
              id="reason"
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="e.g. PO-1234, shrinkage, count correction"
            />
          </div>
          {error && (
            <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-danger">
              {error}
            </div>
          )}
        </form>
      </Dialog>
    </div>
  );
}
