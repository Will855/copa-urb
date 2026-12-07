import { apiFetch, apiFetchPaged, qs } from '@/shared/api/client';
import type {
  AwardsResponse,
  HomeResponse,
  MatchDetailResponse,
  NewsPost,
  PlayersResponse,
  ScheduleResponse,
  ServerTime,
  StandingsResponse,
  Tournament,
} from '@/shared/api/types';

/** Endpoints publicos: no exigen token. */

export const getHome = () => apiFetch<HomeResponse>('/home', { auth: false });

export const getServerTime = () => apiFetch<ServerTime>('/time', { auth: false });

export const getTournament = (slug: string) =>
  apiFetch<Tournament>(`/tournaments/${encodeURIComponent(slug)}`, { auth: false });

export const getStandings = (slug: string) =>
  apiFetch<StandingsResponse>(`/tournaments/${encodeURIComponent(slug)}/standings`, { auth: false });

export const getSchedule = (slug: string) =>
  apiFetch<ScheduleResponse>(`/tournaments/${encodeURIComponent(slug)}/matches`, { auth: false });

export const getMatchDetail = (slug: string, matchId: string) =>
  apiFetch<MatchDetailResponse>(
    `/tournaments/${encodeURIComponent(slug)}/matches/${encodeURIComponent(matchId)}`,
    { auth: false },
  );

export const getPlayers = (
  slug: string,
  params: { teamId?: string; q?: string; limit?: number; offset?: number } = {},
) =>
  apiFetchPaged<PlayersResponse>(
    `/tournaments/${encodeURIComponent(slug)}/players${qs(params)}`,
    { auth: false },
  );

export const getAwards = (slug: string) =>
  apiFetch<AwardsResponse>(`/tournaments/${encodeURIComponent(slug)}/awards`, { auth: false });

export const getNews = (params: {
  tournamentSlug?: string;
  category?: string;
  limit?: number;
  offset?: number;
} = {}) => apiFetchPaged<NewsPost[]>(`/news${qs(params)}`, { auth: false });
