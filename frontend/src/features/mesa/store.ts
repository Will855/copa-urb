import { create } from 'zustand';
import {
  addMatchEvent,
  claimOperatorRole,
  sendClockCommand,
  syncMutations,
  undoMatchEvent,
} from '@/shared/api/mesa';
import { getMatchDetail, getPlayers, getSchedule, getTournament } from '@/shared/api/public';
import { ApiError } from '@/shared/api/client';
import { friendlyError } from '@/shared/api/errors';
import { getDeviceId } from '@/shared/api/device';
import type {
  ClockCommand,
  ClockType,
  MatchEventType,
  MatchSnapshot,
  OperatorRole,
  PlayerStats,
  PublicMatch,
  PublicMatchEvent,
  SyncMutation,
} from '@/shared/api/types';
import { db } from '@/shared/offline/db';
import {
  countPending,
  enqueueMutation,
  listPending,
  removeMutation,
  setStatus,
} from '@/shared/offline/outbox';
import { deriveElapsedMs } from '@/shared/utils/clock';
import { uuidv4 } from '@/shared/utils/uuid';
import type { WsStatus } from '@/shared/ws/client';
import type { OutboxMutation } from '@/shared/offline/db';
import type { ActaEntry } from '@/features/mesa/acta';

export type NetStatus = 'ONLINE' | 'OFFLINE' | 'SYNCING';
export type RoleState = 'NONE' | 'CLAIMING' | 'CLAIMED' | 'CONFLICT' | 'FORBIDDEN';

/** Reglas de juego que la consola necesita para operar. */
export interface MesaRules {
  clockType: ClockType;
  halfDurationMinutes: number;
  timeoutsPerHalf: number;
  accumulatedFoulsLimit: number;
  yellowCardsSuspension: number;
  redCardPenaltyMinutes: number;
}

const DEFAULT_RULES: MesaRules = {
  clockType: 'STOPPAGE',
  halfDurationMinutes: 15,
  timeoutsPerHalf: 1,
  accumulatedFoulsLimit: 5,
  yellowCardsSuspension: 2,
  redCardPenaltyMinutes: 2,
};

export interface ConflictEntry {
  clientMutationId: string;
  message: string;
  commandType: string;
}

interface MesaState {
  matchId: string | null;
  slug: string | null;
  tournamentId: string | null;
  homeTeamName: string;
  awayTeamName: string;

  deviceId: string;
  operatorRole: OperatorRole | null;
  roleState: RoleState;
  roleMessage: string | null;
  /** Rol que otro dispositivo tiene reclamado (se sabe al recibir un 409). */
  roleTakenByOther: OperatorRole | null;

  serverSnapshot: MatchSnapshot | null;
  /** Snapshot canonico (trae faltas y timeouts): lo devuelve el reclamo. */
  canonical: MatchSnapshot | null;
  /** Snapshot derivado del acta publica (marcador y reloj). */
  derived: MatchSnapshot | null;
  events: PublicMatchEvent[];
  pending: OutboxMutation[];
  /** Plantilla del torneo: la usan el selector de dorsal y el de MVP. */
  players: PlayerStats[];
  /** Reglas del torneo: definen el limite de faltas y el tipo de reloj. */
  rules: MesaRules;

  netStatus: NetStatus;
  wsStatus: WsStatus;
  conflicts: ConflictEntry[];
  lastError: string | null;

  /** Ultima vez que se detecto actividad de otro operador. */
  otherOperatorSeenAt: number | null;

  init: (matchId: string, slug: string) => Promise<void>;
  claim: (role: OperatorRole) => Promise<void>;
  releaseRoleView: () => void;
  sendClock: (
    command: ClockCommand,
    extra?: { teamId?: string; mvpPlayerId?: string },
  ) => Promise<void>;
  sendEvent: (eventType: MatchEventType, teamId: string, playerId?: string) => Promise<void>;
  undo: (event: ActaEntry) => Promise<void>;
  refresh: () => Promise<void>;
  flush: () => Promise<void>;
  setWsStatus: (status: WsStatus) => void;
  ingestWsEvent: (event: {
    type: string;
    stateVersion: number;
    payload: Record<string, unknown>;
  }) => void;
  clearError: () => void;
}

const EMPTY_SNAPSHOT: MatchSnapshot = {
  matchId: '',
  tournamentId: '',
  status: 'SCHEDULED',
  stateVersion: 0,
  homeTeamId: '',
  awayTeamId: '',
  homeScore: 0,
  awayScore: 0,
  homeFoulsPeriod: 0,
  awayFoulsPeriod: 0,
  homeTimeoutsPeriod: 0,
  awayTimeoutsPeriod: 0,
  clock: {
    period: 1,
    isRunning: false,
    accumulatedMs: 0,
    elapsedMs: 0,
    serverNowUtc: '',
  },
};

/** Snapshot base (del servidor) con valores por defecto si aun no hay. */
export function baseSnapshot(snapshot: MatchSnapshot | null): MatchSnapshot {
  return snapshot ?? EMPTY_SNAPSHOT;
}

/**
 * Snapshot derivado del partido publico.
 *
 * El endpoint publico no expone faltas ni timeouts, pero si el marcador y
 * el reloj: sirve de respaldo cuando otro dispositivo tiene el rol de mesa
 * reclamado y el reclamo canonico no se puede hacer.
 */
export function deriveSnapshot(match: PublicMatch): MatchSnapshot {
  return {
    matchId: match.id,
    tournamentId: match.tournamentId,
    status: match.status,
    stateVersion: match.stateVersion,
    homeTeamId: match.homeTeam.id,
    awayTeamId: match.awayTeam.id,
    homeScore: match.homeScore,
    awayScore: match.awayScore,
    homeFoulsPeriod: 0,
    awayFoulsPeriod: 0,
    homeTimeoutsPeriod: 0,
    awayTimeoutsPeriod: 0,
    clock: {
      period: match.clockPeriod,
      isRunning: match.clockIsRunning,
      accumulatedMs: match.clockAccumulatedMs,
      elapsedMs: match.clockAccumulatedMs,
      startedAtUtc: match.clockStartedAtUtc,
      serverNowUtc: '',
    },
  };
}

/**
 * Combina el snapshot canonico con el derivado del acta publica.
 *
 * El canonico aporta faltas, timeouts y MVP; el derivado aporta el
 * marcador y el reloj, que son los datos que el visor ve en el acto.
 */
export function mergeSnapshots(
  canonical: MatchSnapshot | null,
  derived: MatchSnapshot | null,
): MatchSnapshot | null {
  if (!canonical) return derived;
  if (!derived) return canonical;
  // El marcador y el reloj se toman del snapshot mas nuevo: tras un comando
  // es el canonico, y tras una recarga del acta es el derivado.
  const newer = canonical.stateVersion >= derived.stateVersion ? canonical : derived;
  return {
    ...canonical,
    homeScore: newer.homeScore,
    awayScore: newer.awayScore,
    status: newer.status,
    stateVersion: Math.max(canonical.stateVersion, derived.stateVersion),
    clock: newer.clock,
  };
}

export const useMesaStore = create<MesaState>()((set, get) => ({
  matchId: null,
  slug: null,
  tournamentId: null,
  homeTeamName: 'Local',
  awayTeamName: 'Visitante',

  deviceId: getDeviceId(),
  operatorRole: null,
  roleState: 'NONE',
  roleMessage: null,
  roleTakenByOther: null,

  serverSnapshot: null,
  canonical: null,
  derived: null,
  events: [],
  pending: [],
  players: [],
  rules: DEFAULT_RULES,

  netStatus: 'ONLINE',
  wsStatus: 'connecting',
  conflicts: [],
  lastError: null,

  otherOperatorSeenAt: null,

  init: async (matchId, slug) => {
    set({
      matchId,
      slug,
      roleState: 'NONE',
      roleMessage: null,
      roleTakenByOther: null,
      conflicts: [],
      events: [],
      serverSnapshot: null,
      canonical: null,
      derived: null,
      pending: await listPending(matchId),
    });

    // Apertura en frio: si hay copia local del partido, se muestra
    // aunque no haya red. El snapshot guardado es el ultimo canonico
    // conocido de este dispositivo.
    try {
      const local = await db.match_snapshots.get(matchId);
      if (local) {
        set({
          serverSnapshot: local.snapshot,
          canonical: local.snapshot,
          derived: local.snapshot,
          events: (local.events ?? []) as PublicMatchEvent[],
        });
      }
    } catch {
      // Sin IndexedDB disponible: se sigue con el estado en memoria.
    }
    // Las reglas del torneo (limite de faltas, tipo de reloj) se cargan del
    // catalogo publico: sin red, se usan las del ultimo estado conocido.
    try {
      const t = await getTournament(slug);
      set({
        rules: {
          clockType: t.clockType,
          halfDurationMinutes: t.halfDurationMinutes,
          timeoutsPerHalf: t.timeoutsPerHalf,
          accumulatedFoulsLimit: t.accumulatedFoulsLimit,
          yellowCardsSuspension: t.yellowCardsSuspension,
          redCardPenaltyMinutes: t.redCardPenaltyMinutes,
        },
      });
    } catch {
      // Sin red: se conservan las reglas por defecto.
    }

    // Plantilla del torneo: la necesitan el selector de dorsal (2 toques
    // para un gol) y el de MVP.
    try {
      const res = await getPlayers(slug, { limit: 200 });
      set({ players: res.data.players });
    } catch {
      // Sin red: el selector de dorsal queda vacio.
    }

    await get().refresh();
  },

  releaseRoleView: () => set({ operatorRole: null, roleState: 'NONE' }),

  refresh: async () => {
    const { matchId, slug } = get();
    if (!matchId || !slug) return;
    try {
      const detail = await getMatchDetail(slug, matchId);
      const match = detail.match;
      const derived = deriveSnapshot(match);
      const merged = mergeSnapshots(get().canonical, derived);
      set({
        events: detail.events,
        homeTeamName: match.homeTeam.name,
        awayTeamName: match.awayTeam.name,
        tournamentId: match.tournamentId,
        derived,
        serverSnapshot: merged,
      });

      // Copia local del partido: permite abrir la consola en frio, sin red.
      if (merged) {
        try {
          await db.match_snapshots.put({
            matchId,
            tournamentId: match.tournamentId,
            slug,
            snapshot: merged,
            events: detail.events,
            updatedAtMs: Date.now(),
          });
        } catch {
          // Sin IndexedDB: la consola sigue funcionando en memoria.
        }
      }
      // El snapshot canonico (faltas, timeouts, version) solo se pide cuando
      // el estado del servidor ha cambiado: el reclamo es idempotente pero
      // no es gratis, y en cancha cada peticion cuenta.
      const role = get().operatorRole;
      const canonical = get().canonical;
      const stateAdvanced = !canonical || derived.stateVersion > canonical.stateVersion;
      if (role && stateAdvanced) {
        await get().claim(role);
      }
    } catch (err) {
      if (err instanceof ApiError && err.isNetworkError) {
        set({ netStatus: 'OFFLINE' });
        return;
      }
      set({ lastError: err instanceof Error ? err.message : 'Error al cargar el partido' });
    }
  },

  claim: async (role) => {
    const { matchId } = get();
    if (!matchId) return;
    set({ roleState: 'CLAIMING', roleMessage: null, operatorRole: role });
    try {
      const res = await claimOperatorRole(matchId, role);
      set({
        roleState: 'CLAIMED',
        roleMessage: null,
        canonical: res.match,
        serverSnapshot: mergeSnapshots(res.match, get().derived),
        operatorRole: role,
        netStatus: 'ONLINE',
      });
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === 'CONFLICT') {
          set({
            roleState: 'CONFLICT',
            roleTakenByOther: role,
            roleMessage:
              'Otro dispositivo ya tiene este rol de mesa. Activa el modo de un solo dispositivo o espera a que se libere.',
          });
          return;
        }
        if (err.code === 'FORBIDDEN') {
          set({
            roleState: 'FORBIDDEN',
            roleMessage:
              'Este dispositivo ya opera en otro rol. La mesa separa el reloj y los eventos en dos dispositivos.',
          });
          return;
        }
        if (err.isNetworkError) {
          set({ roleState: 'NONE', netStatus: 'OFFLINE', roleMessage: 'Sin red: se opera en local.' });
          return;
        }
      }
      set({
        roleState: 'NONE',
        roleMessage: err instanceof Error ? err.message : 'No se pudo reclamar el rol',
      });
    }
  },

  sendClock: async (command, extra) => {
    const { matchId, deviceId, operatorRole, serverSnapshot } = get();
    if (!matchId) return;
    const role = operatorRole ?? 'CLOCK';
    const clientMutationId = uuidv4();
    const now = Date.now();
    const localElapsedMs = currentElapsed(serverSnapshot);

    await enqueueMutation({
      clientMutationId,
      matchId,
      deviceId,
      operatorRole: role,
      commandType: command,
      payload: {
        command,
        teamId: extra?.teamId,
        mvpPlayerId: extra?.mvpPlayerId,
      },
      clientOccurredAtMs: now,
      localElapsedMs,
    });

    set({ pending: await listPending(matchId), lastError: null });

    // Intento inmediato: si hay red, el comando sale ya. Si falla, queda
    // en la cola y sale al volver la red.
    try {
      const res = await sendClockCommand(matchId, {
        command,
        clientMutationId,
        operatorRole: role,
        deviceId,
        clientOccurredAtMs: now,
        localMatchElapsedMs: localElapsedMs,
        teamId: extra?.teamId,
        mvpPlayerId: extra?.mvpPlayerId,
      });
      await removeMutation(clientMutationId);
      set({
        pending: await listPending(matchId),
        canonical: res.match,
        serverSnapshot: mergeSnapshots(res.match, get().derived),
        netStatus: 'ONLINE',
      });
    } catch (err) {
      if (err instanceof ApiError && err.isNetworkError) {
        set({ netStatus: 'OFFLINE' });
      } else if (err instanceof ApiError) {
        // El servidor rechazo el comando: no se reintenta solo.
        await removeMutation(clientMutationId);
        set({
          pending: await listPending(matchId),
          lastError: friendlyError(err),
        });
      }
    }
  },

  sendEvent: async (eventType, teamId, playerId) => {
    const { matchId, deviceId, operatorRole, serverSnapshot } = get();
    if (!matchId) return;
    const role = operatorRole ?? 'EVENTS';
    const clientMutationId = uuidv4();
    const now = Date.now();
    const localElapsedMs = currentElapsed(serverSnapshot);

    await enqueueMutation({
      clientMutationId,
      matchId,
      deviceId,
      operatorRole: role,
      commandType: eventType,
      payload: { eventType, teamId, playerId },
      clientOccurredAtMs: now,
      localElapsedMs,
    });

    set({ pending: await listPending(matchId), lastError: null });

    try {
      const res = await addMatchEvent(matchId, {
        eventType,
        clientMutationId,
        operatorRole: role,
        deviceId,
        clientOccurredAtMs: now,
        localMatchElapsedMs: localElapsedMs,
        teamId,
        playerId,
      });
      await removeMutation(clientMutationId);
      set({
        pending: await listPending(matchId),
        canonical: res.match,
        serverSnapshot: mergeSnapshots(res.match, get().derived),
        netStatus: 'ONLINE',
      });
      if (res.event) {
        set({
          events: [
            ...get().events,
            {
              id: res.event.eventId,
              eventType: res.event.eventType,
              teamId: res.event.teamId,
              playerId: res.event.playerId,
              period: res.event.period,
              matchMinute: res.event.matchMinute,
              elapsedMsInPeriod: res.event.elapsedMsInPeriod,
              metadata: res.event.metadata,
              occurredAtUtc: new Date(now).toISOString(),
              voidedAtUtc: res.event.voidedAtUtc ?? null,
            },
          ],
        });
      }
    } catch (err) {
      if (err instanceof ApiError && err.isNetworkError) {
        set({ netStatus: 'OFFLINE' });
      } else if (err instanceof ApiError) {
        await removeMutation(clientMutationId);
        set({
          pending: await listPending(matchId),
          lastError: friendlyError(err),
        });
      }
    }
  },

  undo: async (event: ActaEntry) => {
    const { matchId, deviceId, operatorRole, serverSnapshot, pending } = get();
    if (!matchId) return;

    // Un evento que aun no salio del dispositivo se deshace en local:
    // no hay nada que anular en el servidor.
    if (event.pending) {
      const pendingMatch = pending.find((m) => m.clientMutationId === event.id);
      if (pendingMatch) {
        await removeMutation(pendingMatch.clientMutationId);
        set({ pending: await listPending(matchId) });
        return;
      }
    }

    const role = operatorRole ?? 'EVENTS';
    const clientMutationId = uuidv4();
    const now = Date.now();
    const localElapsedMs = currentElapsed(serverSnapshot);

    await enqueueMutation({
      clientMutationId,
      matchId,
      deviceId,
      operatorRole: role,
      commandType: 'UNDO',
      payload: {
        eventId: event.id,
        eventType: event.eventType,
        teamId: event.teamId,
      },
      clientOccurredAtMs: now,
      localElapsedMs,
    });
    set({ pending: await listPending(matchId) });

    try {
      const res = await undoMatchEvent(matchId, event.id, {
        clientMutationId,
        operatorRole: role,
        deviceId,
        clientOccurredAtMs: now,
      });
      await removeMutation(clientMutationId);
      set({
        pending: await listPending(matchId),
        canonical: res.match,
        serverSnapshot: mergeSnapshots(res.match, get().derived),
        events: get().events.map((e) =>
          e.id === event.id ? { ...e, voidedAtUtc: res.event?.voidedAtUtc ?? new Date().toISOString() } : e,
        ),
      });
    } catch (err) {
      if (err instanceof ApiError && err.isNetworkError) {
        set({ netStatus: 'OFFLINE' });
      } else if (err instanceof ApiError) {
        await removeMutation(clientMutationId);
        set({
          pending: await listPending(matchId),
          lastError: friendlyError(err),
        });
      }
    }
  },

  flush: async () => {
    const { matchId } = get();
    if (!matchId) return;

    const pending = await listPending(matchId);
    if (pending.length === 0) {
      set({ netStatus: 'ONLINE', conflicts: [] });
      return;
    }

    set({ netStatus: 'SYNCING' });

    const mutations: SyncMutation[] = pending.map((m) => ({
      clientMutationId: m.clientMutationId,
      command: m.commandType,
      operatorRole: m.operatorRole,
      deviceId: m.deviceId,
      clientOccurredAtMs: m.clientOccurredAtMs,
      localMatchElapsedMs: m.localElapsedMs,
      teamId: m.payload.teamId as string | undefined,
      playerId: m.payload.playerId as string | undefined,
      eventId: m.payload.eventId as string | undefined,
      mvpPlayerId: m.payload.mvpPlayerId as string | undefined,
    }));

    try {
      const res = await syncMutations(matchId, { mutations });
      const conflicts: ConflictEntry[] = [];

      for (const result of res.results) {
        const local = pending.find((m) => m.clientMutationId === result.clientMutationId);
        if (result.status === 'APPLIED') {
          await removeMutation(result.clientMutationId);
        } else {
          // Un rechazo no rompe el lote: se muestra para revision manual y
          // NO se reintenta automaticamente.
          await setStatus(result.clientMutationId, 'CONFLICT', result.message);
          conflicts.push({
            clientMutationId: result.clientMutationId,
            message: result.message ?? 'Rechazado por el servidor',
            commandType: local?.commandType ?? '?',
          });
        }
      }

      set({
        pending: await listPending(matchId),
        conflicts,
        netStatus: 'ONLINE',
      });

      // El servidor no devuelve el snapshot en el lote: se vuelve a pedir
      // para reconciliar con el estado canonico.
      await get().refresh();
    } catch (err) {
      if (err instanceof ApiError && err.isNetworkError) {
        set({ netStatus: 'OFFLINE' });
        return;
      }
      set({
        netStatus: 'ONLINE',
        lastError: err instanceof Error ? err.message : 'Fallo la sincronizacion',
      });
    }
  },

  setWsStatus: (status) => {
    set({ wsStatus: status });
    if (status === 'open') set({ netStatus: 'ONLINE' });
  },

  ingestWsEvent: (event) => {
    const { serverSnapshot } = get();
    if (!serverSnapshot) return;

    // Los eventos fuera de orden se descartan: `stateVersion` es monotono.
    if (event.stateVersion > 0 && event.stateVersion < serverSnapshot.stateVersion) return;

    const p = event.payload;

    if (event.type === 'MATCH_SCORE_UPDATED') {
      set({
        serverSnapshot: {
          ...serverSnapshot,
          homeScore: Number(p.homeScore ?? serverSnapshot.homeScore),
          awayScore: Number(p.awayScore ?? serverSnapshot.awayScore),
          stateVersion: Math.max(serverSnapshot.stateVersion, event.stateVersion),
        },
        otherOperatorSeenAt: Date.now(),
      });
      return;
    }

    if (event.type === 'MATCH_CLOCK_SYNC') {
      set({
        serverSnapshot: {
          ...serverSnapshot,
          clock: {
            period: Number(p.period ?? serverSnapshot.clock.period),
            isRunning: Boolean(p.isRunning),
            startedAtUtc: (p.startedAtUtc as string | undefined) ?? undefined,
            accumulatedMs: Number(p.accumulatedMs ?? serverSnapshot.clock.accumulatedMs),
            elapsedMs: Number(p.elapsedMs ?? serverSnapshot.clock.elapsedMs),
            serverNowUtc: (p.serverNowUtc as string | undefined) ?? serverSnapshot.clock.serverNowUtc,
          },
          stateVersion: Math.max(serverSnapshot.stateVersion, event.stateVersion),
        },
        otherOperatorSeenAt: Date.now(),
      });
      return;
    }

    if (event.type === 'MATCH_EVENT_VOIDED') {
      set({
        events: get().events.map((e) =>
          e.id === p.eventId ? { ...e, voidedAtUtc: new Date().toISOString() } : e,
        ),
        otherOperatorSeenAt: Date.now(),
      });
      return;
    }

    if (event.type === 'MATCH_FINISHED') {
      set({
        serverSnapshot: {
          ...serverSnapshot,
          status: String(p.status ?? 'FINISHED'),
          homeScore: Number(p.homeScore ?? serverSnapshot.homeScore),
          awayScore: Number(p.awayScore ?? serverSnapshot.awayScore),
          mvpPlayerId: (p.mvpPlayerId as string | undefined) ?? serverSnapshot.mvpPlayerId,
          stateVersion: Math.max(serverSnapshot.stateVersion, event.stateVersion),
        },
        otherOperatorSeenAt: Date.now(),
      });
      return;
    }

    if (event.type === 'MATCH_EVENT_ADDED' || event.type === 'MATCH_STARTED') {
      set({ otherOperatorSeenAt: Date.now() });
      // El acta se refresca desde el servidor: el evento lleva el dorsal
      // y el minuto exactos.
      void get().refresh();
    }
  },

  clearError: () => set({ lastError: null }),
}));

/** Tiempo de juego local, en ms, segun el ultimo estado conocido. */
function currentElapsed(snapshot: MatchSnapshot | null): number {
  if (!snapshot) return 0;
  return deriveElapsedMs(
    {
      isRunning: snapshot.clock.isRunning,
      accumulatedMs: snapshot.clock.accumulatedMs,
      startedAtUtc: snapshot.clock.startedAtUtc,
    },
    Date.now(),
  );
}

/** Cuenta las mutaciones pendientes de un partido (para el semaforo). */
export async function pendingCount(matchId: string): Promise<number> {
  return countPending(matchId);
}

/** Lista de partidos del torneo, para el selector de la consola. */
export async function listTournamentMatches(slug: string) {
  const schedule = await getSchedule(slug);
  return schedule.matches;
}

/** Borra la cola de un partido (util para reiniciar la consola). */
export async function clearOutbox(matchId: string): Promise<void> {
  const rows = await db.outbox_mutations.where('matchId').equals(matchId).toArray();
  await db.outbox_mutations.bulkDelete(rows.map((r) => r.clientMutationId));
}
