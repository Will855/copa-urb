# FutsalPro — Frontend (PWA)

Aplicacion web progresiva para las copas de futsal entre urbanizaciones:
portal publico para visores, gestion de plantillas para capitanes, panel de
administracion y —la parte critica— la **consola de mesa tecnica**, que
opera en una cancha sin cobertura y sobre dos tablets a la vez.

## Stack

| Capa | Tecnologia |
| :--- | :--- |
| Core | React 19 + TypeScript + Vite 6 |
| Estilos | Tailwind CSS v4 (paleta *dark pitch*) |
| Enrutamiento | React Router v7 |
| Estado servidor | TanStack Query v5 |
| Estado cliente | Zustand (sesion, rol de operador, estado de red) |
| Offline | Dexie.js (IndexedDB) + Workbox (`vite-plugin-pwa`) |
| Formularios | React Hook Form + Zod |

## Puesta en marcha

```bash
cd frontend
npm install
cp .env .env.local          # opcional: VITE_API_URL
npm run dev                 # http://localhost:5173
```

El backend debe estar en `http://localhost:8080` (ver `backend/README.md`).
Si el PWA corre en otro origen, hay que añadirlo a `CORS_ORIGINS` del
backend: el handshake del WebSocket valida el `Origin`.

```bash
npm run typecheck   # tsc -b
npm test            # vitest (43 pruebas)
npm run build       # build de produccion + service worker
```

## Estructura

```text
src/
├── app/            bootstrap, router, guardas RBAC, cabecera global
├── shared/
│   ├── api/        cliente HTTP (refresh de token), contratos tipados, errores
│   ├── ws/         cliente WebSocket con reconexion y normalizacion de eventos
│   ├── offline/    esquema Dexie, Outbox y overlay optimista
│   ├── ui/         primitivas (boton, modal, badge, reloj en vivo, avisos)
│   ├── store/      sesion (Zustand) y desfase de reloj
│   └── utils/      formula del reloj, formato, UUID
└── features/
    ├── home/       portal publico: en vivo, torneos, noticias, acceso por rol
    ├── auth/       login de staff y de capitan
    ├── public/     torneo (3 pestañas), detalle de partido, archivo de noticias
    ├── players/    directorio con filtros y semaforo disciplinario
    ├── captain/    canje de invitacion y gestion de plantilla
    ├── mesa/       consola dual offline-first (lo mas importante)
    └── admin/      general, invitaciones, fixture y noticias
```

## Vista de cancha (`/:slug/jugadores`)

La plantilla de cada equipo sobre una cancha de futsal: los cinco de la
formacion con su dorsal y su nombre, y los suplentes en una fila debajo.
Al tocar una ficha se abre el reporte del jugador: sus estadisticas del
torneo y lo que la mesa tecnica registro de el partido a partido (goles,
faltas, tarjetas y MVP).

- En movil la cancha se dibuja en vertical; en pantallas anchas, en
  horizontal.
- La API no informa la posicion de cada jugador: la formacion 1-2-2
  (portero, dos fijos, dos alas) es una **estimacion**. El portero es el
  marcado como tal; los cuatro de campo se ordenan por partidos jugados y
  dorsal. Un suspendido no entra en la cancha.
- El reporte sale de una sola peticion a
  `GET /api/v1/tournaments/:slug/players/:playerId/events`, que devuelve los
  eventos del jugador (anulados incluidos) y sus MVP agrupados por partido.

## La consola de mesa tecnica

### El reloj no es un contador

El servidor solo guarda transiciones (`accumulatedMs`, `startedAtUtc`,
`isRunning`). El tiempo mostrado se **deriva**:

```ts
const elapsedMs = clock.isRunning
  ? clock.accumulatedMs + (Date.now() + clockSkewMs - new Date(clock.startedAtUtc).getTime())
  : clock.accumulatedMs;
```

`clockSkewMs` se mide contra `GET /api/v1/time` al iniciar sesion y en cada
reconexion del WebSocket (estimacion al estilo NTP). Sin esta correccion,
una tablet con el reloj desajustado muestra el minuto equivocado.

El `setInterval` de 250 ms vive **solo** dentro del componente hoja
`<LiveClockDisplay />`, para que el resto de la consola no se re-renderice
4 veces por segundo.

### Idempotencia: la garantia de que un gol no se duplica

Cada comando lleva un `clientMutationId` (UUID v4) generado **al tocar el
boton**, no al enviarlo. Si la red falla, el comando queda en el Outbox
(`outbox_mutations` en IndexedDB) y se reenvia con el mismo identificador:
el servidor lo aplica **exactamente una vez**.

Cuando vuelve la red, la cola se envia a `POST /mesa/matches/:id/sync` en
orden de `sequence_num`. Un `REJECTED_*` no rompe el lote: se muestra para
revision manual y no se reintenta solo.

### Estados del semaforo

| Estado | Significado |
| :--- | :--- |
| `EN LINEA (WS ACTIVO)` | Conectado y sin pendientes. |
| `SINCRONIZANDO (N PENDIENTES)` | Enviando la cola local. |
| `OFFLINE (GUARDADO LOCAL)` | Sin red: se opera sobre el snapshot local. |

### Comandos de la mesa

- **Reloj (Operador 1):** `START`, `PAUSE`, `SWITCH_PERIOD`, `TIMEOUT`, `FINISH`.
- **Eventos (Operador 2):** `GOAL`, `FOUL`, `YELLOW`, `RED` y `UNDO`.

La segregacion dual la impone el servidor (`match.AuthorizeCommand`): un
dispositivo que reclama `CLOCK` no puede registrar eventos, y al reves.

## Notas del contrato verificado contra el backend

Estas diferencias con la especificacion original se verificaron leyendo el
codigo del backend y las respuestas reales:

1. **El sobre del WebSocket es snake_case.** El backend serializa
   `events.Event` con `tournament_id`, `match_id`, `state_version` y
   `occurred_at` (no camelCase). El cliente normaliza ambos formatos
   (`normalizeWsEvent`) para no depender de un unico contrato.
2. **`POST /auth/captain/login` no devuelve refresh token.** Devuelve
   `accessToken`, `tokenType`, `expiresIn`, `teamId`, `tournamentId` y
   `teamName`. La sesion de capitan se reestablece con un nuevo login.
3. **`GET /captain/team` trae mas campos** de los documentados:
   `registrationDeadlineUtc`, `registrationOpen`, `maxPlayers` y
   `minPlayers`.
4. **Un rol ya reclamado devuelve `CONFLICT` (409)**, no `FORBIDDEN`.
   Un comando con un rol que no es el reclamado devuelve `FORBIDDEN` (403).
5. **El modo de un solo dispositivo solo es posible con sesion de
   administrador.** El backend no libera roles: un dispositivo que ha
   reclamado `CLOCK` queda atado a ese rol para siempre. La consola
   muestra el aviso y ofrece el modo unico solo a quien entra como admin.
6. **El endpoint `/time` es el unico en snake_case**: es el contrato de
   reloj del servidor.

## Pruebas

```bash
npm test                                   # unitarias: reloj, overlay, outbox
node scripts/e2e-mesa.mjs                  # consola con y sin red (Playwright)
node scripts/e2e-pages.mjs                 # recorrido de todas las vistas
node scripts/shot-mesa.mjs                 # capturas de la consola
```

`e2e-mesa.mjs` es la prueba de referencia del producto: registra un gol con
red, se corta la red, registra dos mas, restaura la conexion y comprueba
contra la API que el servidor tiene **exactamente** tres goles en el acta
—ni uno de mas, ni uno de menos— y que reenviar la misma mutacion no la
duplica.

> Las peticiones de autenticacion del backend estan limitadas a 5 por
> minuto y por IP: ejecutar los scripts seguidos puede devolver
> `RATE_LIMITED`.
