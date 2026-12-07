import { db, type OutboxMutation, type OutboxStatus } from '@/shared/offline/db';
import type { OperatorRole } from '@/shared/api/types';

export interface QueueInput {
  clientMutationId: string;
  matchId: string;
  deviceId: string;
  operatorRole: OperatorRole;
  commandType: string;
  payload: Record<string, unknown>;
  clientOccurredAtMs: number;
  localElapsedMs: number;
}

/**
 * Secuencia local de la cola.
 *
 * Se genera en el dispositivo y define el orden FIFO: es el orden en que
 * el operador toco los botones, y por tanto el orden en que el servidor
 * debe aplicar los comandos.
 */
let sequenceCounter = 0;

async function nextSequence(): Promise<number> {
  if (sequenceCounter === 0) {
    const last = await db.outbox_mutations.orderBy('sequenceNum').last();
    sequenceCounter = last?.sequenceNum ?? 0;
  }
  sequenceCounter += 1;
  return sequenceCounter;
}

/**
 * Encola una mutacion para enviar al servidor.
 *
 * La mutacion se guarda ANTES de intentar enviarla: si la red falla a
 * mitad de camino, el comando sigue en la cola y se reintentara al volver
 * la red. El `clientMutationId` es la clave primaria: garantiza que el
 * servidor la aplique una sola vez.
 */
export async function enqueueMutation(input: QueueInput): Promise<OutboxMutation> {
  const row: OutboxMutation = {
    ...input,
    sequenceNum: await nextSequence(),
    status: 'PENDING',
    retryCount: 0,
    createdAtMs: Date.now(),
  };
  await db.outbox_mutations.put(row);
  return row;
}

/**
 * Cola pendiente en orden FIFO.
 *
 * El orden es por `sequenceNum`, que es el orden en que el operador toco
 * los botones: es el orden en que el servidor debe aplicar los comandos.
 */
export async function listPending(matchId?: string): Promise<OutboxMutation[]> {
  const all = await db.outbox_mutations.orderBy('sequenceNum').toArray();
  return all.filter((m) => {
    const isPending = m.status === 'PENDING' || m.status === 'IN_FLIGHT';
    return isPending && (matchId === undefined || m.matchId === matchId);
  });
}

export async function countPending(matchId?: string): Promise<number> {
  const rows = await listPending(matchId);
  return rows.length;
}

export async function setStatus(
  clientMutationId: string,
  status: OutboxStatus,
  lastError?: string,
): Promise<void> {
  const row = await db.outbox_mutations.get(clientMutationId);
  if (!row) return;
  await db.outbox_mutations.update(clientMutationId, {
    status,
    lastError,
    retryCount: status === 'PENDING' ? (row.retryCount ?? 0) + 1 : row.retryCount,
  });
}

export async function removeMutation(clientMutationId: string): Promise<void> {
  await db.outbox_mutations.delete(clientMutationId);
}

/** Vacia la cola de mutaciones ya sincronizadas. */
export async function purgeSynced(): Promise<void> {
  const synced = await db.outbox_mutations.where('status').equals('SYNCED').toArray();
  await db.outbox_mutations.bulkDelete(synced.map((m) => m.clientMutationId));
}

/** Reinicia el contador de secuencia local (tests y recargas). */
export function resetSequence(): void {
  sequenceCounter = 0;
}
