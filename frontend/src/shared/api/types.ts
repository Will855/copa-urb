/**
 * Contratos de la API FutsalPro.
 *
 * Cada forma de este archivo se verifico contra el backend en ejecucion
 * (Postgres 16 + Redis 7) leyendo las respuestas reales de los endpoints.
 * No se asumio nada: los nombres de campo son los que viajan por el cable.
 */

/* ------------------------------------------------------------------ */
/* Sobre de la API                                                     */
/* ------------------------------------------------------------------ */

export interface PageMeta {
  limit: number;
  offset: number;
  total: number;
}

export interface ApiEnvelope<T> {
  data: T;
  meta?: { page: PageMeta };
}

/** Codigos de error estables del backend. */
export type ApiErrorCode =
  | 'VALIDATION_ERROR'
  | 'UNAUTHORIZED'
  | 'FORBIDDEN'
  | 'REGISTRATION_CLOSED'
  | 'NOT_FOUND'
  | 'CONFLICT'
  | 'INVALID_STATE'
  | 'RATE_LIMITED'
  | 'INTERNAL_ERROR';

export interface ApiErrorBody {
  error: {
    code: ApiErrorCode | string;
    message: string;
    details?: Record<string, unknown>;
  };
}

/* ------------------------------------------------------------------ */
/* Portal Home                                                         */
/* ------------------------------------------------------------------ */

export interface HomeTeam {
  id: string;
  name: string;
  urbanization: string;
  colorHex: string;
}

export interface HomeClock {
  isRunning: boolean;
  elapsedMs: number;
  display: string;
  minute: number;
}

export interface LiveMatch {
  matchId: string;
  tournamentId: string;
  tournament: { id: string; slug: string; name: string };
  homeTeam: HomeTeam;
  awayTeam: HomeTeam;
  homeScore: number;
  awayScore: number;
  period: number;
  periodLabel: string;
  clock: HomeClock;
  scoreLabel: string;
}

export interface HomeTournament {
  id: string;
  slug: string;
  name: string;
  status: TournamentStatus;
  statusLabel: string;
  registeredTeams: number;
  maxTeams: number;
  freeSlots: number;
  registrationDeadlineUtc: string;
  startsAtUtc: string;
}

export interface HomeNews {
  id: string;
  title: string;
  slug: string;
  category: string;
  summary: string;
  bodyMd?: string;
  isPinned: boolean;
  publishedAtUtc?: string | null;
}

export interface HomeResponse {
  liveMatches: LiveMatch[];
  tournaments: HomeTournament[];
  news: HomeNews[];
  generatedAtUtc: string;
}

/**
 * Reloj del servidor. A proposito usa snake_case: es el contrato de reloj
 * y no debe mezclarse con el camelCase del resto de la API.
 */
export interface ServerTime {
  server_time_utc: string;
  unix_ms: number;
}

/* ------------------------------------------------------------------ */
/* Torneos                                                             */
/* ------------------------------------------------------------------ */

export type TournamentStatus = 'DRAFT' | 'OPEN' | 'IN_PROGRESS' | 'FINISHED' | string;

export type ClockType = 'RUNNING' | 'STOPPAGE';

export type Tiebreaker = 'GOAL_DIFF' | 'GOALS_FOR' | 'HEAD_TO_HEAD' | 'FAIR_PLAY';

export interface Tournament {
  id: string;
  slug: string;
  name: string;
  status: TournamentStatus;
  createdByUserId?: string;
  maxTeams: number;
  minPlayers: number;
  maxPlayers: number;
  registrationDeadlineUtc: string;
  halfDurationMinutes: number;
  clockType: ClockType;
  timeoutsPerHalf: number;
  accumulatedFoulsLimit: number;
  yellowCardsSuspension: number;
  redCardPenaltyMinutes: number;
  tiebreakers: Tiebreaker[];
  createdAtUtc: string;
  updatedAtUtc: string;
}

/* ------------------------------------------------------------------ */
/* Tabla de posiciones                                                  */
/* ------------------------------------------------------------------ */

export interface StandingRow {
  position: number;
  teamId: string;
  teamName: string;
  played: number;
  won: number;
  drawn: number;
  lost: number;
  goalsFor: number;
  goalsAgainst: number;
  goalDiff: number;
  points: number;
  fairPlayPoints: number;
}

export interface StandingsResponse {
  tournamentName: string;
  tiebreakers: Tiebreaker[];
  rows: StandingRow[];
}

/* ------------------------------------------------------------------ */
/* Calendario y actas publicas                                         */
/* ------------------------------------------------------------------ */

export type MatchStatus = 'SCHEDULED' | 'LIVE' | 'PAUSED' | 'FINISHED' | string;

export interface PublicTeam {
  id: string;
  name: string;
}

export interface PublicMatch {
  id: string;
  tournamentId: string;
  phase: string;
  scheduledAtUtc: string;
  status: MatchStatus;
  homeTeam: PublicTeam;
  awayTeam: PublicTeam;
  homeScore: number;
  awayScore: number;
  clockPeriod: number;
  clockIsRunning: boolean;
  clockStartedAtUtc?: string;
  clockAccumulatedMs: number;
  mvpPlayerId?: string;
  stateVersion: number;
}

export interface ScheduleResponse {
  tournamentId: string;
  tournamentName: string;
  slug: string;
  liveMatch: PublicMatch | null;
  matches: PublicMatch[];
}

export type MatchEventType = 'GOAL' | 'FOUL' | 'YELLOW' | 'RED';

export interface PublicMatchEvent {
  id: string;
  eventType: MatchEventType;
  teamId?: string;
  teamName?: string;
  playerId?: string;
  period: number;
  matchMinute: number;
  elapsedMsInPeriod: number;
  metadata?: Record<string, unknown>;
  occurredAtUtc: string;
  voidedAtUtc?: string | null;
}

export interface MatchDetailResponse {
  match: PublicMatch;
  events: PublicMatchEvent[];
}

/* ------------------------------------------------------------------ */
/* Directorio de jugadores                                             */
/* ------------------------------------------------------------------ */

export interface PlayerStats {
  playerId: string;
  fullName: string;
  teamId: string;
  teamName: string;
  jerseyNumber: number;
  matchesPlayed: number;
  goals: number;
  yellowCards: number;
  redCards: number;
  mvps: number;
  goalsConceded: number;
  isGoalkeeper: boolean;
  isCaptain: boolean;
  isSuspended: boolean;
}

export interface PlayersResponse {
  players: PlayerStats[];
}

/* ------------------------------------------------------------------ */
/* Cuadro de honor                                                     */
/* ------------------------------------------------------------------ */

export interface AwardEntry {
  rank: number;
  playerId: string;
  playerName: string;
  teamId: string;
  teamName: string;
  value: number;
  detail: string;
}

export interface AwardsResponse {
  pichichi: AwardEntry[];
  vallaMenosVencida: AwardEntry[];
  mvpTorneo: AwardEntry[];
}

/* ------------------------------------------------------------------ */
/* Reporte de un jugador                                               */
/* ------------------------------------------------------------------ */

export interface PlayerEvent {
  id: string;
  eventType: MatchEventType;
  period: number;
  matchMinute: number;
  elapsedMsInPeriod: number;
  /** Evento anulado por la mesa: se muestra tachado, no se oculta. */
  voidedAtUtc?: string;
}

export interface PlayerMatchReport {
  matchId: string;
  scheduledAtUtc: string;
  status: MatchStatus;
  homeTeam: PublicTeam;
  awayTeam: PublicTeam;
  homeScore: number;
  awayScore: number;
  isMvp: boolean;
  events: PlayerEvent[];
}

export interface PlayerEventsResponse {
  playerId: string;
  /** Del partido mas reciente al mas antiguo. */
  matches: PlayerMatchReport[];
}

/* ------------------------------------------------------------------ */
/* Noticias                                                            */
/* ------------------------------------------------------------------ */

export interface NewsPost {
  id: string;
  tournamentId?: string;
  authorUserId?: string;
  title: string;
  slug: string;
  category: string;
  summary: string;
  bodyMd: string;
  isPinned: boolean;
  isPublished: boolean;
  publishedAtUtc?: string | null;
  createdAtUtc: string;
  updatedAtUtc: string;
}

/* ------------------------------------------------------------------ */
/* Autenticacion                                                       */
/* ------------------------------------------------------------------ */

export type Role = 'ADMIN' | 'REFEREE' | 'CAPTAIN';

export interface TokenResponse {
  accessToken: string;
  refreshToken?: string;
  tokenType: string;
  expiresIn: number;
  role: Role;
  userId?: string;
  fullName?: string;
}

export interface CaptainLoginResponse {
  accessToken: string;
  tokenType: string;
  expiresIn: number;
  teamId: string;
  tournamentId: string;
  teamName: string;
}

export interface CaptainTeam {
  id: string;
  tournamentId: string;
  name: string;
  urbanization: string;
  colorHex: string;
  captainName: string;
  accessCode: string;
}

export interface CaptainPlayer {
  id: string;
  teamId: string;
  fullName: string;
  jerseyNumber: number;
  isGoalkeeper: boolean;
  isCaptain: boolean;
}

export interface CaptainRoster {
  team: CaptainTeam;
  players: CaptainPlayer[];
  registrationDeadlineUtc: string;
  registrationOpen: boolean;
  maxPlayers: number;
  minPlayers: number;
}

export interface RedeemInvitationResponse {
  teamId: string;
  tournamentId: string;
  teamName: string;
  accessCode: string;
  captain: CaptainPlayer;
}

/* ------------------------------------------------------------------ */
/* Administracion                                                      */
/* ------------------------------------------------------------------ */

export interface AdminTournamentList {
  items: Tournament[];
  total: number;
}

export interface Invitation {
  id: string;
  token: string;
  urbanization: string;
  status: 'AVAILABLE' | 'REDEEMED' | 'REVOKED' | string;
  redeemedAtUtc?: string;
  createdAtUtc: string;
}

export interface InvitationList {
  items: Invitation[];
  total: number;
}

export interface AdminMatch {
  id: string;
  tournamentId: string;
  phase: string;
  scheduledAtUtc: string;
  status: MatchStatus;
  homeTeamId: string;
  awayTeamId: string;
  homeScore: number;
  awayScore: number;
  homeFoulsPeriod: number;
  awayFoulsPeriod: number;
  homeTimeoutsPeriod: number;
  awayTimeoutsPeriod: number;
  mvpPlayerId?: string;
  clockPeriod: number;
  clockIsRunning: boolean;
  clockStartedAtUtc?: string;
  clockAccumulatedMs: number;
  stateVersion: number;
  clockOperatorDeviceId?: string;
  eventsOperatorDeviceId?: string;
  createdAtUtc: string;
  updatedAtUtc: string;
}

export interface AdminMatchEvent {
  id: string;
  tournamentId: string;
  matchId: string;
  eventType: MatchEventType;
  teamId?: string;
  playerId?: string;
  period: number;
  matchMinute: number;
  elapsedMsInPeriod: number;
  metadata?: Record<string, unknown>;
  recordedByUserId?: string;
  deviceId?: string;
  occurredAtUtc: string;
  voidedAtUtc?: string;
}

export interface AdminMatchDetail {
  match: AdminMatch;
  events: AdminMatchEvent[];
}

export interface RoundRobinResponse {
  phase: string;
  created: number;
  matchIds: string[];
}

/* ------------------------------------------------------------------ */
/* Mesa tecnica                                                        */
/* ------------------------------------------------------------------ */

export type OperatorRole = 'CLOCK' | 'EVENTS';

export type ClockCommand = 'START' | 'PAUSE' | 'SWITCH_PERIOD' | 'TIMEOUT' | 'FINISH';

export interface ClockSnapshot {
  period: number;
  isRunning: boolean;
  startedAtUtc?: string;
  accumulatedMs: number;
  elapsedMs: number;
  serverNowUtc: string;
}

export interface MatchSnapshot {
  matchId: string;
  tournamentId: string;
  status: MatchStatus;
  stateVersion: number;
  homeTeamId: string;
  awayTeamId: string;
  homeScore: number;
  awayScore: number;
  homeFoulsPeriod: number;
  awayFoulsPeriod: number;
  homeTimeoutsPeriod: number;
  awayTimeoutsPeriod: number;
  mvpPlayerId?: string;
  clock: ClockSnapshot;
}

export interface EventSnapshot {
  eventId: string;
  eventType: MatchEventType;
  teamId?: string;
  playerId?: string;
  period: number;
  matchMinute: number;
  elapsedMsInPeriod: number;
  metadata?: Record<string, unknown>;
  voidedAtUtc?: string;
}

export interface CommandResponse {
  match: MatchSnapshot;
  event?: EventSnapshot;
  applied: boolean;
  duplicate?: boolean;
  stateVersion: number;
}

export interface ClaimResponse {
  match: MatchSnapshot;
  operatorRole: OperatorRole;
  deviceId: string;
}

export type SyncStatus = 'APPLIED' | 'REJECTED_CONFLICT' | 'REJECTED_MATCH_FINISHED';

export interface SyncMutationResult {
  clientMutationId: string;
  status: SyncStatus;
  stateVersion: number;
  duplicate?: boolean;
  message?: string;
}

export interface SyncResponse {
  results: SyncMutationResult[];
}

/* ------------------------------------------------------------------ */
/* Peticiones de la mesa                                              */
/* ------------------------------------------------------------------ */

export interface ClaimRequest {
  operatorRole: OperatorRole;
  deviceId: string;
}

export interface ClockCommandRequest {
  command: ClockCommand;
  clientMutationId: string;
  operatorRole: OperatorRole;
  deviceId: string;
  clientOccurredAtMs: number;
  localMatchElapsedMs: number;
  teamId?: string;
  mvpPlayerId?: string;
}

export interface AddEventRequest {
  eventType: MatchEventType;
  clientMutationId: string;
  operatorRole: OperatorRole;
  deviceId: string;
  clientOccurredAtMs: number;
  localMatchElapsedMs: number;
  teamId: string;
  playerId?: string;
}

export interface UndoEventRequest {
  clientMutationId: string;
  operatorRole: OperatorRole;
  deviceId: string;
  clientOccurredAtMs: number;
}

export interface SyncMutation {
  clientMutationId: string;
  command: string;
  operatorRole: OperatorRole;
  deviceId: string;
  clientOccurredAtMs: number;
  localMatchElapsedMs: number;
  teamId?: string;
  playerId?: string;
  eventId?: string;
  mvpPlayerId?: string;
}

export interface SyncRequest {
  mutations: SyncMutation[];
}
