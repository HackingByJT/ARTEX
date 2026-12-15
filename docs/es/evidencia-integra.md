# Evidencia íntegra (Fase 3)

## Paquete de evidencia por tarea

Botón **Paquete de evidencia** en el detalle de la tarea, o por API:

```bash
curl http://localhost:8787/api/tasks/<id>/evidence-pack \
  -H "Authorization: Bearer <token>" -o evidencia-tarea-<id>.json
```

El paquete (`formato: artex-evidencia-v1`) contiene descripción y meta,
el alcance registrado (filas de alcance y grants de egress), toda la
actividad de la tarea y sus hallazgos.

## Cadena de hashes

Cada entrada de actividad y cada hallazgo lleva
`hash = SHA-256(hash_anterior + campos canónicos)`, empezando desde el
génesis `artex-evidencia-v1`. El paquete cierra con `cabeza_cadena` y
`hash_paquete` (que además ata el alcance y el id de tarea). Alterar,
borrar o reordenar cualquier entrada rompe la cadena.

## Redacción de secretos

Antes de hashear se redactan: cabeceras `Authorization` (Bearer/Basic),
cookies, pares `password/token/api_key/secret/clave/contraseña`, JWT,
claves privadas PEM y credenciales embebidas en URL. Lo redactado se
marca `[REDACTADO]`; el hash cubre el texto ya redactado, así que el
paquete se puede compartir sin filtrar secretos y sigue verificable.

## Verificación

En el servidor:

```bash
curl -X POST http://localhost:8787/api/evidence/verify \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  --data-binary @evidencia-tarea-<id>.json
# {"integro":true,"motivo":"","tarea_id":"...","actividad":N,"hallazgos":M,...}
```

Sin servidor, con el verificador offline (solo biblioteca estándar):

```bash
python3 tools/evidence/verify.py evidencia-tarea-<id>.json
# ÍNTEGRO: tarea <id>, N actividades, M hallazgos, cabeza abc123…
```

Nota honesta: la cadena prueba que el paquete no cambió desde que se
generó; no prueba por sí sola quién lo generó. Para eso, guarda la
`cabeza_cadena` en un lugar independiente (correo, ticket, otro repo)
al cerrar la tarea.
