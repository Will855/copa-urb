import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { CalendarRange, FileText, Settings, Ticket } from 'lucide-react';

import { AppHeader, PageContainer } from '@/app/AppHeader';
import { listAdminTournaments } from '@/shared/api/admin';
import { EmptyState, Skeleton } from '@/shared/ui/Primitives';
import { SmartBack } from '@/shared/ui/SmartBack';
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
        <SmartBack to={`/${slug}`} label="Volver al torneo" className="mb-3 text-xs text-ink-300 hover:text-ink-200" />

        <header className="mb-4">
          <h1 className="text-2xl font-semibold tracking-tight text-ink-100">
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
                  ? 'bg-pitch-700 text-ink-100'
                  : 'text-ink-300 hover:bg-pitch-800 hover:text-ink-200',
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
