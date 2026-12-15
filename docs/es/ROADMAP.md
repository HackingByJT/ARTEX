# Roadmap del fork

## Principios

- `main` espeja upstream (BaaRai/ARTEX); las mejoras viven en
  `project` en cambios pequeños y ordenados para sincronizar sin
  conflictos grandes.
- Solo pruebas autorizadas: laboratorios propios, pentests
  contratados o bug bounty dentro de alcance.
- Cada mejora se verifica con pruebas o benchmark antes de anunciarse.

## Fase 0 — Base del fork (esta entrega)

- [x] README en español y roadmap.
- [x] Contrato de alcance documentado con plantilla JSON.
- [x] `tools/scopeguard`: validador del contrato (vencimiento,
      allowlist de dominios/IP/CIDR/rutas, acciones prohibidas) con
      pruebas unitarias.

## Fase 1 — Español nativo (esta entrega)

- [x] Interfaz web en español: locale `es` completo (2,945 claves),
      idioma por defecto del fork, formato `es-DO`.
- [x] Reportes y prompts en español: `docs/es/plantilla-reporte.md`
      y `docs/es/prompts.md`.
- [x] Guía de instalación para Windows/WSL
      (`docs/es/instalacion-windows-wsl.md`) y diagnóstico de salud
      (`tools/doctor/doctor.sh`).

## Fase 2 — Autorización dura (esta entrega)

- [x] Contrato de alcance al crear la tarea (`scope_contract`),
      validado en el servidor; obligatorio con
      `ARTEX_REQUIRE_SCOPE_CONTRACT=1`. Sin alcance vigente la tarea
      no se crea, y hosts mencionados fuera de contrato la rechazan.
- [x] Allowlist de salida (egress) generada desde el contrato: los
      objetivos se registran como alcance del operador; target gate
      forzado ON y turbo forzado OFF.
- [x] Botón de parada global (`POST /api/tasks/stop-all`) y registro
      de quién autorizó/aprobó en la actividad de la tarea.
      Ver `docs/es/autorizacion-dura.md`.

## Fase 3 — Evidencia íntegra (esta entrega)

- [x] Cadena de hashes SHA-256 sobre la actividad y los hallazgos de
      cada tarea, con cabeza de cadena y hash de paquete.
- [x] Paquete exportable de evidencia con redacción de secretos
      (`GET /api/tasks/{id}/evidence-pack`, botón en el detalle),
      verificación en servidor (`POST /api/evidence/verify`) y
      verificador offline `tools/evidence/verify.py`.
      Ver `docs/es/evidencia-integra.md`.

## Fase 4 — Calidad medible (esta entrega)

- [x] Benchmark reproducible contra laboratorios autorizados:
      `tools/benchmark/score.py` + manifiesto de esperados, con
      recall, precisión aproximada, faltantes y extras sobre el
      paquete de evidencia de la corrida.
- [x] Métricas por tarea (`GET /api/tasks/{id}/quality`, botón
      Calidad): falsos positivos, verificados, con evidencia,
      mapeo CWE/OWASP y grupos duplicados.
- [x] Diff entre corridas (`GET /api/quality/compare?a=&b=`):
      nuevos, resueltos y persistentes.
      Ver `docs/es/calidad-medible.md`.

## Fase 5 — Modo gratis/local (esta entrega)

- [x] Presets de Ollama por hardware (`GET /api/llm/local-presets`)
      y enrutamiento recomendado: planificador fuerte, workers
      baratos. Servicio `ollama` opcional en docker-compose
      (perfil `local`).
- [x] Estimación de costo antes de ejecutar
      (`POST /api/llm/cost-estimate`): local = 0, nube por precios
      del perfil, supuesto de tokens declarado.
      Ver `docs/es/modo-local.md`.

Con la Fase 5 el roadmap inicial del fork queda completo.

## Fase 6 — Claude y Codex (esta entrega)

- [x] Presets de nube Claude/Codex (`GET /api/llm/cloud-presets`)
      con precios de referencia editables.
- [x] Guía MCP para que Claude Code y Codex CLI operen ARTEX
      (`docs/es/claude-y-codex.md` + ejemplos en `docs/es/ejemplos/`).

## Fase 7 — Arsenal autorizado (esta entrega)

- [x] Módulos de verificación con contrato obligatorio
      (`tools/arsenal/checks.py`): cabeceras, CORS, exposiciones,
      GraphQL, JWT. Fuera de alcance no se envía ni una petición.
- [x] Plantillas nuclei propias y priorización KEV/EPSS
      (`tools/arsenal/`).
- [x] Manifiestos de benchmark DVWA / Juice Shop / WebGoat
      (`tools/benchmark/laboratorios/`).
      Ver `docs/es/arsenal-autorizado.md`.

Siguientes mejoras se priorizan con el benchmark de la Fase 4 y el
uso real.
