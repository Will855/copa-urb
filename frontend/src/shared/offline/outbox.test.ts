import 'fake-indexeddb/auto';
import { beforeEach, describe, expect, it } from 'vitest';
import { db } from '@/shared/offline/db';
import {
  countPending,
  enqueueMutation,
  listPending,
  removeMutation,
  resetSequence,
  setStatus,
} from '@/shared/offline/outbox';

/**
 * El Outbox es la garantia de que un gol no se duplica: la clave de
 * idempotencia se genera al tocar el boton y viaja con la mutacion.
 */
describe('outbox', () => {
  beforeEach(async () => {
    await db.outbox_mutations.clear();
    // La secuencia local se reinicia con la cola.
    resetSequence();
  });

  const queue = (id: string, occurredAt: number) =>
    enqueueMutation({
      clientMutationId: id,
      matchId: 'm1',
      deviceId: 'dev-1',
      operatorRole: 'EVENTS',
      commandType: 'GOAL',
      payload: { eventType: 'GOAL', teamId: 'home' },
      clientOccurredAtMs: occurredAt,
      localElapsedMs: 1000,
    });

  it('guarda la mutacion con su identificador de idempotencia', async () => {
    await queue('mid-1', 1000);
    const rows = await db.outbox_mutations.toArray();
    expect(rows).toHaveLength(1);
    expect(rows[0].clientMutationId).toBe('mid-1');
    expect(rows[0].status).toBe('PENDING');
  });

  it('no admite dos mutaciones con el mismo identificador', async () => {
    await queue('mid-1', 1000);
    await queue('mid-1', 2000);
    const rows = await db.outbox_mutations.toArray();
    expect(rows).toHaveLength(1);
  });

  it('devuelve la cola en orden FIFO', async () => {
    await queue('mid-1', 1000);
    await queue('mid-2', 2000);
    await queue('mid-3', 3000);
    const pending = await listPending('m1');
    expect(pending.map((m) => m.clientMutationId)).toEqual(['mid-1', 'mid-2', 'mid-3']);
  });

  it('cuenta solo las mutaciones pendientes', async () => {
    await queue('mid-1', 1000);
    await queue('mid-2', 2000);
    expect(await countPending('m1')).toBe(2);

    await setStatus('mid-1', 'SYNCED');
    expect(await countPending('m1')).toBe(1);
  });

  it('un conflicto no se reintenta solo: queda en la cola para revision', async () => {
    await queue('mid-1', 1000);
    await setStatus('mid-1', 'CONFLICT', 'el partido ya estaba finalizado');
    const pending = await listPending('m1');
    expect(pending).toHaveLength(0);

    const row = await db.outbox_mutations.get('mid-1');
    expect(row?.status).toBe('CONFLICT');
    expect(row?.lastError).toBe('el partido ya estaba finalizado');
  });

  it('eliminar una mutacion la saca de la cola', async () => {
    await queue('mid-1', 1000);
    await removeMutation('mid-1');
    expect(await countPending('m1')).toBe(0);
  });
});
