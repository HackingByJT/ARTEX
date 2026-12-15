# Instalación en Windows con WSL2

ARTEX corre en Linux. En Windows la ruta recomendada es WSL2 con
Docker Desktop, o Docker dentro de la propia distribución WSL.

## 1. Instala WSL2

En PowerShell como administrador:

```powershell
wsl --install -d Ubuntu
```

Reinicia si lo pide y crea tu usuario de Ubuntu.

## 2. Instala Docker

Opción A, Docker Desktop: instálalo desde docker.com y activa
**Settings → Resources → WSL integration** para tu Ubuntu.

Opción B, Docker Engine dentro de WSL: sigue la guía oficial de
Docker para Ubuntu dentro de la terminal de WSL.

Verifica dentro de WSL:

```bash
docker --version
docker compose version
```

## 3. Clona e instala este fork

```bash
git clone https://github.com/HackingByJT/ARTEX.git
cd ARTEX
git checkout project
cp .env.example .env
```

Edita `.env`: define `POSTGRES_PASSWORD` y `ARTEX_RUNNER_TOKEN` con
valores largos y aleatorios, y tu clave de LLM si usarás un proveedor
en la nube (o configura Ollama local desde la interfaz).

```bash
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d
```

Abre http://localhost:8787 . En la primera visita, `/setup` pide el
token de configuración que se imprime al arrancar:

```bash
docker compose logs artex | grep "Setup token"
```

## 4. Diagnóstico de salud

```bash
bash tools/doctor/doctor.sh
```

Comprueba Docker, Compose, el archivo `.env` (sin mostrar secretos),
los puertos 8787/8788 y el espacio en disco, y dice qué corregir.

## Problemas frecuentes

- **El contenedor `artex` se reinicia en bucle en Docker Desktop:**
  usa el overlay de escritorio:
  `docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d`
- **`No such image: artex-egress-proxy:local`:** faltó el segundo
  comando de build con `--profile build-only`.
- **No abre localhost:8787 desde Windows:** confirma que Docker
  Desktop tiene la integración WSL activa y que el stack está arriba
  con `docker compose ps`.
