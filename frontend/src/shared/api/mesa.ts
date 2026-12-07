import { apiFetch } from '@/shared/api/client';
import type {
  AddEventRequest,
  ClaimResponse,
  ClockCommandRequest,
  CommandResponse,
  SyncRequest,
  SyncResponse,
  UndoEventRequest,
} from '@/shared/api/types';

/**
 * Comandos de la mesa tecnica.
 *
 * Todos viajan por HTTP POST: el WebSocket solo difunde el estado
 * autoritativo, nunca acepta escrituras. Asi hay un solo camino de
 * escritura por accion y no se pueden duplicar eventos.
 *
 * El `deviceId` viaja en el body y tambien en el header X-Device-ID.
 */

export const claimOperatorRole = (matchId: string, operatorRole: 'CLOCK' | 'EVENTS') =>
  apiFetch<ClaimResponse>(`/mesa/matches/${encodeURIComponent(matchId)}/claim`, {
    method: 'POST',
    device: true,
    body: { operatorRole },
  });

export const sendClockCommand = (matchId: string, body: ClockCommandRequest) =>
  apiFetch<CommandResponse>(`/mesa/matches/${encodeURIComponent(matchId)}/clock`, {
    method: 'POST',
    device: true,
    body,
  });

export const addMatchEvent = (matchId: string, body: AddEventRequest) =>
  apiFetch<CommandResponse>(`/mesa/matches/${encodeURIComponent(matchId)}/events`, {
    method: 'POST',
    device: true,
    body,
  });

export const undoMatchEvent = (matchId: string, eventId: string, body: UndoEventRequest) =>
  apiFetch<CommandResponse>(
    `/mesa/matches/${encodeURIComponent(matchId)}/events/${encodeURIComponent(eventId)}/undo`,
    { method: 'POST', device: true, body },
  );

export const syncMutations = (matchId: string, body: SyncRequest) =>
  apiFetch<SyncResponse>(`/mesa/matches/${encodeURIComponent(matchId)}/sync`, {
    method: 'POST',
    device: true,
    body,
  });
