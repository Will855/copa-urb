import { apiFetch } from '@/shared/api/client';
import type {
  AdminMatch,
  AdminMatchDetail,
  AdminTournamentList,
  Invitation,
  InvitationList,
  NewsPost,
  RoundRobinResponse,
  Tournament,
} from '@/shared/api/types';

/** Endpoints de administracion (rol ADMIN). */

export const listAdminTournaments = () => apiFetch<AdminTournamentList>('/admin/tournaments');

export const getAdminTournament = (id: string) =>
  apiFetch<Tournament>(`/admin/tournaments/${encodeURIComponent(id)}`);

export const createAdminTournament = (input: {
  slug: string;
  name: string;
  status?: string;
  registrationDeadlineUtc: string;
  maxTeams?: number;
  minPlayers?: number;
  maxPlayers?: number;
  halfDurationMinutes?: number;
  clockType?: string;
  timeoutsPerHalf?: number;
  accumulatedFoulsLimit?: number;
  yellowCardsSuspension?: number;
  redCardPenaltyMinutes?: number;
  tiebreakers?: string[];
}) => apiFetch<Tournament>('/admin/tournaments', { method: 'POST', body: input });

export const updateTournamentConfig = (
  id: string,
  input: Partial<{
    slug: string;
    name: string;
    status: string;
    maxTeams: number;
    minPlayers: number;
    maxPlayers: number;
    registrationDeadlineUtc: string;
    halfDurationMinutes: number;
    clockType: string;
    timeoutsPerHalf: number;
    accumulatedFoulsLimit: number;
    yellowCardsSuspension: number;
    redCardPenaltyMinutes: number;
    tiebreakers: string[];
  }>,
) =>
  apiFetch<Tournament>(`/admin/tournaments/${encodeURIComponent(id)}/config`, {
    method: 'PATCH',
    body: input,
  });

export const listInvitations = (tournamentId: string) =>
  apiFetch<InvitationList>(`/admin/tournaments/${encodeURIComponent(tournamentId)}/invitations`);

export const generateInvitation = (tournamentId: string, urbanization: string) =>
  apiFetch<Invitation>(`/admin/tournaments/${encodeURIComponent(tournamentId)}/invitations`, {
    method: 'POST',
    body: { urbanization },
  });

export const listAdminMatches = (tournamentId: string) =>
  apiFetch<{ items: AdminMatch[]; total: number }>(
    `/admin/tournaments/${encodeURIComponent(tournamentId)}/matches`,
  );

export const getAdminMatch = (matchId: string) =>
  apiFetch<AdminMatchDetail>(`/admin/matches/${encodeURIComponent(matchId)}`);

export const createAdminMatch = (
  tournamentId: string,
  input: { phase?: string; scheduledAtUtc: string; homeTeamId: string; awayTeamId: string },
) =>
  apiFetch<AdminMatch>(`/admin/tournaments/${encodeURIComponent(tournamentId)}/matches`, {
    method: 'POST',
    body: input,
  });

export const generateRoundRobin = (
  tournamentId: string,
  input: { phase?: string; startsAtUtc: string; roundIntervalMinutes: number; teamIds?: string[] },
) =>
  apiFetch<RoundRobinResponse>(
    `/admin/tournaments/${encodeURIComponent(tournamentId)}/matches/round-robin`,
    { method: 'POST', body: input },
  );

export const overrideMatch = (
  matchId: string,
  input: { homeScore?: number; awayScore?: number; status?: string; reason?: string },
) =>
  apiFetch<AdminMatch>(`/admin/matches/${encodeURIComponent(matchId)}/override`, {
    method: 'PATCH',
    body: input,
  });

export const createNews = (input: {
  tournamentSlug?: string;
  title: string;
  slug?: string;
  category: string;
  summary: string;
  bodyMd: string;
  isPinned?: boolean;
  isPublished?: boolean;
}) => apiFetch<NewsPost>('/admin/news', { method: 'POST', body: input });

export const updateNews = (
  newsId: string,
  input: {
    tournamentSlug?: string;
    title?: string;
    category?: string;
    summary?: string;
    bodyMd?: string;
    isPinned?: boolean;
    isPublished?: boolean;
  },
) => apiFetch<NewsPost>(`/admin/news/${encodeURIComponent(newsId)}`, { method: 'PATCH', body: input });

export const deleteNews = (newsId: string) =>
  apiFetch<void>(`/admin/news/${encodeURIComponent(newsId)}`, { method: 'DELETE' });
