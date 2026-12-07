import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { registerSW } from 'virtual:pwa-register';
import { App } from '@/app/App';
import { restoreClockSkew, useClockSkew } from '@/shared/store/clock';
import '@/index.css';

const root = document.getElementById('root');
if (!root) throw new Error('No se encontro el nodo #root');

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);

// El service worker precachea el shell de la aplicacion: la consola de mesa
// tiene que abrir en frio, sin red.
registerSW({ immediate: true });

// Restaura el ultimo desfase de reloj conocido y lo refresca: sin esto, una
// tablet con el reloj desajustado muestra el minuto equivocado.
void restoreClockSkew().then(() => {
  void useClockSkew.getState().measure();
});
