import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { SmartBack } from '@/shared/ui/SmartBack';

function LocationProbe() {
  const location = useLocation();
  return <span data-testid="path">{location.pathname}</span>;
}

/**
 * Monta el boton en `/torneo/jugadores`.
 *
 * `idx` es el indice que React Router guarda en el estado de la entrada del
 * historial: 0 en una entrada directa, mayor que cero si el usuario llego
 * desde otra pagina de la app.
 */
function renderAt(entries: string[], idx: number | null) {
  window.history.replaceState(idx === null ? null : { idx }, '');

  return render(
    <MemoryRouter initialEntries={entries} initialIndex={entries.length - 1}>
      <Routes>
        <Route
          path="/torneo/jugadores"
          element={
            <>
              <SmartBack to="/torneo" label="Volver al torneo" />
              <LocationProbe />
            </>
          }
        />
        <Route path="/torneo" element={<LocationProbe />} />
        <Route path="/" element={<LocationProbe />} />
      </Routes>
    </MemoryRouter>,
  );
}

describe('SmartBack', () => {
  beforeEach(() => {
    // jsdom no implementa scrollTo.
    vi.stubGlobal('scrollTo', () => {});
    window.scrollTo = () => {};
  });

  it('con historial de la app vuelve a la pagina anterior', () => {
    renderAt(['/', '/torneo/jugadores'], 1);

    expect(screen.getByRole('button', { name: 'Volver' })).toBeInTheDocument();
    expect(screen.getByTestId('path')).toHaveTextContent('/torneo/jugadores');

    fireEvent.click(screen.getByRole('button', { name: 'Volver' }));

    expect(screen.getByTestId('path')).toHaveTextContent('/');
  });

  it('en entrada directa usa el destino de respaldo', () => {
    renderAt(['/torneo/jugadores'], 0);

    const button = screen.getByRole('button', { name: 'Volver al torneo' });
    expect(button).toHaveAttribute('title', 'Volver al torneo');

    fireEvent.click(button);

    expect(screen.getByTestId('path')).toHaveTextContent('/torneo');
  });

  it('sin indice en el historial usa el destino de respaldo', () => {
    renderAt(['/torneo/jugadores'], null);

    fireEvent.click(screen.getByRole('button', { name: 'Volver al torneo' }));

    expect(screen.getByTestId('path')).toHaveTextContent('/torneo');
  });

  it('un indice que no es numerico no se toma como historial', () => {
    window.history.replaceState({ idx: '2' }, '');
    render(
      <MemoryRouter initialEntries={['/torneo/jugadores']}>
        <Routes>
          <Route path="*" element={<SmartBack to="/torneo" label="Volver al torneo" />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(screen.getByRole('button', { name: 'Volver al torneo' })).toBeInTheDocument();
  });
});
