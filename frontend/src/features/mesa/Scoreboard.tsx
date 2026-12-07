import { useLocalSnapshot } from '@/features/mesa/useMesaView';
import { useMesaStore } from '@/features/mesa/store';
import { useClockSkew } from '@/shared/store/clock';
import { LiveClockDisplay } from '@/shared/ui/LiveClockDisplay';
import { cn } from '@/shared/utils/cn';

/**
 * Marcador fijo de la consola.
 *
 * Ocupa la parte superior de la pantalla y no se desplaza: el operador
 * tiene que ver el marcador sin mover la vista.
 */
export function Scoreboard() {
  const snapshot = useLocalSnapshot();
  const homeName = useMesaStore((s) => s.homeTeamName);
  const awayName = useMesaStore((s) => s.awayTeamName);
  const rules = useMesaStore((s) => s.rules);
  const skewMs = useClockSkew((s) => s.skewMs);

  const homeFouls = snapshot.homeFoulsPeriod;
  const awayFouls = snapshot.awayFoulsPeriod;
  const limit = rules.accumulatedFoulsLimit;

  return (
    <section className="sticky top-0 z-30 border-b border-pitch-700 bg-pitch-950/95 backdrop-blur">
      <div className="mx-auto flex max-w-6xl items-stretch gap-2 px-3 py-2 sm:gap-4 sm:px-4 sm:py-3">
        <TeamSide
          side="home"
          name={homeName}
          score={snapshot.homeScore}
          fouls={homeFouls}
          timeouts={snapshot.homeTimeoutsPeriod}
          maxTimeouts={rules.timeoutsPerHalf}
          foulLimit={limit}
        />

        <div className="flex min-w-[104px] flex-col items-center justify-center gap-1">
          <LiveClockDisplay
            size="xl"
            showRunningDot
            clock={{
              isRunning: snapshot.clock.isRunning,
              accumulatedMs: snapshot.clock.accumulatedMs,
              startedAtUtc: snapshot.clock.startedAtUtc,
              clockSkewMs: skewMs,
            }}
          />
          <span className="rounded-full bg-pitch-800 px-2 py-0.5 text-[11px] font-medium text-slate-300">
            {snapshot.clock.period === 2 ? '2° Tiempo' : '1° Tiempo'}
          </span>
          {snapshot.status === 'FINISHED' ? (
            <span className="rounded-full bg-pitch-800 px-2 py-0.5 text-[11px] font-semibold text-slate-200">
              FINALIZADO
            </span>
          ) : null}
        </div>

        <TeamSide
          side="away"
          name={awayName}
          score={snapshot.awayScore}
          fouls={awayFouls}
          timeouts={snapshot.awayTimeoutsPeriod}
          maxTimeouts={rules.timeoutsPerHalf}
          foulLimit={limit}
        />
      </div>
    </section>
  );
}

function TeamSide({
  name,
  score,
  fouls,
  timeouts,
  maxTimeouts,
  foulLimit,
  side,
}: {
  name: string;
  score: number;
  fouls: number;
  timeouts: number;
  maxTimeouts: number;
  foulLimit: number;
  side: 'home' | 'away';
}) {
  const foulWarning = fouls >= foulLimit;

  return (
    <div className="flex min-w-0 flex-1 flex-col justify-center gap-1">
      <p className="truncate text-center text-sm font-semibold text-slate-100 sm:text-base">
        {name}
      </p>
      <p
        data-testid={`score-${side}`}
        className="tabular text-center text-4xl leading-none font-bold text-emerald-400 sm:text-5xl"
      >
        {score}
      </p>
      <div className="flex items-center justify-center gap-2 text-[11px]">
        <span
          className={cn(
            'tabular rounded px-1.5 py-0.5',
            foulWarning
              ? 'bg-amber-500/20 font-semibold text-amber-300'
              : 'bg-pitch-800 text-slate-400',
          )}
          title={`Faltas acumuladas del periodo (limite ${foulLimit})`}
        >
          FALTAS {fouls}/{foulLimit}
        </span>
        <span
          className="tabular rounded bg-pitch-800 px-1.5 py-0.5 text-slate-400"
          title={`Timeouts usados del periodo (limite ${maxTimeouts})`}
        >
          TA {timeouts}/{maxTimeouts}
        </span>
      </div>
    </div>
  );
}
