import { API_URL } from '@/shared/api/client';

export type WsEventType =
  | 'MATCH_STARTED'
  | 'MATCH_SCORE_UPDATED'
  | 'MATCH_CLOCK_SYNC'
  | 'MATCH_EVENT_ADDED'
  | 'MATCH_EVENT_VOIDED'
  | 'MATCH_FINISHED'
  | 'STANDINGS_INVALIDATED'
  | 'NEWS_PUBLISHED'
  | 'TOURNAMENT_UPDATED'
  | 'PRESENCE'
  | 'PING'
  | 'PONG'
  | 'COMMAND_ACK'
  | 'COMMAND_ERROR';

export interface NormalizedWsEvent {
  type: WsEventType | string;
  topic: string;
  tournamentId?: string;
  matchId?: string;
  stateVersion: number;
  payload: Record<string, unknown>;
  occurredAt?: string;
}

export type WsStatus = 'connecting' | 'open' | 'closed' | 'error';

export interface WsController {
  close: () => void;
  /** Fuerza un reintento inmediato (por ejemplo al volver la red). */
  reconnect: () => void;
}

/**
 * Normaliza el sobre del WebSocket.
 *
 * El backend codifica el evento en snake_case (`tournament_id`,
 * `state_version`, `occurred_at`). Se aceptan tambien las variantes en
 * camelCase para no romper si el contrato cambia de forma.
 */
export function normalizeWsEvent(raw: unknown): NormalizedWsEvent | null {
  if (!raw || typeof raw !== 'object') return null;
  const o = raw as Record<string, unknown>;
  const type = typeof o.type === 'string' ? o.type : '';
  if (!type) return null;

  const payload =
    o.payload && typeof o.payload === 'object' ? (o.payload as Record<string, unknown>) : {};

  return {
    type,
    topic: typeof o.topic === 'string' ? o.topic : '',
    tournamentId: (o.tournament_id ?? o.tournamentId) as string | undefined,
    matchId: (o.match_id ?? o.matchId) as string | undefined,
    stateVersion: Number(o.state_version ?? o.stateVersion ?? 0),
    payload,
    occurredAt: (o.occurred_at ?? o.occurredAt) as string | undefined,
  };
}

/** Construye la URL del socket a partir de la URL de la API. */
export function wsUrl(path: string): string {
  const base = API_URL.replace(/^http/, 'ws').replace(/\/$/, '');
  return `${base}${path}`;
}

/**
 * Conexion WebSocket con reconexion por backoff exponencial.
 *
 * El servidor hace ping cada 25 s (nivel de protocolo); el navegador
 * responde solo. Si la conexion cae, se reintenta con esperas
 * 1s, 2s, 4s... hasta 30 s.
 */
export function connectWs(options: {
  url: string;
  onEvent: (event: NormalizedWsEvent) => void;
  onStatus?: (status: WsStatus) => void;
  /** Ventana sin conexion tras la cual se considera "degradado". */
  degradedAfterMs?: number;
}): WsController {
  const { url, onEvent, onStatus, degradedAfterMs = 10_000 } = options;

  let socket: WebSocket | null = null;
  let attempt = 0;
  let reconnectTimer: number | null = null;
  let closed = false;
  let openedAt = 0;
  let degradeTimer: number | null = null;

  const clearTimers = () => {
    if (reconnectTimer !== null) {
      window.clearTimeout(reconnectTimer);
      reconnectTimer = null;
    }
    if (degradeTimer !== null) {
      window.clearTimeout(degradeTimer);
      degradeTimer = null;
    }
  };

  const scheduleReconnect = () => {
    if (closed) return;
    const delay = Math.min(30_000, 1000 * 2 ** attempt);
    attempt += 1;
    reconnectTimer = window.setTimeout(open, delay);
  };

  const open = () => {
    if (closed) return;
    onStatus?.('connecting');
    try {
      socket = new WebSocket(url);
    } catch {
      onStatus?.('error');
      scheduleReconnect();
      return;
    }

    socket.onopen = () => {
      attempt = 0;
      openedAt = Date.now();
      onStatus?.('open');
      // Si en 10 s no hay trafico, se avisa para degradar a polling.
      degradeTimer = window.setTimeout(() => {
        if (Date.now() - openedAt >= degradedAfterMs) onStatus?.('error');
      }, degradedAfterMs);
    };

    socket.onmessage = (ev) => {
      try {
        const parsed = JSON.parse(ev.data as string) as unknown;
        const normalized = normalizeWsEvent(parsed);
        if (normalized) onEvent(normalized);
      } catch {
        // Mensaje ilegible: se ignora, no rompe el socket.
      }
    };

    socket.onerror = () => {
      onStatus?.('error');
    };

    socket.onclose = () => {
      onStatus?.('closed');
      socket = null;
      scheduleReconnect();
    };
  };

  open();

  return {
    close: () => {
      closed = true;
      clearTimers();
      socket?.close();
      socket = null;
    },
    reconnect: () => {
      clearTimers();
      attempt = 0;
      socket?.close();
      socket = null;
      open();
    },
  };
}

/** URL de la sala publica de un torneo (sin autenticacion). */
export function publicTournamentRoom(slug: string): string {
  return wsUrl(`/ws/tournaments/${encodeURIComponent(slug)}/public`);
}

/**
 * URL de la sala de mesa tecnica.
 *
 * El token viaja en el query param porque los navegadores no permiten
 * cabeceras en el handshake de WebSocket.
 */
export function mesaRoom(matchId: string, token: string): string {
  return wsUrl(`/ws/matches/${encodeURIComponent(matchId)}/mesa?token=${encodeURIComponent(token)}`);
}
