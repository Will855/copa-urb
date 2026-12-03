# 01. Arquitectura General del Sistema — Copa Inter-Urbanizaciones Futsal

## 1. Proposito y Alcance

Este documento define la arquitectura de alto nivel del sistema **FutsalPro (Copa Inter-Urbanizaciones)**, evolucionando el prototipo monolitico offline en HTML (`copa_inter_urbanizaciones_futsal.html`) hacia una plataforma web multi-torneo, en tiempo real y resiliente a fallos de red en cancha (*offline-first*).

El sistema cubre cinco perfiles operativos:
1. **Panel Admin (Organizadores / Hosts):** configuracion de torneos, reglas tecnicas de futsal, criterios de desempate, sanciones, tokens de invitacion y gestion de fixture/actas.
2. **Capitanes (Delegados de Urbanizacion):** canje de tokens de invitacion, creacion del equipo y administracion de plantilla con bloqueo estricto tras la fecha limite (`registration_deadline`).
3. **Jugadores (Directorio Oficial):** consulta de fichas individuales, estadisticas acumuladas, proximo encuentro y estado disciplinario automatico (`ACTIVO` / `SUSPENDIDO`).
4. **Arbitro / Mesa Tecnica Dual:** consola operativa en cancha disenada para **dos dispositivos simultaneos** (Operador 1: Reloj/Timeouts/Cierre; Operador 2: Goles/Faltas/Tarjetas/Undo) con cola local en IndexedDB y sincronizacion automatica.
5. **Visores (Publico):** seguimiento en vivo del partido destacado, tabla de posiciones oficial con criterios dinamicos, calendario/resultados y cuadro de honor (Pichichi, Valla Menos Vencida, MVP del Torneo).

---

## 2. Seleccion Tecnologica y Comparativa (Go vs Rust)

Dado el requerimiento de **alta velocidad de ejecucion, baja latencia en tiempo real y soporte concurrente para mesa tecnica y espectadores**, se evaluaron **Go** y **Rust** para el backend:

| Criterio | Go (Recomendado) | Rust (Alternativa de Maximo Rendimiento) |
| :--- | :--- | :--- |
| **Stack sugerido** | Go 1.23+ + `chi` (o `fiber`) + `coder/websocket` + `pgx` / `sqlc` | Rust + `axum` + `tokio` + `tokio-tungstenite` + `sqlx` |
| **Latencia y throughput** | Sub-milisegundo en API REST y WebSockets; decenas de miles de conexiones concurrentes por nodo | Latencia minima predecible (sin Garbage Collector); maximo throughput por nucleo |
| **Concurrencia en tiempo real** | Goroutines y canales nativos ideales para hubs WebSocket por partido (`match:{id}`) | `tokio` tasks y `broadcast` channels muy eficientes, con mayor complejidad de lifetimes |
| **Velocidad de desarrollo** | Muy alta; sintaxis simple, compilacion en segundos, ideal para reglas de negocio iterativas | Media-baja; tiempos de compilacion altos y mayor friccion por borrow checker en CRUD/reglas |
| **Binario y despliegue** | Binario estatico unico (~15-25 MB), consumo de RAM muy bajo (~20-50 MB en reposo) | Binario nativo minimo (~10-20 MB), consumo de RAM minimo (~5-15 MB en reposo) |
| **Seguridad de tipos SQL** | `sqlc` genera codigo Go tipado directo desde consultas SQL reales | `sqlx` verifica queries contra la base de datos en tiempo de compilacion |

**Decision recomendada:** **Go** ofrece el mejor equilibrio entre rendimiento real (latencias de 1-5 ms, manejo trivial de WebSockets concurrentes y bajo consumo en VPS economicos) y velocidad de implementacion. Si se desea exprimir rendimiento puro sin GC y tipado algebraico estricto para estados del partido, la arquitectura modular definida en el documento `02-arquitectura-backend.md` es trasladable 1:1 a **Rust (Axum + Tokio + SQLx)**.

### Stack Completo Propuesto

| Capa | Tecnologia | Justificacion |
| :--- | :--- | :--- |
| **Backend API & Realtime** | **Go 1.23+** (`chi` HTTP router + `coder/websocket`) | Binario rapido, enrutamiento ligero, WebSockets nativos y mantenimiento simple |
| **Acceso a Datos** | **PostgreSQL 16** + `pgx/v5` + `sqlc` | Integridad transaccional ACID para actas/eventos, consultas SQL tipadas sin overhead de ORM |
| **Estado Efimero / PubSub** | **Redis 7** (opcional en nodo unico, requerido en multi-instancia) | Pub/Sub para sincronizar hubs WebSocket y rate limiting distribuido |
| **Frontend & PWA** | **React 19 + TypeScript + Vite + Tailwind CSS** | Carga instantanea, SPA fluida para consola de cancha, bundle pequeno |
| **Estado y Sync Offline** | **TanStack Query + Zustand + Dexie.js (IndexedDB) + Workbox** | Persistencia local robusta en cancha, outbox transaccional y cache reactivo |
| **Proxy Inverso / TLS** | **Caddy** o **Nginx** | Terminacion TLS, compresion Brotli/Gzip y proxy transparente para HTTP + WS |

> **Nota sobre Vite vs Next.js:** Para este caso de uso, **React + Vite (PWA)** es superior a un SSR pesado porque la consola de arbitro y los paneles operativos requieren funcionamiento offline garantizado mediante Service Worker. Si se necesita SEO avanzado o previsualizacion OpenGraph al compartir links de torneos por WhatsApp, se puede anadir un endpoint ligero en Go que sirva meta-etiquetas dinamicas o usar Next.js unicamente para las vistas publicas.

---

## 3. Vista de Contexto y Contenedores

```mermaid
flowchart LR
    Admin["Admin / Host (Web)"] -->|HTTPS REST + JWT| Proxy["Reverse Proxy (Caddy / Nginx)"]
    Cap["Capitanes (Web / Movil)"] -->|HTTPS REST + Token/PIN| Proxy
    Mesa1["Mesa Operador 1: Reloj (PWA Offline)"] -->|HTTPS + WSS + Outbox Sync| Proxy
    Mesa2["Mesa Operador 2: Eventos (PWA Offline)"] -->|HTTPS + WSS + Outbox Sync| Proxy
    Pub["Visores / Jugadores (Web)"] -->|HTTPS GET + WSS Live| Proxy

    Proxy --> API["Backend Go (API + WS Hub)"]
    API -->|pgx / sqlc| DB[("PostgreSQL 16")]
    API -->|PubSub / Cache / RateLimit| Cache[("Redis 7")]
```

---

## 4. Principios Arquitectonicos Clave

1. **Multi-Torneo Nativo:** Toda entidad de negocio (`invitations`, `teams`, `players`, `matches`, `match_events`) pertenece a un `tournament_id`. Ninguna regla de torneo (duracion de tiempo, limite de faltas, tarjetas de suspension, criterios de desempate) se quema en codigo; todas se leen de la configuracion del torneo.
2. **Event Sourcing Ligero para Actas de Partido:** El marcador y las estadisticas no son campos arbitrarios desconectados; derivan de eventos atomicos inmutables (`GOAL`, `YELLOW`, `RED`, `FOUL`, `TIMEOUT`, `PERIOD_CHANGE`) con soporte de anulacion logica (`voided_at` / evento compensatorio para *Deshacer*) y auditoria de ajustes manuales del Admin.
3. **Reloj Autoritativo sin Deriva ni Polling:** El servidor y los clientes no envian ticks cada segundo. Solo se persisten y transmiten **transiciones de estado** (`period`, `is_running`, `started_at_utc`, `accumulated_ms`, `server_now_utc`). Cada cliente calcula el tiempo transcurrido localmente con correccion de desfase (*clock skew*).
4. **Segregacion Dual en Mesa Tecnica:** Operador 1 (Reloj, Periodo, Timeouts, Cierre) y Operador 2 (Goles, Faltas acumuladas, Tarjetas, Undo) operan sobre comandos disjuntos para evitar condiciones de carrera entre dos tablets en cancha.
5. **Idempotencia para Modo Offline-First:** Todo comando enviado desde la PWA incluye un `client_mutation_id` (UUID v4) y un `client_timestamp`. Si la tablet pierde senal y reintenta al reconectar, el backend garantiza aplicacion exactamente una vez (*exactly-once effect*).

---

## 5. Flujo Critico: Operacion Dual y Sincronizacion Offline

```mermaid
sequenceDiagram
    participant Op1 as Tablet 1 (Operador Reloj)
    participant Op2 as Tablet 2 (Operador Eventos)
    participant IDB as IndexedDB Outbox (Local)
    participant API as Backend Go + WS Hub
    participant Vis as Visores Publicos

    Op1->>API: WS/POST CMD_CLOCK_START (mutation_id, expected_version)
    API->>API: Valida estado y registra started_at_utc
    API-->>Op1: ACK + Estado Reloj (version N+1)
    API-->>Op2: Broadcast CLOCK_UPDATED
    API-->>Vis: Broadcast LIVE_SCOREBOARD_SYNC

    Note over Op2,IDB: Perdida temporal de red en cancha
    Op2->>IDB: Encola CMD_ADD_EVENT (GOAL, player_id, mutation_id, local_elapsed_ms)
    IDB-->>Op2: Actualiza UI optimista inmediata

    Note over Op2,API: Recuperacion de red
    IDB->>API: POST /matches/:id/sync (lote ordenado de mutaciones)
    API->>API: Verifica idempotencia por mutation_id y aplica reglas (ej. stoppage clock)
    API-->>Op2: ACK + Snapshot canonico del partido
    API-->>Vis: Broadcast EVENT_ADDED + STANDINGS_UPDATED
```

---

## 6. Siguientes Documentos

- [02-arquitectura-backend.md](file:///home/parz7val/Documents/01_Proyectos_y_Codigo/Copa_urb/docs/02-arquitectura-backend.md): Estructura interna, modulos de dominio, contratos HTTP/WS, motor de reglas futsal y manejo de conflictos.
- [03-arquitectura-frontend.md](file:///home/parz7val/Documents/01_Proyectos_y_Codigo/Copa_urb/docs/03-arquitectura-frontend.md): Estructura SPA/PWA, flujos por rol, IndexedDB outbox, consola dual y sincronizacion de cronometro.
- `04-base-de-datos.md` *(siguiente fase tras aprobacion de arquitectura)*.
