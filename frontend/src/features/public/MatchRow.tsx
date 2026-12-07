import { Link } from 'react-router-dom';
import { ChevronRight } from 'lucide-react';
import type { PublicMatch } from '@/shared/api/types';
import { Badge } from '@/shared/ui/Primitives';
import { formatDateTime, matchStatusLabel } from '@/shared/utils/format';
import { cn } from '@/shared/utils/cn';

/** Fila del calendario de partidos. */
export function MatchRow({ slug, match }: { slug: string; match: PublicMatch }) {
  const played = match.status === 'FINISHED';
  const live = match.status === 'LIVE' || match.status === 'PAUSED';

  return (
    <Link
      to={`/${slug}/partidos/${match.id}`}
      className="flex items-center gap-3 py-3 transition-colors hover:bg-pitch-900/60"
    >
      <div className="w-20 shrink-0">
        <p className="tabular text-xs text-slate-300">{formatDateTime(match.scheduledAtUtc)}</p>
        <p className="text-[11px] text-slate-500">{match.phase}</p>
      </div>

      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium text-slate-100">{match.homeTeam.name}</p>
        <p className="truncate text-sm font-medium text-slate-100">{match.awayTeam.name}</p>
      </div>

      {played ? (
        <span className="tabular shrink-0 text-lg font-bold text-slate-100">
          {match.homeScore} - {match.awayScore}
        </span>
      ) : null}

      <span className="shrink-0">
        {live ? (
          <Badge tone="emerald">En vivo</Badge>
        ) : (
          <Badge tone="neutral">{matchStatusLabel(match.status)}</Badge>
        )}
      </span>

      <ChevronRight className={cn('h-4 w-4 shrink-0 text-slate-600')} />
    </Link>
  );
}
