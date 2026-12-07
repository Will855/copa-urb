import { useMemo, useState } from 'react';
import { Users } from 'lucide-react';
import { useRosters } from '@/features/players/api';
import { buildLineup, type LineupSlot } from '@/features/players/formation';
import { Court, slotPosition, type CourtOrientation } from '@/features/players/Court';
import { EmptySlot, PitchToken } from '@/features/players/PitchToken';
import { PlayerSheet } from '@/features/players/PlayerSheet';
import { EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { useMediaQuery } from '@/shared/utils/useMediaQuery';
import { cn } from '@/shared/utils/cn';

/**
 * Plantilla de un equipo sobre la cancha.
 *
 * Arriba se elige el equipo; en la cancha van los cinco de la formacion
 * con su dorsal y su nombre; debajo, los suplentes en fila. Al tocar
 * cualquier ficha se abre la ficha del jugador con lo reportado en los
 * partidos.
 */
export function PitchRoster({ slug }: { slug: string }) {
  const { teams, isLoading, isError } = useRosters(slug);
  const [teamId, setTeamId] = useState<string | null>(null);
  const [selectedId, setSelectedId] = useState<string | null>(null);

  // En pantallas anchas la cancha se dibuja en horizontal (como en las
  // graficas de television); en movil, en vertical.
  const wide = useMediaQuery('(min-width: 768px)');
  const orientation: CourtOrientation = wide ? 'landscape' : 'portrait';

  const team = useMemo(
    () => teams.find((t) => t.teamId === teamId) ?? teams[0] ?? null,
    [teams, teamId],
  );

  const lineup = useMemo(() => buildLineup(team?.players ?? []), [team]);

  const selected = useMemo(
    () => team?.players.find((p) => p.playerId === selectedId) ?? null,
    [team, selectedId],
  );

  if (isLoading) {
    return (
      <div className="space-y-3">
        <Skeleton className="h-10 w-full" />
        <Skeleton className="h-[520px] w-full" />
      </div>
    );
  }

  if (isError || teams.length === 0) {
    return (
      <EmptyState
        title="Todavia no hay plantillas cargadas"
        hint="Los equipos aparecen cuando sus capitanes canjean la invitacion."
        icon={<Users className="h-6 w-6" />}
      />
    );
  }

  const selectTeam = (id: string) => {
    setTeamId(id);
    setSelectedId(null);
  };

  return (
    <div>
      {/* Selector de equipo */}
      <div
        className="mb-4 flex flex-wrap gap-1.5"
        role="group"
        aria-label="Elegir equipo"
      >
        {teams.map((t) => {
          const active = t.teamId === team?.teamId;
          return (
            <button
              key={t.teamId}
              type="button"
              aria-pressed={active}
              onClick={() => selectTeam(t.teamId)}
              className={cn(
                'rounded-full border px-3 py-1.5 text-xs font-medium transition-colors',
                active
                  ? 'border-emerald-500/60 bg-emerald-500/15 text-emerald-200'
                  : 'border-pitch-600 bg-pitch-900 text-slate-300 hover:border-pitch-500 hover:text-slate-100',
              )}
            >
              {t.teamName}
              <span className="tabular ml-1.5 text-[10px] text-slate-500">
                {t.players.length}
              </span>
            </button>
          );
        })}
      </div>

      {/* Cancha */}
      <div
        className={cn(
          'mx-auto w-full',
          orientation === 'portrait'
            ? 'max-w-[min(100%,calc(70dvh*0.519))]'
            : 'max-w-3xl',
        )}
      >
        <Court orientation={orientation}>
          {lineup.starters.map((slot) => (
            <div
              key={slot.id}
              className="absolute -translate-x-1/2 -translate-y-1/2"
              style={slotPosition(slot, orientation)}
            >
              {slot.player ? (
                <PitchToken player={slot.player} onSelect={(p) => setSelectedId(p.playerId)} />
              ) : (
                <EmptySlot label={slot.label} />
              )}
            </div>
          ))}

          {lineup.starters.map((slot) => (
            <LineLabel key={`label-${slot.id}`} slot={slot} orientation={orientation} />
          ))}
        </Court>
      </div>

      {/* Suplentes */}
      <section className="mt-5">
        <h3 className="mb-2 text-xs font-semibold tracking-wide text-slate-400 uppercase">
          Suplentes{' '}
          <span className="tabular text-slate-500">({lineup.bench.length})</span>
        </h3>
        {lineup.bench.length === 0 ? (
          <p className="text-xs text-slate-500">
            Sin suplentes: la plantilla tiene exactamente cinco jugadores.
          </p>
        ) : (
          <ul className="flex flex-wrap justify-center gap-2 sm:justify-start">
            {lineup.bench.map((p) => (
              <li key={p.playerId}>
                <PitchToken
                  player={p}
                  size="bench"
                  onSelect={(player) => setSelectedId(player.playerId)}
                />
              </li>
            ))}
          </ul>
        )}
      </section>

      <details className="mt-4 text-[11px] text-slate-500">
        <summary className="cursor-pointer hover:text-slate-300">
          Formacion 1-2-2 estimada
        </summary>
        <p className="mt-1 max-w-prose leading-relaxed">
          La API no informa la posicion de cada jugador. El portero es el que esta marcado como
          tal; los cuatro de campo se ordenan por partidos jugados y, a igualdad, por dorsal. Los
          suspendidos no entran en la cancha.
        </p>
      </details>

      <PlayerSheet
        slug={slug}
        player={selected}
        onClose={() => setSelectedId(null)}
      />
    </div>
  );
}

/** Nombre de la linea (portero, fijos, alas) en el borde de la cancha. */
function LineLabel({
  slot,
  orientation,
}: {
  slot: LineupSlot;
  orientation: CourtOrientation;
}) {
  const { left, top } = slotPosition(slot, orientation);
  const isFirstOfLine = slot.id === 'GK' || slot.id === 'DEF-L' || slot.id === 'FWD-L';
  if (!isFirstOfLine) return null;

  const text = slot.role === 'GK' ? 'Portero' : slot.role === 'DEF' ? 'Fijos' : 'Alas';

  return (
    <span
      className="pointer-events-none absolute text-[9px] font-semibold tracking-widest text-emerald-200/45 uppercase"
      style={
        orientation === 'portrait'
          ? { left: '2%', top, transform: 'translateY(-50%)' }
          : { left, bottom: '5%', transform: 'translateX(-50%)' }
      }
    >
      {text}
    </span>
  );
}
