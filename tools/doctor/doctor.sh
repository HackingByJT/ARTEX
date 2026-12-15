#!/usr/bin/env bash
# Diagnóstico de salud de ARTEX (fork en español).
# No muestra valores de secretos: solo confirma que existen.
set -u
fallos=0
ok()   { printf 'OK    %s\n' "$1"; }
mal()  { printf 'FALLO %s\n' "$1"; fallos=$((fallos + 1)); }
aviso(){ printf 'AVISO %s\n' "$1"; }

if command -v docker >/dev/null 2>&1; then
  ok "Docker instalado: $(docker --version 2>/dev/null)"
  if docker info >/dev/null 2>&1; then
    ok "El daemon de Docker responde"
  else
    mal "El daemon de Docker no responde (¿Docker Desktop abierto? ¿integración WSL activa?)"
  fi
else
  mal "Docker no está instalado o no está en el PATH"
fi

if docker compose version >/dev/null 2>&1; then
  ok "Docker Compose disponible: $(docker compose version --short 2>/dev/null)"
else
  mal "Docker Compose no está disponible"
fi

if [ -f .env ]; then
  ok "Archivo .env presente"
  for clave in POSTGRES_PASSWORD ARTEX_RUNNER_TOKEN; do
    if grep -Eq "^${clave}=.+" .env; then
      ok "${clave} definida en .env (valor no mostrado)"
    else
      mal "${clave} no está definida en .env"
    fi
  done
else
  mal "Falta .env (copia .env.example y define los secretos)"
fi

for puerto in 8787 8788; do
  if command -v ss >/dev/null 2>&1 && ss -ltn 2>/dev/null | grep -q ":${puerto} "; then
    aviso "El puerto ${puerto} ya está en uso (normal si ARTEX ya está arriba)"
  else
    ok "Puerto ${puerto} libre"
  fi
done

libre_kb=$(df -Pk . | awk 'NR==2 {print $4}')
if [ "${libre_kb:-0}" -gt 5242880 ]; then
  ok "Espacio en disco suficiente ($((libre_kb / 1048576)) GB libres)"
else
  aviso "Poco espacio en disco ($(( ${libre_kb:-0} / 1048576 )) GB libres); el tráfico capturado crece rápido"
fi

if [ "$fallos" -eq 0 ]; then
  echo "Diagnóstico: todo en orden para arrancar."
else
  echo "Diagnóstico: ${fallos} problema(s) por corregir."
  exit 1
fi
