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

## Fase 2 — Autorización dura

- [ ] El contrato de alcance se exige al crear la tarea; sin alcance
      vigente la tarea no arranca.
- [ ] Allowlist de salida (egress) generada desde el contrato.
- [ ] Botón de parada global y registro de quién aprobó qué.

## Fase 3 — Evidencia íntegra

- [ ] Cadena de hashes sobre la evidencia de cada hallazgo.
- [ ] Paquete exportable de evidencia con redacción de secretos.

## Fase 4 — Calidad medible

- [ ] Benchmark reproducible contra laboratorios (Juice Shop, DVWA):
      cobertura, falsos positivos, tiempo y costo por corrida.
- [ ] Mapeo CWE/OWASP, fusión de duplicados y diff entre corridas.

## Fase 5 — Modo gratis/local

- [ ] Presets de Ollama y enrutamiento de modelos (planificador
      fuerte, workers baratos).
- [ ] Estimación de costo antes de ejecutar cada tarea.
