import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  ArrowRight,
  Eye,
  Gavel,
  Newspaper,
  ShieldCheck,
  Swords,
  Users,
} from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { getHome } from '@/shared/api/public';
import { Badge, Card, CardHeader, EmptyState, LiveDot, Skeleton } from '@/shared/ui/Primitives';
import { formatDateTime } from '@/shared/utils/format';

/**
 * Portal Home.
 *
 * Tres bloques de contenido y un enrutador por rol. El espectador ve
 * primero lo que esta pasando; el acceso a las zonas operativas esta en
 * el boton discreto "Acceso Roles" de la cabecera.
 */
export function HomePage() {
  const { data, isLoading, isError } = useQuery({
    queryKey: ['home'],
    queryFn: getHome,
    refetchInterval: 10_000,
  });

  return (
    <>
      <AppHeader />
      <PageContainer>
        <section className="mb-8">
          <h1 className="text-2xl font-semibold tracking-tight text-slate-100">
            Copas de futsal entre urbanizaciones
          </h1>
          <p className="mt-1 text-sm text-slate-400">
            Sigue los partidos en vivo, consulta la tabla y encuentra los premios de cada torneo.
          </p>
        </section>

        {isError ? (
          <Card className="mb-8 border-rose-500/40">
            <p className="text-sm text-rose-200">
              No se pudo contactar con el servidor. Revisa la conexion e intentalo de nuevo.
            </p>
          </Card>
        ) : null}

        {/* Bloque 1: en vivo ahora */}
        <section className="mb-8">
          <CardHeader title="En vivo ahora" subtitle="Partidos en curso en todos los torneos" />
          {isLoading ? (
            <div className="grid gap-3 sm:grid-cols-2">
              <Skeleton className="h-28" />
              <Skeleton className="h-28" />
            </div>
          ) : (data?.liveMatches.length ?? 0) === 0 ? (
            <EmptyState
              title="Ahora mismo no hay partidos en vivo"
              hint="Cuando arranque un partido, aparecera aqui con su marcador en tiempo real."
              icon={<Eye className="h-6 w-6" />}
            />
          ) : (
            <div className="grid gap-3 sm:grid-cols-2">
              {data!.liveMatches.map((m) => (
                <Link
                  key={m.matchId}
                  to={`/${m.tournament.slug}/partidos/${m.matchId}`}
                  className="rounded-2xl border border-emerald-500/40 bg-emerald-500/5 p-4 transition-colors hover:border-emerald-400/70"
                >
                  <div className="mb-2 flex items-center gap-2 text-xs text-emerald-300">
                    <LiveDot />
                    <span className="font-medium">EN VIVO</span>
                    <span className="text-slate-400">· {m.tournament.name}</span>
                  </div>
                  <div className="flex items-center justify-between gap-3">
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-semibold text-slate-100">
                        {m.homeTeam.name}
                      </p>
                      <p className="truncate text-sm font-semibold text-slate-100">
                        {m.awayTeam.name}
                      </p>
                    </div>
                    <div className="text-right">
                      <p className="tabular text-2xl font-bold text-slate-50">
                        {m.homeScore} - {m.awayScore}
                      </p>
                      <p className="text-xs text-amber-300">
                        {m.periodLabel} · {m.clock.display}
                      </p>
                    </div>
                  </div>
                </Link>
              ))}
            </div>
          )}
        </section>

        {/* Bloque 2: torneos */}
        <section className="mb-8">
          <CardHeader title="Torneos activos" subtitle="Inscripciones y calendario" />
          {isLoading ? (
            <div className="grid gap-3 sm:grid-cols-2">
              <Skeleton className="h-44" />
              <Skeleton className="h-44" />
            </div>
          ) : (data?.tournaments.length ?? 0) === 0 ? (
            <EmptyState title="Todavia no hay torneos publicados" icon={<Swords className="h-6 w-6" />} />
          ) : (
            <div className="grid gap-3 sm:grid-cols-2">
              {data!.tournaments.map((t) => (
                <Card key={t.id}>
                  <div className="mb-2 flex items-start justify-between gap-2">
                    <h3 className="text-base font-semibold text-slate-100">{t.name}</h3>
                    <Badge tone={t.status === 'IN_PROGRESS' ? 'emerald' : 'sky'}>{t.statusLabel}</Badge>
                  </div>

                  <dl className="mb-4 grid grid-cols-2 gap-x-3 gap-y-1 text-xs text-slate-400">
                    <div>
                      <dt className="text-slate-500">Equipos</dt>
                      <dd className="tabular text-slate-200">
                        {t.registeredTeams}/{t.maxTeams}
                      </dd>
                    </div>
                    <div>
                      <dt className="text-slate-500">Cupos libres</dt>
                      <dd className="tabular text-slate-200">{t.freeSlots}</dd>
                    </div>
                    <div className="col-span-2">
                      <dt className="text-slate-500">Cierre de inscripciones</dt>
                      <dd className="text-slate-200">{formatDateTime(t.registrationDeadlineUtc)}</dd>
                    </div>
                    <div className="col-span-2">
                      <dt className="text-slate-500">Inicio</dt>
                      <dd className="text-slate-200">{formatDateTime(t.startsAtUtc)}</dd>
                    </div>
                  </dl>

                  <div className="flex flex-wrap gap-2">
                    <Link to={`/${t.slug}`}>
                      <ButtonLink tone="primary">Ver tabla y partidos</ButtonLink>
                    </Link>
                    <Link to={`/${t.slug}/jugadores`}>
                      <ButtonLink tone="secondary">Jugadores</ButtonLink>
                    </Link>
                    <Link to={`/${t.slug}?tab=partidos`}>
                      <ButtonLink tone="ghost">Calendario</ButtonLink>
                    </Link>
                  </div>
                </Card>
              ))}
            </div>
          )}
        </section>

        {/* Bloque 3: noticias */}
        <section className="mb-8">
          <CardHeader
            title="Noticias y comunicados"
            subtitle="Avisos de jornada, sanciones y apertura de inscripciones"
            action={
              <Link
                to="/noticias"
                className="inline-flex items-center gap-1 text-xs font-medium text-emerald-400 hover:text-emerald-300"
              >
                Ver todas <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            }
          />
          {isLoading ? (
            <div className="grid gap-3 sm:grid-cols-3">
              <Skeleton className="h-28" />
              <Skeleton className="h-28" />
              <Skeleton className="h-28" />
            </div>
          ) : (data?.news.length ?? 0) === 0 ? (
            <EmptyState title="Sin noticias publicadas" icon={<Newspaper className="h-6 w-6" />} />
          ) : (
            <div className="grid gap-3 sm:grid-cols-3">
              {data!.news.map((n) => (
                <Card key={n.id}>
                  <div className="mb-1 flex items-center gap-2">
                    <Badge tone="neutral">{n.category}</Badge>
                    {n.isPinned ? <Badge tone="amber">Fijada</Badge> : null}
                  </div>
                  <h3 className="text-sm font-semibold text-slate-100">{n.title}</h3>
                  <p className="mt-1 line-clamp-3 text-xs text-slate-400">{n.summary}</p>
                </Card>
              ))}
            </div>
          )}
        </section>

        {/* Bloque 4: enrutador por rol */}
        <section>
          <CardHeader title="Como entrar" subtitle="Elige el rol con el que vas a operar" />
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <RoleCard
              icon={<Eye />}
              title="Visores"
              description="Sigue los partidos, la tabla y los premios. Sin cuenta."
              to="/"
            />
            <RoleCard
              icon={<Users />}
              title="Jugadores"
              description="Consulta fichas, estadisticas y estado disciplinario."
              to={data?.tournaments[0] ? `/${data.tournaments[0].slug}/jugadores` : '/'}
            />
            <RoleCard
              icon={<ShieldCheck />}
              title="Capitanes"
              description="Canjea tu invitacion y administra la plantilla de tu equipo."
              to={data?.tournaments[0] ? `/${data.tournaments[0].slug}/capitan` : '/'}
            />
            <RoleCard
              icon={<Gavel />}
              title="Arbitro / Mesa"
              description="Consola de mesa tecnica: reloj, eventos y control del partido."
              to="/login"
            />
          </div>
        </section>
      </PageContainer>
    </>
  );
}

function RoleCard({
  icon,
  title,
  description,
  to,
}: {
  icon: React.ReactNode;
  title: string;
  description: string;
  to: string;
}) {
  return (
    <Link to={to}>
      <Card className="h-full transition-colors hover:border-pitch-500">
        <span className="mb-2 inline-flex h-9 w-9 items-center justify-center rounded-lg bg-pitch-700 text-emerald-400 [&>svg]:h-5 [&>svg]:w-5">
          {icon}
        </span>
        <h3 className="text-sm font-semibold text-slate-100">{title}</h3>
        <p className="mt-1 text-xs text-slate-400">{description}</p>
      </Card>
    </Link>
  );
}

function ButtonLink({ tone, children }: { tone: 'primary' | 'secondary' | 'ghost'; children: React.ReactNode }) {
  const tones = {
    primary: 'bg-emerald-500 text-pitch-950 hover:bg-emerald-400',
    secondary: 'bg-pitch-800 text-slate-100 hover:bg-pitch-700 border border-pitch-600',
    ghost: 'text-slate-300 hover:bg-pitch-800',
  } as const;
  return (
    <span
      className={`inline-flex h-9 items-center rounded-lg px-3 text-xs font-medium ${tones[tone]}`}
    >
      {children}
    </span>
  );
}
