import { useDeferredValue, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Search, ShieldAlert } from 'lucide-react';
import { getPlayers, getSchedule } from '@/shared/api/public';
import { Badge, EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { cn } from '@/shared/utils/cn';

/**
 * Directorio oficial de jugadores.
 *
 * Busqueda por nombre o dorsal y filtro por equipo. El estado
 * disciplinario (`isSuspended`) se destaca visualmente: un jugador
 * suspendido no puede jugar.
 */
export function PlayersDirectory({ slug }: { slug: string }) {
  const [search, setSearch] = useState('');
  const [teamId, setTeamId] = useState('');
  const deferredSearch = useDeferredValue(search);

  const schedule = useQuery({
    queryKey: ['schedule', slug],
    queryFn: () => getSchedule(slug),
    enabled: Boolean(slug),
  });

  const players = useQuery({
    queryKey: ['players', slug, teamId, deferredSearch],
    queryFn: () =>
      getPlayers(slug, {
        teamId: teamId || undefined,
        q: deferredSearch || undefined,
        limit: 100,
      }),
    enabled: Boolean(slug),
  });

  const teams = useMemo(() => {
    const map = new Map<string, string>();
    for (const m of schedule.data?.matches ?? []) {
      map.set(m.homeTeam.id, m.homeTeam.name);
      map.set(m.awayTeam.id, m.awayTeam.name);
    }
    return [...map.entries()].map(([id, name]) => ({ id, name }));
  }, [schedule.data]);

  const list = players.data?.data.players ?? [];
  const total = players.data?.meta?.page.total ?? list.length;

  return (
    <div>
      <div className="mb-4 flex flex-col gap-2 sm:flex-row">
        <label className="relative flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-500" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Buscar por nombre o dorsal"
            className="h-10 w-full rounded-lg border border-pitch-600 bg-pitch-900 pr-3 pl-9 text-sm text-slate-100 placeholder:text-slate-500 focus:border-emerald-500 focus:outline-none"
          />
        </label>
        <select
          value={teamId}
          onChange={(e) => setTeamId(e.target.value)}
          className="h-10 rounded-lg border border-pitch-600 bg-pitch-900 px-3 text-sm text-slate-200 focus:border-emerald-500 focus:outline-none"
        >
          <option value="">Todos los equipos</option>
          {teams.map((t) => (
            <option key={t.id} value={t.id}>
              {t.name}
            </option>
          ))}
        </select>
      </div>

      {players.isLoading ? (
        <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
          <Skeleton className="h-28" />
        </div>
      ) : list.length === 0 ? (
        <EmptyState title="Ningun jugador coincide con el filtro" />
      ) : (
        <>
          <p className="mb-3 text-xs text-slate-500">
            {total} jugador{total === 1 ? '' : 'es'} en el directorio
          </p>
          <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {list.map((p) => (
              <li key={p.playerId}>
                <div
                  className={cn(
                    'rounded-xl border p-3 transition-colors',
                    p.isSuspended
                      ? 'border-rose-500/50 bg-rose-500/5'
                      : 'border-pitch-700 bg-pitch-900 hover:border-pitch-600',
                  )}
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold text-slate-100">{p.fullName}</p>
                      <p className="truncate text-xs text-slate-400">{p.teamName}</p>
                    </div>
                    <span className="tabular grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-pitch-700 text-sm font-bold text-slate-200">
                      {p.jerseyNumber}
                    </span>
                  </div>

                  <div className="mt-2 flex flex-wrap gap-1">
                    {p.isCaptain ? <Badge tone="sky">Capitan</Badge> : null}
                    {p.isGoalkeeper ? <Badge tone="neutral">Portero</Badge> : null}
                    {p.isSuspended ? (
                      <Badge tone="rose">
                        <ShieldAlert className="h-3 w-3" /> Suspendido
                      </Badge>
                    ) : null}
                  </div>

                  <dl className="mt-3 grid grid-cols-4 gap-1 text-center">
                    <Stat label="PJ" value={p.matchesPlayed} />
                    <Stat label="GOL" value={p.goals} />
                    <Stat label="AMA" value={p.yellowCards} tone="amber" />
                    <Stat label="ROJ" value={p.redCards} tone="rose" />
                  </dl>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

function Stat({
  label,
  value,
  tone,
}: {
  label: string;
  value: number;
  tone?: 'amber' | 'rose';
}) {
  return (
    <div className="rounded-lg bg-pitch-850 py-1.5">
      <dt className="text-[10px] tracking-wide text-slate-500">{label}</dt>
      <dd
        className={cn(
          'tabular text-sm font-semibold text-slate-200',
          tone === 'amber' && value > 0 && 'text-amber-300',
          tone === 'rose' && value > 0 && 'text-rose-300',
        )}
      >
        {value}
      </dd>
    </div>
  );
}
