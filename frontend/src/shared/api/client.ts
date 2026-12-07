import { getDeviceId } from '@/shared/api/device';
import { refreshSession, useSession } from '@/shared/store/session';
import type { ApiErrorBody, ApiErrorCode, ApiEnvelope } from '@/shared/api/types';

export const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';
export const API_BASE = `${API_URL}/api/v1`;

/** Error de API con el codigo estable del backend. */
export class ApiError extends Error {
  readonly code: ApiErrorCode | string;
  readonly status: number;
  readonly details?: Record<string, unknown>;

  constructor(
    code: ApiErrorCode | string,
    message: string,
    status: number,
    details?: Record<string, unknown>,
  ) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.details = details;
  }

  /** `true` cuando el fallo es de red (no hubo respuesta del servidor). */
  get isNetworkError(): boolean {
    return this.code === 'NETWORK_ERROR';
  }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE';
  body?: unknown;
  /** Adjunta el token de sesion. Por defecto, si hay sesion activa. */
  auth?: boolean;
  /** Adjunta el header X-Device-ID (identifica el dispositivo de mesa). */
  device?: boolean;
  signal?: AbortSignal;
  headers?: Record<string, string>;
}

/**
 * Renovacion en vuelo: si varias peticiones reciben un 401 a la vez, solo
 * se hace una renovacion y todas la comparten.
 */
let refreshInFlight: Promise<string | null> | null = null;

function ensureRefresh(): Promise<string | null> {
  refreshInFlight ??= refreshSession().finally(() => {
    refreshInFlight = null;
  });
  return refreshInFlight;
}

async function readError(res: Response): Promise<ApiError> {
  let body: ApiErrorBody | null = null;
  try {
    body = (await res.json()) as ApiErrorBody;
  } catch {
    body = null;
  }
  const code = body?.error?.code ?? `HTTP_${res.status}`;
  const message = body?.error?.message ?? res.statusText ?? 'Error inesperado';
  return new ApiError(code, message, res.status, body?.error?.details);
}

/**
 * Cliente HTTP de la API.
 *
 * Desenvuelve siempre el sobre `{ data, meta }` y devuelve el payload.
 * Ante un 401 con refresh token disponible, renueva la sesion y reintenta
 * una sola vez.
 */
export async function apiFetch<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, auth = true, device = false, signal, headers = {} } = options;

  const doFetch = async (token: string | null): Promise<Response> => {
    const h: Record<string, string> = { Accept: 'application/json', ...headers };
    if (body !== undefined) h['Content-Type'] = 'application/json';
    if (token) h.Authorization = `Bearer ${token}`;
    if (device) h['X-Device-ID'] = getDeviceId();

    return fetch(`${API_BASE}${path}`, {
      method,
      headers: h,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal,
    });
  };

  const token = auth ? useSession.getState().accessToken : null;

  let res: Response;
  try {
    res = await doFetch(token);
  } catch (err) {
    if ((err as Error).name === 'AbortError') throw err;
    throw new ApiError('NETWORK_ERROR', 'Sin conexión con el servidor', 0);
  }

  if (res.status === 401 && auth) {
    const renewed = await ensureRefresh();
    if (renewed) {
      try {
        res = await doFetch(renewed);
      } catch {
        throw new ApiError('NETWORK_ERROR', 'Sin conexión con el servidor', 0);
      }
    }
  }

  if (!res.ok) {
    throw await readError(res);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  const envelope = (await res.json()) as ApiEnvelope<T>;
  return envelope.data;
}

/** Igual que `apiFetch`, pero devuelve tambien la `meta` de paginacion. */
export async function apiFetchPaged<T>(
  path: string,
  options: RequestOptions = {},
): Promise<{ data: T; meta?: { page: { limit: number; offset: number; total: number } } }> {
  const { method = 'GET', body, auth = true, signal, headers = {} } = options;

  const token = auth ? useSession.getState().accessToken : null;
  const h: Record<string, string> = { Accept: 'application/json', ...headers };
  if (body !== undefined) h['Content-Type'] = 'application/json';
  if (token) h.Authorization = `Bearer ${token}`;

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers: h,
    body: body === undefined ? undefined : JSON.stringify(body),
    signal,
  });

  if (!res.ok) {
    throw await readError(res);
  }

  return (await res.json()) as { data: T; meta?: { page: { limit: number; offset: number; total: number } } };
}

/** Construye un query string omitiendo valores vacios. */
export function qs(params: Record<string, string | number | undefined | null>): string {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : '';
}
