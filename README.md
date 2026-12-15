<div align="center">

<img src="web/public/logo.svg" width="84" alt="Logo de ARTEX" />

# ARTEX

**Pruebas de penetración autónomas que guardan sus recibos.**

Seguridad ofensiva multiagente, autoalojada. Un planificador explora, los workers ejecutan
herramientas reales y cada hallazgo queda atado a los activos y al tráfico HTTP que lo prueban.

[![Licencia](https://img.shields.io/github/license/HackingByJT/ARTEX?color=6b34db&label=licencia)](LICENSE)
[![CI](https://github.com/HackingByJT/ARTEX/actions/workflows/ci.yml/badge.svg?branch=project)](https://github.com/HackingByJT/ARTEX/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/HackingByJT/ARTEX?color=6b34db)](go.mod)
[![Discord](https://img.shields.io/badge/Discord-comunidad%20original-5865F2?logo=discord&logoColor=white)](https://discord.gg/VKyvMTcgXh)

[Inicio rápido](#inicio-rápido) · [Qué añade este fork](#qué-añade-este-fork) · [Arsenal autorizado](docs/es/arsenal-autorizado.md) · [Claude y Codex](docs/es/claude-y-codex.md) · [Modo local](docs/es/modo-local.md) · [Seguridad](SECURITY.md)

[![Únete al Discord](https://img.shields.io/badge/%C3%9ANETE%20AL-DISCORD-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/VKyvMTcgXh)

</div>

---

Fork en español de [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX). La rama `main` sigue al
proyecto original; las mejoras de este fork viven en la rama **`project`**. La documentación
original en inglés está en el repositorio upstream. Solo los comandos y el código van en inglés.

## Qué añade este fork

1. **Español nativo** — interfaz completa en español latinoamericano
   (2,945 claves) como idioma por defecto, reportes, prompts y guías
   en español. Solo los comandos y el código van en inglés.
2. **Autorización dura** — contrato de alcance por tarea con
   vencimiento y objetivos; el servidor rechaza tareas fuera de
   contrato, genera la allowlist de salida desde el contrato, fuerza
   puerta de objetivo y apaga el modo turbo. Obligatorio con
   `ARTEX_REQUIRE_SCOPE_CONTRACT=1`. Parada global incluida.
   Ver `docs/es/autorizacion-dura.md`.
3. **Evidencia íntegra** — paquete de evidencia por tarea con cadena
   de hashes SHA-256, redacción de secretos y verificador offline.
   Ver `docs/es/evidencia-integra.md`.
4. **Calidad medible** — métricas por tarea, falsos positivos, mapeo
   CWE/OWASP, duplicados, comparación entre corridas y benchmark de
   laboratorio. Ver `docs/es/calidad-medible.md`.
5. **Modo gratis/local** — presets de Ollama por hardware, ruteo
   planificador/workers y estimación de costo antes de correr.
   Ver `docs/es/modo-local.md`.
6. **Arsenal autorizado** — módulos de verificación con contrato
   obligatorio, plantillas nuclei propias, priorización KEV/EPSS y
   laboratorios medibles. Ver `docs/es/arsenal-autorizado.md`.
7. **Claude y Codex** — presets de nube (Claude, Codex, OpenAI) y
   conexión MCP para que Claude Code y Codex CLI operen ARTEX, con
   contrato de alcance incluido. Ver `docs/es/claude-y-codex.md`.

El plan completo está en `docs/es/ROADMAP.md`.

## Inicio rápido

Requisitos: Docker con Compose y un proveedor LLM (clave de API de
Anthropic/OpenAI, o Ollama local gratis).

```bash
git clone -b project https://github.com/HackingByJT/ARTEX.git
cd ARTEX
cp .env.example .env   # ajusta tus valores
docker compose up -d
```

Abre `http://localhost:8787`, crea tu contraseña de administrador con
el token de instalación que imprime la consola y configura tu perfil
LLM en Sistema → LLM (o usa los presets de
`GET /api/llm/local-presets` y `GET /api/llm/cloud-presets`).

Diagnóstico previo de tu máquina:

```bash
bash tools/doctor/doctor.sh
```

Guía para Windows con WSL2: `docs/es/instalacion-windows-wsl.md`.

## Uso autorizado solamente

Usa esta herramienta únicamente contra sistemas propios, laboratorios
aislados, activos de tu organización con autorización escrita, o
programas de bug bounty / divulgación dentro de su alcance y reglas
publicadas. Cualquier uso sin autorización del propietario está
prohibido.

## Licencia

GNU Affero General Public License v3.0 (AGPL-3.0), igual que el
proyecto original. Ver `LICENSE`.
