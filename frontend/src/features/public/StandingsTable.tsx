import type { StandingsResponse } from '@/shared/api/types';
import { tiebreakerLabel } from '@/shared/utils/format';
import { cn } from '@/shared/utils/cn';

/**
 * Tabla de posiciones.
 *
 * Se muestra el orden en que se aplicaron los criterios de desempate: es
 * la unica forma de que el usuario entienda por que un equipo esta encima
 * de otro con los mismos puntos.
 */
export function StandingsTable({ standings }: { standings?: StandingsResponse }) {
  if (!standings || standings.rows.length === 0) {
    return (
      <p className="py-6 text-center text-sm text-slate-500">
        Todavia no hay resultados: la tabla se arma cuando se juega la primera jornada.
      </p>
    );
  }

  return (
    <>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[540px] text-sm">
          <thead>
            <tr className="border-b border-pitch-700 text-left text-[11px] uppercase tracking-wide text-slate-500">
              <th className="py-2 pr-2 font-medium">#</th>
              <th className="py-2 pr-2 font-medium">Equipo</th>
              <th className="py-2 pr-2 text-center font-medium">PJ</th>
              <th className="py-2 pr-2 text-center font-medium">G</th>
              <th className="py-2 pr-2 text-center font-medium">E</th>
              <th className="py-2 pr-2 text-center font-medium">P</th>
              <th className="py-2 pr-2 text-center font-medium">GF</th>
              <th className="py-2 pr-2 text-center font-medium">GC</th>
              <th className="py-2 pr-2 text-center font-medium">DG</th>
              <th className="py-2 pr-2 text-center font-medium">FP</th>
              <th className="py-2 text-center font-medium">Pts</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-pitch-800">
            {standings.rows.map((row) => (
              <tr key={row.teamId} className="hover:bg-pitch-900/60">
                <td className="py-2.5 pr-2">
                  <span
                    className={cn(
                      'tabular inline-grid h-6 w-6 place-items-center rounded-md text-xs font-semibold',
                      row.position === 1
                        ? 'bg-amber-500/20 text-amber-300'
                        : row.position === 2
                          ? 'bg-slate-400/20 text-slate-200'
                          : row.position === 3
                            ? 'bg-amber-700/25 text-amber-500'
                            : 'text-slate-500',
                    )}
                  >
                    {row.position}
                  </span>
                </td>
                <td className="py-2.5 pr-2 font-medium text-slate-100">{row.teamName}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.played}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.won}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.drawn}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.lost}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.goalsFor}</td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-300">{row.goalsAgainst}</td>
                <td
                  className={cn(
                    'tabular py-2.5 pr-2 text-center',
                    row.goalDiff > 0
                      ? 'text-emerald-300'
                      : row.goalDiff < 0
                        ? 'text-rose-300'
                        : 'text-slate-300',
                  )}
                >
                  {row.goalDiff > 0 ? `+${row.goalDiff}` : row.goalDiff}
                </td>
                <td className="tabular py-2.5 pr-2 text-center text-slate-400">{row.fairPlayPoints}</td>
                <td className="tabular py-2.5 text-center text-base font-bold text-slate-100">
                  {row.points}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <p className="mt-3 text-[11px] text-slate-500">
        Criterios de desempate, en orden:{' '}
        {standings.tiebreakers.map((t, i) => (
          <span key={t}>
            {i > 0 ? ' → ' : ''}
            <span className="text-slate-400">{tiebreakerLabel(t)}</span>
          </span>
        ))}
      </p>
    </>
  );
}
