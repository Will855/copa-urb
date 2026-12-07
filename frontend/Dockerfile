# syntax=docker/dockerfile:1
#
# Imagen de produccion de la PWA FutsalPro (Vite + React) servida por nginx.
#
# Multi-stage:
#   build    -> npm ci + build de Vite (service worker de Workbox incluido)
#   runtime  -> nginx sirviendo dist/ con fallback SPA
#
# La URL de la API se hornea en el bundle en tiempo de build: VITE_API_URL
# debe llegar como --build-arg (ver docker-compose.prod.yml). Si se cambia la
# URL publica hay que RECONSTRUIR la imagen, no basta con reiniciar el
# contenedor.

# ---------------------------------------------------------------------------
# build
# ---------------------------------------------------------------------------
FROM node:22-alpine AS build

WORKDIR /app

# Dependencias primero: capa cacheada mientras no cambie package-lock.json.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# URL base de la API que usara el navegador. Vite la inyecta en el bundle.
ARG VITE_API_URL
ENV VITE_API_URL=${VITE_API_URL}

# Fallar pronto y de forma clara si se construye sin URL: el bundle caeria en
# el valor por defecto http://localhost:8080, que en el navegador del usuario
# es su propio equipo.
RUN test -n "${VITE_API_URL}" \
    || { echo "ERROR: falta --build-arg VITE_API_URL=<url publica de la API>" >&2; exit 1; }

RUN npm run build

# ---------------------------------------------------------------------------
# runtime
# ---------------------------------------------------------------------------
FROM nginx:1.27-alpine AS runtime

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:80/ || exit 1

CMD ["nginx", "-g", "daemon off;"]
