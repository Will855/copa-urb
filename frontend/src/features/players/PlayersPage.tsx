import { Link, useParams } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { PlayersExplorer } from '@/features/players/PlayersExplorer';

/** Pagina del directorio de jugadores: la cancha de cada equipo. */
export function PlayersPage() {
  const { slug = '' } = useParams();

  return (
    <>
      <AppHeader />
      <PageContainer className="max-w-4xl">
        <Link
          to={`/${slug}`}
          className="mb-3 inline-flex items-center gap-1.5 text-xs text-slate-400 hover:text-slate-200"
        >
          <ArrowLeft className="h-3.5 w-3.5" /> Volver al torneo
        </Link>

        <header className="mb-4">
          <h1 className="text-2xl font-semibold tracking-tight text-slate-100">Planteles</h1>
          <p className="mt-1 text-sm text-slate-400">
            Toca una ficha para ver lo que se reporto de ese jugador en los partidos.
          </p>
        </header>

        <PlayersExplorer slug={slug} />
      </PageContainer>
    </>
  );
}
