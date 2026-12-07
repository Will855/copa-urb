import Dexie, { type EntityTable } from 'dexie';
import type { MatchSnapshot, OperatorRole } from '@/shared/api/types';

export type OutboxStatus = 'PENDING' | 'IN_FLIGHT' | 'SYNCED' | 'CONFLICT';

/**
 * Una mutacion pendiente de enviar al servidor.
 *
 * `clientMutationId` se genera al TOCAR el boton, no al enviar: es la clave
 * de idempotencia que permite reintentar sin duplicar un gol.
 */
export interface OutboxMutation {
  /** Secuencia local: define el orden FIFO de la cola. */
  sequenceNum: number;
  clientMutationId: string;
  matchId: string;
  /** Dispositivo que genero la mutacion. */
  deviceId: string;
  operatorRole: OperatorRole;
  /** START | PAUSE | SWITCH_PERIOD | TIMEOUT | FINISH | GOAL | FOUL | YELLOW | RED | UNDO */
  commandType: string;
  payload: Record<string, unknown>;
  clientOccurredAtMs: number;
  localElapsedMs: number;
  status: OutboxStatus;
  retryCount: number;
  lastError?: string;
  createdAtMs: number;
}

/** Copia local del estado autoritativo de un partido. */
export interface MatchSnapshotRow {
  matchId: string;
  tournamentId: string;
  slug: string;
  snapshot: MatchSnapshot;
  /** Acta guardada en local, para abrir en frio sin red. */
  events: unknown[];
  updatedAtMs: number;
}

export interface SyncMetaRow {
  key: string;
  value: unknown;
}

export const db = new Dexie('futsalpro') as Dexie & {
  match_snapshots: EntityTable<MatchSnapshotRow, 'matchId'>;
  outbox_mutations: EntityTable<OutboxMutation, 'clientMutationId'>;
  sync_meta: EntityTable<SyncMetaRow, 'key'>;
};

db.version(1).stores({
  // Copia local de los partidos de la jornada.
  match_snapshots: '&matchId, tournamentId, slug, updatedAtMs',
  // Cola FIFO. La clave primaria es el identificador de idempotencia: una
  // mutacion con el mismo id NUNCA se inserta dos veces. El orden de
  // aplicacion lo define `sequenceNum`, que se genera en el dispositivo.
  outbox_mutations:
    '&clientMutationId, sequenceNum, matchId, status, clientOccurredAtMs, [matchId+status]',
  // Metadatos de sincronizacion (desfase de reloj, ultima sincronizacion).
  sync_meta: '&key',
});

/* ------------------------------------------------------------------ */
/* Accesos a sync_meta                                                 */
/* ------------------------------------------------------------------ */

export const SYNC_KEYS = {
  clockSkewMs: 'clock_skew_ms',
  lastSyncedAt: 'last_synced_at',
} as const;

export async function readSyncMeta<T>(key: string): Promise<T | undefined> {
  const row = await db.sync_meta.get(key);
  return row?.value as T | undefined;
}

export async function writeSyncMeta(key: string, value: unknown): Promise<void> {
  await db.sync_meta.put({ key, value });
}
