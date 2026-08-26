export const API_BASE =
  process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, '') || 'http://localhost:8080';

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string, public detail?: string) {
    super(message);
  }
}

type FetchOpts = RequestInit & { accessToken?: string };

async function request<T>(path: string, opts: FetchOpts = {}): Promise<T> {
  const headers = new Headers(opts.headers || {});
  if (!headers.has('Content-Type') && opts.body && typeof opts.body === 'string') {
    headers.set('Content-Type', 'application/json');
  }
  if (opts.accessToken) {
    headers.set('Authorization', `Bearer ${opts.accessToken}`);
  }
  const res = await fetch(`${API_BASE}${path}`, {
    ...opts,
    headers,
    credentials: 'include',
    cache: 'no-store',
  });
  if (!res.ok) {
    let body: any = {};
    try {
      body = await res.json();
    } catch {
      // ignore parse error
    }
    throw new ApiError(res.status, body.code || 'ERROR', body.message || res.statusText, body.detail);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const api = {
  get: <T,>(path: string, accessToken?: string) =>
    request<T>(path, { method: 'GET', accessToken }),
  post: <T,>(path: string, body?: unknown, accessToken?: string) =>
    request<T>(path, { method: 'POST', body: body ? JSON.stringify(body) : undefined, accessToken }),
  put: <T,>(path: string, body?: unknown, accessToken?: string) =>
    request<T>(path, { method: 'PUT', body: body ? JSON.stringify(body) : undefined, accessToken }),
  patch: <T,>(path: string, body?: unknown, accessToken?: string) =>
    request<T>(path, { method: 'PATCH', body: body ? JSON.stringify(body) : undefined, accessToken }),
  delete: <T,>(path: string, accessToken?: string) =>
    request<T>(path, { method: 'DELETE', accessToken }),
};
