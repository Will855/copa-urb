import { Link, useParams } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { PlayersDirectory } from '@/features/players/PlayersDirectory';
import { Card, CardHeader } from '@/shared/ui/Primitives';

/** Pagina del directorio de jugadores (ruta compartida). */
export function PlayersPage() {
  const { slug = '' } = useParams();

  return (
    <>
      <AppHeader />
      <PageContainer>
        <Link
          to={`/${slug}`}
          className="mb-3 inline-flex items-center gap-1.5 text-xs text-slate-400 hover:text-slate-200"
        >
          <ArrowLeft className="h-3.5 w-3.5" /> Volver al torneo
        </Link>
        <Card>
          <CardHeader
            title="Directorio oficial de jugadores"
            subtitle="Fichas, estadisticas y estado disciplinario"
          />
          <PlayersDirectory slug={slug} />
        </Card>
      </PageContainer>
    </>
  );
}
