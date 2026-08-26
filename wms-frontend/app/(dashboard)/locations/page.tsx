'use client';

import { useState } from 'react';
import {
  useLocations,
  useCreateLocation,
  useUpdateLocation,
  useDeleteLocation,
  LocationInput,
  Location,
  describeError,
} from '@/lib/queries';
import { Button } from '@/components/ui/button';
import { Input, Label, Select } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, THead, TBody, TR, TH, TD, EmptyState } from '@/components/ui/table';
import { Dialog } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { Plus, Pencil, Trash2, Search } from 'lucide-react';

const empty: LocationInput = {
  code: '',
  name: '',
  zone: '',
  aisle: '',
  rack: '',
  shelf: '',
  type: 'STORAGE',
  is_active: true,
};

export default function LocationsPage() {
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const { data, isLoading } = useLocations(search, page);
  const create = useCreateLocation();
  const update = useUpdateLocation();
  const del = useDeleteLocation();

  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Location | null>(null);
  const [form, setForm] = useState<LocationInput>(empty);
  const [error, setError] = useState<string | null>(null);

  function openNew() {
    setEditing(null);
    setForm(empty);
    setError(null);
    setOpen(true);
  }
  function openEdit(l: Location) {
    setEditing(l);
    setForm({
      code: l.code,
      name: l.name,
      zone: l.zone,
      aisle: l.aisle,
      rack: l.rack,
      shelf: l.shelf,
      type: l.type,
      is_active: l.is_active,
    });
    setError(null);
    setOpen(true);
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      if (editing) {
        await update.mutateAsync({ id: editing.id, input: form });
      } else {
        await create.mutateAsync(form);
      }
      setOpen(false);
    } catch (err) {
      setError(describeError(err));
    }
  }

  async function onDelete(l: Location) {
    if (!confirm(`Delete location ${l.code}?`)) return;
    try {
      await del.mutateAsync(l.id);
    } catch (err) {
      alert(describeError(err));
    }
  }

  const items = data?.items ?? [];
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / 50));

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-lg font-semibold">Locations</h1>
          <p className="text-xs text-ink-muted">{total} locations</p>
        </div>
        <Button onClick={openNew}>
          <Plus className="h-4 w-4" /> New location
        </Button>
      </div>

      <Card>
        <CardHeader>
          <div className="flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="absolute left-2 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-subtle" />
              <Input
                placeholder="Search code, name or zone"
                value={search}
                onChange={(e) => {
                  setPage(1);
                  setSearch(e.target.value);
                }}
                className="pl-8"
              />
            </div>
          </div>
        </CardHeader>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="p-6 text-center text-sm text-ink-muted">Loading…</div>
          ) : items.length === 0 ? (
            <EmptyState title="No locations yet" description="Create bins/zones to start receiving stock." />
          ) : (
            <Table>
              <THead>
                <TR>
                  <TH>Code</TH>
                  <TH>Name</TH>
                  <TH>Zone / Aisle / Rack / Shelf</TH>
                  <TH>Type</TH>
                  <TH>Status</TH>
                  <TH className="w-24 text-right">Actions</TH>
                </TR>
              </THead>
              <TBody>
                {items.map((l) => (
                  <TR key={l.id}>
                    <TD className="font-mono text-xs">{l.code}</TD>
                    <TD>{l.name}</TD>
                    <TD className="text-ink-muted">
                      {[l.zone, l.aisle, l.rack, l.shelf].filter(Boolean).join(' / ') || '—'}
                    </TD>
                    <TD>
                      <Badge tone="info">{l.type}</Badge>
                    </TD>
                    <TD>
                      <Badge tone={l.is_active ? 'success' : 'default'}>
                        {l.is_active ? 'Active' : 'Inactive'}
                      </Badge>
                    </TD>
                    <TD>
                      <div className="flex justify-end gap-1">
                        <Button size="sm" variant="ghost" onClick={() => openEdit(l)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => onDelete(l)}>
                          <Trash2 className="h-4 w-4 text-danger" />
                        </Button>
                      </div>
                    </TD>
                  </TR>
                ))}
              </TBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {totalPages > 1 && (
        <div className="flex items-center justify-end gap-2 text-xs text-ink-muted">
          <Button
            variant="secondary"
            size="sm"
            disabled={page <= 1}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            Previous
          </Button>
          <span>
            Page {page} / {totalPages}
          </span>
          <Button
            variant="secondary"
            size="sm"
            disabled={page >= totalPages}
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
          >
            Next
          </Button>
        </div>
      )}

      <Dialog
        open={open}
        onClose={() => setOpen(false)}
        title={editing ? 'Edit location' : 'New location'}
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)} type="button">
              Cancel
            </Button>
            <Button type="submit" form="location-form" disabled={create.isPending || update.isPending}>
              {editing ? 'Save changes' : 'Create location'}
            </Button>
          </div>
        }
      >
        <form id="location-form" onSubmit={onSubmit} className="space-y-3">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <Label htmlFor="code">Code</Label>
              <Input
                id="code"
                required
                value={form.code}
                onChange={(e) => setForm({ ...form, code: e.target.value })}
              />
            </div>
            <div>
              <Label htmlFor="type">Type</Label>
              <Select
                id="type"
                value={form.type}
                onChange={(e) => setForm({ ...form, type: e.target.value })}
              >
                <option value="RECEIVING">RECEIVING</option>
                <option value="STORAGE">STORAGE</option>
                <option value="PICKING">PICKING</option>
                <option value="SHIPPING">SHIPPING</option>
              </Select>
            </div>
          </div>
          <div>
            <Label htmlFor="name">Name</Label>
            <Input
              id="name"
              required
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
            />
          </div>
          <div className="grid grid-cols-4 gap-2">
            <div>
              <Label htmlFor="zone">Zone</Label>
              <Input id="zone" value={form.zone} onChange={(e) => setForm({ ...form, zone: e.target.value })} />
            </div>
            <div>
              <Label htmlFor="aisle">Aisle</Label>
              <Input id="aisle" value={form.aisle} onChange={(e) => setForm({ ...form, aisle: e.target.value })} />
            </div>
            <div>
              <Label htmlFor="rack">Rack</Label>
              <Input id="rack" value={form.rack} onChange={(e) => setForm({ ...form, rack: e.target.value })} />
            </div>
            <div>
              <Label htmlFor="shelf">Shelf</Label>
              <Input id="shelf" value={form.shelf} onChange={(e) => setForm({ ...form, shelf: e.target.value })} />
            </div>
          </div>
          <div>
            <Label htmlFor="is_active">Status</Label>
            <Select
              id="is_active"
              value={String(form.is_active)}
              onChange={(e) => setForm({ ...form, is_active: e.target.value === 'true' })}
            >
              <option value="true">Active</option>
              <option value="false">Inactive</option>
            </Select>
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
