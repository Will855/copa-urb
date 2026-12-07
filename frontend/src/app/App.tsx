import { lazy, Suspense } from 'react';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import { AppProviders } from '@/app/providers';
import { RequireRole } from '@/app/guards';
import { Toaster } from '@/shared/ui/Toast';
import { Spinner } from '@/shared/ui/Primitives';
import { HomePage } from '@/features/home/HomePage';
import { LoginPage } from '@/features/auth/LoginPage';
import { TournamentPage } from '@/features/public/TournamentPage';
import { MatchDetailPage } from '@/features/public/MatchDetailPage';
import { NewsPage } from '@/features/public/NewsPage';
import { PlayersPage } from '@/features/players/PlayersPage';
import { CaptainPage } from '@/features/captain/CaptainPage';
import { NotFoundPage } from '@/features/public/NotFoundPage';

// Las zonas operativas se cargan bajo demanda: el visor publico no descarga
// el codigo de la consola de mesa ni del panel de administracion.
const MesaPage = lazy(() =>
  import('@/features/mesa/MesaPage').then((m) => ({ default: m.MesaPage })),
);
const AdminPage = lazy(() =>
  import('@/features/admin/AdminPage').then((m) => ({ default: m.AdminPage })),
);

function RouteFallback() {
  return (
    <div className="flex min-h-dvh items-center justify-center bg-pitch-950">
      <Spinner className="h-8 w-8" />
    </div>
  );
}

/**
 * Rutas de la aplicacion.
 *
 * Las rutas estaticas (login, noticias) ganan a las dinamicas (`:slug`):
 * React Router las ordena por especificidad, no por orden de declaracion.
 */
export function App() {
  return (
    <AppProviders>
      <BrowserRouter>
        <Suspense fallback={<RouteFallback />}>
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/noticias" element={<NewsPage />} />
            <Route path="/login" element={<LoginPage />} />

            <Route path="/:slug" element={<TournamentPage />} />
            <Route path="/:slug/partidos/:matchId" element={<MatchDetailPage />} />
            <Route path="/:slug/jugadores" element={<PlayersPage />} />
            <Route path="/:slug/capitan" element={<CaptainPage />} />
            <Route
              path="/:slug/mesa"
              element={
                <RequireRole roles={['REFEREE', 'ADMIN']}>
                  <MesaPage />
                </RequireRole>
              }
            />
            <Route
              path="/:slug/admin"
              element={
                <RequireRole roles={['ADMIN']}>
                  <AdminPage />
                </RequireRole>
              }
            />

            <Route path="*" element={<NotFoundPage />} />
          </Routes>
        </Suspense>
      </BrowserRouter>
      <Toaster />
    </AppProviders>
  );
}
