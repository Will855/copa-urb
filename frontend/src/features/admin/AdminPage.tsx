import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, CalendarRange, FileText, Settings, Ticket } from 'lucide-react';
import { AppHeader, PageContainer } from '@/app/AppHeader';
import { listAdminTournaments } from '@/shared/api/admin';
import { EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { GeneralTab } from '@/features/admin/GeneralTab';
import { InvitationsTab } from '@/features/admin/InvitationsTab';
import { FixtureTab } from '@/features/admin/FixtureTab';
import { NewsTab } from '@/features/admin/NewsTab';
import { cn } from '@/shared/utils/cn';

type AdminTab = 'general' | 'invitaciones' | 'fixture' | 'noticias';

const TABS: { key: AdminTab; label: string; icon: React.ReactNode }[] = [
  { key: 'general', label: 'General', icon: <Settings className="h-4 w-4" /> },
  { key: 'invitaciones', label: 'Invitaciones', icon: <Ticket className="h-4 w-4" /> },
  { key: 'fixture', label: 'Fixture', icon: <CalendarRange className="h-4 w-4" /> },
  { key: 'noticias', label: 'Noticias', icon: <FileText className="h-4 w-4" /> },
];

/** Panel de administracion del torneo. */
export function AdminPage() {
  const { slug = '' } = useParams();
  const [tab, setTab] = useState<AdminTab>('general');

  const tournaments = useQuery({
    queryKey: ['admin-tournaments'],
    queryFn: listAdminTournaments,
  });

  const tournament = tournaments.data?.items.find((t) => t.slug === slug);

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

        <header className="mb-4">
          <h1 className="text-2xl font-semibold tracking-tight text-slate-100">
            Administracion · {tournament?.name ?? slug}
          </h1>
        </header>

        <nav className="mb-5 flex flex-wrap gap-1 rounded-xl border border-pitch-700 bg-pitch-900 p-1">
          {TABS.map((t) => (
            <button
              key={t.key}
              type="button"
              onClick={() => setTab(t.key)}
              className={cn(
                'flex items-center gap-1.5 rounded-lg px-3 py-2 text-xs font-medium transition-colors sm:text-sm',
                tab === t.key
                  ? 'bg-pitch-700 text-slate-100'
                  : 'text-slate-400 hover:bg-pitch-800 hover:text-slate-200',
              )}
            >
              {t.icon}
              {t.label}
            </button>
          ))}
        </nav>

        {tournaments.isLoading ? (
          <Skeleton className="h-64" />
        ) : !tournament ? (
          <EmptyState title="No encontramos ese torneo" hint="Revisa el identificador." />
        ) : (
          <>
            {tab === 'general' ? <GeneralTab tournament={tournament} /> : null}
            {tab === 'invitaciones' ? <InvitationsTab tournament={tournament} /> : null}
            {tab === 'fixture' ? <FixtureTab tournament={tournament} /> : null}
            {tab === 'noticias' ? <NewsTab tournament={tournament} /> : null}
          </>
        )}
      </PageContainer>
    </>
  );
}
