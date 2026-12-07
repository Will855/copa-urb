import { apiFetch } from '@/shared/api/client';
import type { CaptainPlayer, CaptainRoster, RedeemInvitationResponse } from '@/shared/api/types';

/** Flujo de capitan: canje de invitacion y gestion de plantilla. */

export const redeemInvitation = (input: {
  token: string;
  teamName: string;
  urbanization: string;
  colorHex: string;
  captainName: string;
  captainPin: string;
}) =>
  apiFetch<RedeemInvitationResponse>('/invitations/redeem', {
    method: 'POST',
    auth: false,
    body: input,
  });

export const getCaptainTeam = () => apiFetch<CaptainRoster>('/captain/team');

export const createCaptainPlayer = (input: {
  fullName: string;
  jerseyNumber: number;
  isGoalkeeper: boolean;
}) => apiFetch<CaptainPlayer>('/captain/players', { method: 'POST', body: input });

export const updateCaptainPlayer = (
  playerId: string,
  input: { fullName?: string; jerseyNumber?: number; isGoalkeeper?: boolean; isCaptain?: boolean },
) =>
  apiFetch<CaptainPlayer>(`/captain/players/${encodeURIComponent(playerId)}`, {
    method: 'PATCH',
    body: input,
  });

export const deleteCaptainPlayer = (playerId: string) =>
  apiFetch<void>(`/captain/players/${encodeURIComponent(playerId)}`, { method: 'DELETE' });
