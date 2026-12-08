import { useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Share2 } from 'lucide-react';

import { AppHeader, PageContainer } from '@/app/AppHeader';
import { getMatchDetail, getPlayers } from '@/shared/api/public';
import { Badge, Card, CardHeader, EmptyState, LiveDot, Skeleton } from '@/shared/ui/Primitives';
import { SmartBack } from '@/shared/ui/SmartBack';
import { LiveClockDisplay } from '@/shared/ui/LiveClockDisplay';
import { useClockSkew } from '@/shared/store/clock';
import { usePublicLiveUpdates } from '@/features/public/useLiveSocket';
import { formatDateTime, matchStatusLabel } from '@/shared/utils/format';
import { EVENT_LABEL } from '@/features/mesa/acta';
import { cn } from '@/shared/utils/cn';

const EVENT_STYLE: Record<string, string> = {
  GOAL: 'border-pitch-500/40 bg-pitch-500/10 text-pitch-300',
  FOUL: 'border-amber-500/40 bg-amber-500/10 text-amber-200',
  YELLOW: 'border-amber-400/50 bg-amber-400/10 text-amber-200',
  RED: 'border-rose-500/50 bg-rose-500/10 text-rose-200',
};

/** Detalle compartible de un partido: marcador, linea de tiempo y MVP. */
export function MatchDetailPage() {
  const { slug = '', matchId = '' } = useParams();
  const skewMs = useClockSkew((s) => s.skewMs);

  usePublicLiveUpdates(slug);

  const detail = useQuery({
    queryKey: ['match', slug, matchId],
    queryFn: () => getMatchDetail(slug, matchId),
    enabled: Boolean(slug && matchId),
    refetchInterval: 10_000,
  });

  const players = useQuery({
    queryKey: ['players', slug, '', ''],
    queryFn: () => getPlayers(slug, { limit: 200 }),
    enabled: Boolean(slug),
  });

  const match = detail.data?.match;
  const events = detail.data?.events ?? [];
  const playerName = (id?: string) =>
    id ? players.data?.data.players.find((p) => p.playerId === id)?.fullName : undefined;

  const mvp = playerName(match?.mvpPlayerId);

  return (
    <>
      <AppHeader />
      <PageContainer className="max-w-3xl">
        <div className="mb-4 flex items-center justify-between gap-3">
          <SmartBack to={`/${slug}`} label="Volver al torneo" />
          <button
            type="button"
            onClick={() => void navigator.clipboard?.writeText(window.location.href)}
            className="inline-flex items-center gap-1.5 rounded-lg border border-pitch-600 px-3 py-1.5 text-xs text-ink-200 hover:text-ink-100"
          >
            <Share2 className="h-3.5 w-3.5" /> Compartir
          </button>
        </div>

        {detail.isLoading ? (
          <Skeleton className="h-64" />
        ) : !match ? (
          <EmptyState title="No encontramos ese partido" hint="El enlace puede haber cambiado." />
        ) : (
          <div className="space-y-5">
            <Card>
              <div className="mb-3 flex items-center justify-between text-xs">
                <span className="text-ink-300">{formatDateTime(match.scheduledAtUtc)}</span>
                {match.status === 'LIVE' ? (
                  <span className="inline-flex items-center gap-1.5 text-pitch-300">
                    <LiveDot /> EN VIVO
                  </span>
                ) : (
                  <Badge tone="neutral">{matchStatusLabel(match.status)}</Badge>
                )}
              </div>

              <div className="flex items-center justify-between gap-3">
                <div className="min-w-0 flex-1 text-right">
                  <p className="truncate text-lg font-semibold text-ink-100">
                    {match.homeTeam.name}
                  </p>
                </div>
                <p className="tabular shrink-0 text-4xl font-bold text-ink-100">
                  {match.homeScore} - {match.awayScore}
                </p>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-lg font-semibold text-ink-100">
                    {match.awayTeam.name}
                  </p>
                </div>
              </div>

              <div className="mt-4 flex items-center justify-center gap-3 text-xs text-ink-300">
                <span>{match.clockPeriod === 2 ? '2° Tiempo' : '1° Tiempo'}</span>
                <LiveClockDisplay
                  size="md"
                  clock={{
                    isRunning: match.clockIsRunning,
                    accumulatedMs: match.clockAccumulatedMs,
                    startedAtUtc: match.clockStartedAtUtc,
                    clockSkewMs: skewMs,
                  }}
                />
              </div>

              {mvp ? (
                <p className="mt-4 rounded-lg bg-purple-500/10 px-3 py-2 text-center text-xs text-purple-200">
                  MVP: <span className="font-semibold">{mvp}</span>
                </p>
              ) : null}
            </Card>

            <Card>
              <CardHeader title="Linea de tiempo" subtitle={`${events.length} eventos`} />
              {events.length === 0 ? (
                <EmptyState title="Todavia no hay eventos registrados" />
              ) : (
                <ol className="space-y-2">
                  {events.map((e) => (
                    <li
                      key={e.id}
                      className={cn(
                        'flex items-center gap-3 rounded-lg border px-3 py-2',
                        EVENT_STYLE[e.eventType] ?? 'border-pitch-700 bg-pitch-900 text-ink-200',
                        // Los eventos anulados se muestran tachados: el
                        // "Deshacer" deja rastro de auditoria.
                        e.voidedAtUtc && 'opacity-60 line-through',
                      )}
                    >
                      <span className="tabular w-10 shrink-0 text-xs font-semibold">
                        {e.matchMinute}'
                      </span>
                      <span className="shrink-0 text-xs font-medium uppercase tracking-wide">
                        {EVENT_LABEL[e.eventType] ?? e.eventType}
                      </span>
                      <span className="min-w-0 flex-1 truncate text-xs">
                        {e.teamName}
                        {e.playerId ? ` · ${playerName(e.playerId) ?? 'Jugador'}` : ''}
                      </span>
                      {e.voidedAtUtc ? <Badge tone="rose">Anulado</Badge> : null}
                    </li>
                  ))}
                </ol>
              )}
            </Card>
          </div>
        )}
      </PageContainer>
    </>
  );
}
