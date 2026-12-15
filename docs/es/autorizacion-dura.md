# Autorización dura (Fase 2)

## Contrato de alcance al crear la tarea

Al crear una tarea puedes incluir `scope_contract` (en la interfaz,
campo «Contrato de alcance autorizado (JSON)» de Nueva tarea; por API,
en el cuerpo de `POST /api/tasks`):

```json
{
  "description": "Prueba del laboratorio",
  "goal": "Revisar https://lab.ejemplo.local/app",
  "scope_contract": {
    "nombre": "Laboratorio",
    "autorizado_por": "Propietario del laboratorio",
    "vence": "2027-01-31T23:59:59Z",
    "objetivos": ["lab.ejemplo.local", "*.lab.ejemplo.local", "192.168.56.0/24"],
    "rutas_permitidas": ["/app"],
    "acciones_prohibidas": ["dos", "exfiltracion"],
    "max_peticiones_por_segundo": 5
  }
}
```

Si el contrato viene, el servidor siempre:

1. Lo valida: campos requeridos, vigencia y objetivos bien formados
   (dominio, `*.dominio`, IP o CIDR). Vencido o inválido = tarea
   rechazada con el motivo en español.
2. Rechaza la tarea si la descripción o la meta mencionan una URL o
   IP fuera del contrato.
3. Registra los objetivos como filas de alcance del operador: esa es
   la allowlist que el sandbox usa para la salida de red (egress).
4. Fuerza `target_gate` activado y `turbo` desactivado: con contrato
   no hay aprobaciones automáticas.
5. Deja un evento de actividad `scope_contract` con quién autorizó,
   quién aprobó (el operador que creó la tarea), vigencia y objetivos.

## Hacerlo obligatorio

```bash
ARTEX_REQUIRE_SCOPE_CONTRACT=1
```

Con esa variable, ninguna tarea se crea sin contrato vigente. Está en
`.env.example` y pasa por `docker-compose.yml`.

## Parada global

Botón **Detener todas las tareas** en la lista de tareas, o por API:

```bash
curl -X POST http://localhost:8787/api/tasks/stop-all \
  -H "Authorization: Bearer <token>"
```

Pausa toda tarea no terminal, deja un evento `stop_all` en cada una
con quién la activó y responde `{paused, skipped, by}`.
