import { Link, useParams, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, CalendarDays, Trophy, Users } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { getSchedule, getStandings, getTournament, getAwards } from '@/shared/api/public';
import { Badge, Card, CardHeader, EmptyState, LiveDot, Skeleton } from '@/shared/ui/Primitives';
import { LiveClockDisplay } from '@/shared/ui/LiveClockDisplay';
import { StandingsTable } from '@/features/public/StandingsTable';
import { AwardsPanel } from '@/features/public/AwardsPanel';
import { PlayersDirectory } from '@/features/players/PlayersDirectory';
import { MatchRow } from '@/features/public/MatchRow';
import { usePublicLiveUpdates } from '@/features/public/useLiveSocket';
import { useClockSkew } from '@/shared/store/clock';
import { cn } from '@/shared/utils/cn';

type TabKey = 'partidos' | 'tabla' | 'jugadores';

const TABS: { key: TabKey; label: string }[] = [
  { key: 'partidos', label: 'En Vivo y Partidos' },
  { key: 'tabla', label: 'Tabla y Premios' },
  { key: 'jugadores', label: 'Jugadores' },
];

/**
 * Pagina publica del torneo.
 *
 * Navegacion plana: tres pestanas y un regreso al Home en un toque. El
 * espectador nunca ve controles de mesa ni de administracion.
 */
export function TournamentPage() {
  const { slug = '' } = useParams();
  const [params, setParams] = useSearchParams();
  const tab = (params.get('tab') as TabKey | null) ?? 'partidos';

  usePublicLiveUpdates(slug);

  const tournament = useQuery({
    queryKey: ['tournament', slug],
    queryFn: () => getTournament(slug),
    enabled: Boolean(slug),
  });

  const schedule = useQuery({
    queryKey: ['schedule', slug],
    queryFn: () => getSchedule(slug),
    enabled: Boolean(slug),
    refetchInterval: 10_000,
  });

  return (
    <>
      <AppHeader />
      <PageContainer>
        <Link
          to="/"
          className="mb-3 inline-flex items-center gap-1.5 text-xs text-slate-400 hover:text-slate-200"
        >
          <ArrowLeft className="h-3.5 w-3.5" /> Volver al inicio
        </Link>

        <header className="mb-5">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-2xl font-semibold tracking-tight text-slate-100">
              {tournament.data?.name ?? slug}
            </h1>
            {tournament.data ? (
              <Badge tone={tournament.data.status === 'IN_PROGRESS' ? 'emerald' : 'sky'}>
                {tournament.data.status === 'IN_PROGRESS' ? 'En curso' : tournament.data.status}
              </Badge>
            ) : null}
          </div>
          {tournament.data ? (
            <p className="mt-1 text-xs text-slate-400">
              {tournament.data.halfDurationMinutes} min por tiempo ·{' '}
              {tournament.data.timeoutsPerHalf} timeout por equipo ·{' '}
              {tournament.data.accumulatedFoulsLimit} faltas acumuladas
            </p>
          ) : null}
        </header>

        <nav className="mb-5 flex gap-1 rounded-xl border border-pitch-700 bg-pitch-900 p-1">
          {TABS.map((t) => (
            <button
              key={t.key}
              type="button"
              onClick={() => setParams({ tab: t.key })}
              className={cn(
                'flex-1 rounded-lg px-3 py-2 text-xs font-medium transition-colors sm:text-sm',
                tab === t.key
                  ? 'bg-pitch-700 text-slate-100'
                  : 'text-slate-400 hover:bg-pitch-800 hover:text-slate-200',
              )}
            >
              {t.label}
            </button>
          ))}
        </nav>

        {tab === 'partidos' ? <MatchesTab slug={slug} schedule={schedule} /> : null}
        {tab === 'tabla' ? <StandingsTab slug={slug} /> : null}
        {tab === 'jugadores' ? <PlayersTab slug={slug} /> : null}
      </PageContainer>
    </>
  );
}

function MatchesTab({
  slug,
  schedule,
}: {
  slug: string;
  schedule: ReturnType<typeof useQuery<Awaited<ReturnType<typeof getSchedule>>, Error>>;
}) {
  const skewMs = useClockSkew((s) => s.skewMs);
  const data = schedule.data;

  if (schedule.isLoading) {
    return (
      <div className="space-y-3">
        <Skeleton className="h-32" />
        <Skeleton className="h-64" />
      </div>
    );
  }

  const live = data?.liveMatch ?? null;
  const rest = (data?.matches ?? []).filter((m) => m.id !== live?.id);

  return (
    <div className="space-y-5">
      {live ? (
        <Card className="border-emerald-500/40 bg-emerald-500/5">
          <div className="mb-3 flex items-center gap-2 text-xs font-medium text-emerald-300">
            <LiveDot />
            EN VIVO
            <span className="text-slate-400">· {live.phase}</span>
          </div>
          <div className="flex items-center justify-between gap-4">
            <div className="min-w-0 flex-1 text-right">
              <p className="truncate text-lg font-semibold text-slate-100">{live.homeTeam.name}</p>
            </div>
            <p className="tabular shrink-0 text-4xl font-bold text-slate-50">
              {live.homeScore} - {live.awayScore}
            </p>
            <div className="min-w-0 flex-1">
              <p className="truncate text-lg font-semibold text-slate-100">{live.awayTeam.name}</p>
            </div>
          </div>
          <div className="mt-3 flex items-center justify-between text-xs text-slate-400">
            <span>{live.clockPeriod === 2 ? '2° Tiempo' : '1° Tiempo'}</span>
            <LiveClockDisplay
              size="md"
              clock={{
                isRunning: live.clockIsRunning,
                accumulatedMs: live.clockAccumulatedMs,
                startedAtUtc: live.clockStartedAtUtc,
                clockSkewMs: skewMs,
              }}
            />
            <Link
              to={`/${slug}/partidos/${live.id}`}
              className="text-emerald-400 hover:text-emerald-300"
            >
              Ver acta
            </Link>
          </div>
        </Card>
      ) : null}

      <Card>
        <CardHeader
          title="Calendario"
          subtitle={`${rest.length} partidos programados`}
          action={<CalendarDays className="h-4 w-4 text-slate-500" />}
        />
        {rest.length === 0 ? (
          <EmptyState title="No hay partidos programados" />
        ) : (
          <ul className="divide-y divide-pitch-700">
            {rest.map((m) => (
              <li key={m.id}>
                <MatchRow slug={slug} match={m} />
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}

function StandingsTab({ slug }: { slug: string }) {
  const standings = useQuery({
    queryKey: ['standings', slug],
    queryFn: () => getStandings(slug),
    enabled: Boolean(slug),
  });

  const awards = useQuery({
    queryKey: ['awards', slug],
    queryFn: () => getAwards(slug),
    enabled: Boolean(slug),
  });

  if (standings.isLoading) return <Skeleton className="h-72" />;

  return (
    <div className="space-y-5">
      <Card>
        <CardHeader
          title="Tabla de posiciones"
          subtitle={standings.data?.tournamentName}
          action={<Trophy className="h-4 w-4 text-purple-400" />}
        />
        <StandingsTable standings={standings.data} />
      </Card>

      <Card>
        <CardHeader title="Cuadro de honor" subtitle="Premios del torneo" />
        <AwardsPanel awards={awards.data} loading={awards.isLoading} />
      </Card>
    </div>
  );
}

function PlayersTab({ slug }: { slug: string }) {
  return (
    <Card>
      <CardHeader
        title="Directorio de jugadores"
        subtitle="Fichas, estadisticas y estado disciplinario"
        action={<Users className="h-4 w-4 text-slate-500" />}
      />
      <PlayersDirectory slug={slug} />
    </Card>
  );
}
