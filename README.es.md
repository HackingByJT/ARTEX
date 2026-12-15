# ARTEX — fork mejorado en español

Fork de [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX), la plataforma
autónoma de pruebas de penetración con IA, autoalojada y agnóstica de
modelo, con hallazgos respaldados por evidencia.

Este fork mantiene el núcleo de ARTEX (planificador + workers, doble
grafo de activos y exploración, proxy de registro de tráfico,
aprobaciones humanas, presupuestos y sandbox por tarea) y añade una
capa propia, por fases:

1. **Español nativo** en documentación, interfaz y reportes.
2. **Autorización verificable**: contrato de alcance por tarea con
   vencimiento, acciones prohibidas y validación automática antes de
   ejecutar (ver `docs/es/contrato-de-alcance.md` y
   `tools/scopeguard/`).
3. **Evidencia íntegra**: cadena de hashes y paquete exportable de
   evidencia con redacción de secretos.
4. **Calidad medible**: benchmark contra laboratorios, falsos
   positivos, mapeo CWE/OWASP y comparación entre corridas.
5. **Modo gratis/local**: presets de Ollama y estimación de costo
   antes de ejecutar.

El plan completo está en `docs/es/ROADMAP.md`. La rama `main` sigue a
upstream; las mejoras de este fork viven en la rama `project`.

## Uso autorizado solamente

Usa esta herramienta únicamente contra sistemas propios, laboratorios
aislados, activos de tu organización o programas de bug bounty /
divulgación dentro de su alcance y reglas publicadas. Cualquier uso
sin autorización del propietario está prohibido.

## Licencia

GNU Affero General Public License v3.0 (AGPL-3.0), igual que el
proyecto original. Ver `LICENSE`.
