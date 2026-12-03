#!/usr/bin/env bash
#
# check-structure.sh
#
# Verificacion MECANICA de la regla de construccion "sin archivos monoliticos".
# Este script corre en CI y falla el build si alguien agrega un archivo
# demasiado grande o si un paquete cresce sin separarse.
#
# Politica:
#   - Ningun archivo .go puede superar MAX_FILE_LINES lineas.
#   - Ningun archivo .go puede superar MAX_FILE_BYTES bytes.
#   - Ningun directorio de codigo puede superar MAX_DIR_FILES archivos .go.
#
# Como el codigo se genera repartido en modulos, la idea es forzar que
# cada archivo tenga UNA responsabilidad clara.

set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

MAX_FILE_LINES="${MAX_FILE_LINES:-400}"
MAX_FILE_BYTES="${MAX_FILE_BYTES:-40000}"
MAX_DIR_FILES="${MAX_DIR_FILES:-25}"

FAIL=0
VIOLATIONS=0

RED=$'\033[0;31m'
GREEN=$'\033[0;32m'
YELLOW=$'\033[0;33m'
RESET=$'\033[0m'

report() {
  local severity="$1" file="$2" message="$3"
  if [[ "$severity" == "error" ]]; then
    printf "%sVIOLACION%s %s: %s\n" "$RED" "$RESET" "$file" "$message"
    VIOLATIONS=$((VIOLATIONS + 1))
    FAIL=1
  else
    printf "%sAVISO%s %s: %s\n" "$YELLOW" "$RESET" "$file" "$message"
  fi
}

echo "==> Verificando estructura del backend"
echo "    (max ${MAX_FILE_LINES} lineas, ${MAX_FILE_BYTES} bytes por archivo, ${MAX_DIR_FILES} archivos por directorio)"

# ---------------------------------------------------------------------------
# 1. Archivos .go demasiado grandes
# ---------------------------------------------------------------------------
while IFS= read -r file; do
  lines=$(wc -l < "$file")
  bytes=$(wc -c < "$file")

  if (( lines > MAX_FILE_LINES )); then
    report error "$file" "tiene $lines lineas (maximo permitido: $MAX_FILE_LINES)"
  fi
  if (( bytes > MAX_FILE_BYTES )); then
    report error "$file" "tiene $bytes bytes (maximo permitido: $MAX_FILE_BYTES)"
  fi
done < <(find . -name '*.go' -not -path './vendor/*' -not -path './.git/*')

# ---------------------------------------------------------------------------
# 2. Directorios con demasiados archivos
# ---------------------------------------------------------------------------
while IFS= read -r dir; do
  count=$(find "$dir" -maxdepth 1 -name '*.go' -not -path './vendor/*' | wc -l)
  if (( count > MAX_DIR_FILES )); then
    report error "$dir" "contiene $count archivos .go (maximo permitido: $MAX_DIR_FILES). Divida en subpaquetes."
  fi
done < <(find ./cmd ./internal -type d 2>/dev/null | sort)

# ---------------------------------------------------------------------------
# 3. Archivos que no deben existir (artefactos de build)
# ---------------------------------------------------------------------------
while IFS= read -r file; do
  report error "$file" "binario compilado versionado en el repositorio"
done < <(find . -maxdepth 2 -type f -name '*.exe' -o -maxdepth 2 -type f -name '*.test' 2>/dev/null)

# ---------------------------------------------------------------------------
# 4. Verificacion de que no hay archivos "dealing" (god files) por nombre
# ---------------------------------------------------------------------------
while IFS= read -r file; do
  base=$(basename "$file")
  case "$base" in
    main.go|manager.go|utils.go|helpers.go|common.go|types.go|models.go|service.go|handler.go)
      # Estos nombres son legitimos solo en archivos pequenos.
      lines=$(wc -l < "$file")
      if (( lines > 150 )); then
        report error "$file" "nombre generico ('$base') con $lines lineas. Renombre a un nombre especifico."
      fi
      ;;
  esac
done < <(find ./internal -name '*.go' 2>/dev/null)

echo
if (( FAIL == 1 )); then
  echo "${RED}✗ Estructura invalida: $VIOLATIONS violacion(es).${RESET}"
  echo "  Regla: un archivo = una responsabilidad. Divida la logica en archivos"
  echo "  cohesivos por concepto, no por lineas de codigo."
  exit 1
fi

echo "${GREEN}✓ Estructura valida: ningun archivo monolitico.${RESET}"
exit 0
