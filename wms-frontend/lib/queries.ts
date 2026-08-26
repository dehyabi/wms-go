import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { api, ApiError } from './api';
import { useAuth } from './auth';

function token() {
  return useAuth.getState().accessToken;
}

// Types
export type Product = {
  id: string;
  sku: string;
  name: string;
  description: string;
  category: string;
  uom: string;
  barcode: string;
  min_stock: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type ProductInput = {
  sku: string;
  name: string;
  description?: string;
  category?: string;
  uom?: string;
  barcode?: string;
  min_stock?: number;
  is_active?: boolean;
};

export type Location = {
  id: string;
  code: string;
  name: string;
  zone: string;
  aisle: string;
  rack: string;
  shelf: string;
  type: string;
  is_active: boolean;
};

export type LocationInput = {
  code: string;
  name: string;
  zone?: string;
  aisle?: string;
  rack?: string;
  shelf?: string;
  type?: string;
  is_active?: boolean;
};

export type InventoryRow = {
  id: string;
  product_id: string;
  location_id: string;
  quantity_on_hand: number;
  quantity_allocated: number;
  uom: string;
  product_sku: string;
  product_name: string;
  location_code: string;
  updated_at: string;
};

export type StockMovement = {
  id: string;
  product_id: string;
  location_id: string;
  movement_type: string;
  direction: 'IN' | 'OUT';
  quantity: number;
  uom: string;
  reference: string;
  reason: string;
  performed_by: string;
  performed_at: string;
};

export type InventorySummary = {
  total_skus: number;
  total_locations: number;
  total_on_hand: number;
  total_allocated: number;
  total_available: number;
};

export type ListResponse<T> = {
  items: T[];
  total: number;
  page: number;
  page_size: number;
};

// Products
export function useProducts(search: string, page: number) {
  return useQuery({
    queryKey: ['products', { search, page }],
    queryFn: () =>
      api.get<ListResponse<Product>>(
        `/api/v1/products?q=${encodeURIComponent(search)}&page=${page}&page_size=20`,
        token() ?? undefined
      ),
  });
}

export function useCreateProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (in: ProductInput) => api.post<Product>('/api/v1/products', in, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['products'] }),
  });
}

export function useUpdateProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: ProductInput }) =>
      api.put<Product>(`/api/v1/products/${id}`, input, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['products'] }),
  });
}

export function useDeleteProduct() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<void>(`/api/v1/products/${id}`, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['products'] }),
  });
}

// Locations
export function useLocations(search: string, page: number) {
  return useQuery({
    queryKey: ['locations', { search, page }],
    queryFn: () =>
      api.get<ListResponse<Location>>(
        `/api/v1/locations?q=${encodeURIComponent(search)}&page=${page}&page_size=50`,
        token() ?? undefined
      ),
  });
}

export function useCreateLocation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (in: LocationInput) => api.post<Location>('/api/v1/locations', in, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['locations'] }),
  });
}

export function useUpdateLocation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: LocationInput }) =>
      api.put<Location>(`/api/v1/locations/${id}`, input, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['locations'] }),
  });
}

export function useDeleteLocation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete<void>(`/api/v1/locations/${id}`, token() ?? undefined),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['locations'] }),
  });
}

// Inventory
export function useInventory(productId?: string, locationId?: string) {
  const params = new URLSearchParams();
  if (productId) params.set('product_id', productId);
  if (locationId) params.set('location_id', locationId);
  params.set('page_size', '50');
  return useQuery({
    queryKey: ['inventory', { productId, locationId }],
    queryFn: () =>
      api.get<ListResponse<InventoryRow>>(`/api/v1/inventory?${params.toString()}`, token() ?? undefined),
  });
}

export function useInventorySummary() {
  return useQuery({
    queryKey: ['inventory', 'summary'],
    queryFn: () => api.get<InventorySummary>('/api/v1/inventory/summary', token() ?? undefined),
  });
}

export function useAdjustInventory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (in: {
      product_id: string;
      location_id: string;
      quantity: number;
      direction: 'IN' | 'OUT';
      reason?: string;
    }) => api.post<{ status: string }>('/api/v1/inventory/adjustments', in, token() ?? undefined),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['inventory'] });
      qc.invalidateQueries({ queryKey: ['inventory', 'summary'] });
      qc.invalidateQueries({ queryKey: ['inventory', 'movements'] });
    },
  });
}

export function useTransferInventory() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (in: {
      product_id: string;
      from_location_id: string;
      to_location_id: string;
      quantity: number;
      reason?: string;
    }) => api.post<{ status: string }>('/api/v1/inventory/transfers', in, token() ?? undefined),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['inventory'] });
      qc.invalidateQueries({ queryKey: ['inventory', 'summary'] });
      qc.invalidateQueries({ queryKey: ['inventory', 'movements'] });
    },
  });
}

export function useMovements(productId?: string) {
  const params = new URLSearchParams();
  if (productId) params.set('product_id', productId);
  params.set('page_size', '50');
  return useQuery({
    queryKey: ['inventory', 'movements', { productId }],
    queryFn: () =>
      api.get<ListResponse<StockMovement>>(`/api/v1/inventory/movements?${params.toString()}`, token() ?? undefined),
  });
}

export function describeError(err: unknown): string {
  if (err instanceof ApiError) return err.message;
  if (err instanceof Error) return err.message;
  return 'Unknown error';
}
