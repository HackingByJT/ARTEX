# Contrato de alcance autorizado

Antes de ejecutar cualquier tarea, el operador declara un contrato de
alcance en JSON. Sin contrato vigente, la tarea no arranca. El
validador `tools/scopeguard/scopeguard.py` comprueba el contrato y
responde si un objetivo concreto está dentro de alcance.

## Campos

| Campo | Tipo | Descripción |
| --- | --- | --- |
| `nombre` | texto | Nombre del compromiso o laboratorio. |
| `autorizado_por` | texto | Quién autorizó la prueba (propietario, cliente, programa). |
| `vence` | fecha ISO 8601 | Momento en que la autorización expira. |
| `objetivos` | lista | Dominios (`ejemplo.com`, `*.ejemplo.com`), IPs o CIDR permitidos. |
| `rutas_permitidas` | lista | Prefijos de ruta permitidos; vacío = todas. |
| `acciones_prohibidas` | lista | Acciones que nunca se ejecutan (p. ej. `dos`, `exfiltracion`). |
| `max_peticiones_por_segundo` | número | Límite de ruido contra el objetivo. |

## Ejemplo

Ver `alcance.ejemplo.json` en esta carpeta. Es una plantilla de
laboratorio: sustituye los valores por los de tu autorización real.

## Uso del validador

```bash
python3 tools/scopeguard/scopeguard.py validar docs/es/alcance.ejemplo.json
python3 tools/scopeguard/scopeguard.py permitir docs/es/alcance.ejemplo.json https://lab.ejemplo.local/app
```

El comando `permitir` sale con código 0 solo si el objetivo está
dentro de alcance y el contrato no ha vencido; en caso contrario sale
con código 1 y explica el motivo.
