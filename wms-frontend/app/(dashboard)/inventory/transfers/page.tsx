'use client';

import { useState } from 'react';
import {
  useInventory,
  useTransferInventory,
  describeError,
} from '@/lib/queries';
import { Button } from '@/components/ui/button';
import { Input, Label } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { ArrowDownUp } from 'lucide-react';

export default function TransfersPage() {
  const { data: inventory } = useInventory();
  const transfer = useTransferInventory();

  // Use a product-based selector: choose product → choose from/to location.
  const products = (() => {
    const seen = new Map<string, { product_id: string; sku: string; name: string }>();
    (inventory?.items ?? []).forEach((i) => {
      if (!seen.has(i.product_id)) {
        seen.set(i.product_id, { product_id: i.product_id, sku: i.product_sku, name: i.product_name });
      }
    });
    return Array.from(seen.values());
  })();

  const [productId, setProductId] = useState('');
  const [fromLocationId, setFromLocationId] = useState('');
  const [toLocationId, setToLocationId] = useState('');
  const [quantity, setQuantity] = useState('0');
  const [reason, setReason] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  const locations = (inventory?.items ?? []).filter((i) => i.product_id === productId);
  const fromRow = locations.find((i) => i.location_id === fromLocationId);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSuccess(null);
    const qty = Number(quantity);
    if (!Number.isFinite(qty) || qty <= 0) {
      setError('Quantity must be a positive number');
      return;
    }
    if (fromLocationId === toLocationId) {
      setError('From and To locations must differ');
      return;
    }
    try {
      await transfer.mutateAsync({
        product_id: productId,
        from_location_id: fromLocationId,
        to_location_id: toLocationId,
        quantity: qty,
        reason: reason || undefined,
      });
      setSuccess(`Transferred ${qty} units.`);
      setQuantity('0');
      setReason('');
    } catch (err) {
      setError(describeError(err));
    }
  }

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-lg font-semibold">Stock transfer</h1>
        <p className="text-xs text-ink-muted">Move stock between locations.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>New transfer</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={onSubmit} className="grid grid-cols-1 gap-3 md:grid-cols-2">
            <div>
              <Label htmlFor="product">Product</Label>
              <select
                id="product"
                value={productId}
                onChange={(e) => {
                  setProductId(e.target.value);
                  setFromLocationId('');
                  setToLocationId('');
                }}
                className="h-9 w-full rounded-md border border-border bg-white px-3 text-sm text-ink focus:border-brand focus:outline-none focus:ring-2 focus:ring-brand/20"
                required
              >
                <option value="">Select a product…</option>
                {products.map((p) => (
                  <option key={p.product_id} value={p.product_id}>
                    {p.sku} — {p.name}
                  </option>
                ))}
              </select>
            </div>
            <div>
              <Label htmlFor="from">From location</Label>
              <select
                id="from"
                value={fromLocationId}
                onChange={(e) => setFromLocationId(e.target.value)}
                disabled={!productId}
                className="h-9 w-full rounded-md border border-border bg-white px-3 text-sm text-ink focus:border-brand focus:outline-none focus:ring-2 focus:ring-brand/20 disabled:bg-slate-50"
                required
              >
                <option value="">Select source…</option>
                {locations.map((l) => (
                  <option key={l.location_id} value={l.location_id}>
                    {l.location_code} — available {l.quantity_on_hand - l.quantity_allocated}
                  </option>
                ))}
              </select>
            </div>
            <div className="md:col-span-2">
              <div className="my-1 flex items-center justify-center text-ink-subtle">
                <ArrowDownUp className="h-4 w-4" />
              </div>
            </div>
            <div>
              <Label htmlFor="to">To location</Label>
              <select
                id="to"
                value={toLocationId}
                onChange={(e) => setToLocationId(e.target.value)}
                disabled={!productId}
                className="h-9 w-full rounded-md border border-border bg-white px-3 text-sm text-ink focus:border-brand focus:outline-none focus:ring-2 focus:ring-brand/20 disabled:bg-slate-50"
                required
              >
                <option value="">Select destination…</option>
                {(inventory?.items ?? [])
                  .filter((i) => i.location_id !== fromLocationId)
                  .map((l) => (
                    <option key={l.location_id} value={l.location_id}>
                      {l.location_code}
                    </option>
                  ))}
              </select>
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
              {fromRow && (
                <p className="mt-1 text-[11px] text-ink-muted">
                  Available at source: <Badge tone="info">{fromRow.quantity_on_hand - fromRow.quantity_allocated}</Badge>
                </p>
              )}
            </div>
            <div className="md:col-span-2">
              <Label htmlFor="reason">Reason</Label>
              <Input
                id="reason"
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                placeholder="e.g. relocation, quality issue"
              />
            </div>
            {error && (
              <div className="md:col-span-2 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-danger">
                {error}
              </div>
            )}
            {success && (
              <div className="md:col-span-2 rounded-md border border-green-200 bg-green-50 px-3 py-2 text-xs text-success">
                {success}
              </div>
            )}
            <div className="md:col-span-2 flex justify-end">
              <Button type="submit" disabled={transfer.isPending}>
                {transfer.isPending ? 'Transferring…' : 'Transfer'}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
