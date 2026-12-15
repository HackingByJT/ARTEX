# Modo gratis/local (Fase 5)

ARTEX ya soportaba Ollama sin clave; esta fase lo deja listo para usar
sin pagar APIs.

## Presets por hardware

```bash
curl http://localhost:8787/api/llm/local-presets \
  -H "Authorization: Bearer <token>"
```

Devuelve 5 presets con RAM mínima, rol recomendado, comando
`ollama pull` y el payload de perfil listo para crear:

| Nivel | RAM | Rol | Modelo |
|---|---|---|---|
| ligero | 8 GB | worker | qwen3:4b |
| equilibrado | 16 GB | worker | qwen3:8b |
| equilibrado | 16 GB | planificador | qwen3:14b |
| potente | 32 GB | planificador | qwen3:32b |
| equilibrado | 16 GB | worker (código) | qwen2.5-coder:14b |

Todos usan formato `ollama`, base `http://127.0.0.1:11434/v1`, sin
clave y precios en cero.

## Ollama en Docker (opcional)

```bash
docker compose --profile local up -d ollama
docker compose exec ollama ollama pull qwen3:8b
```

El servicio `ollama` solo arranca con el perfil `local`; el stack
normal no cambia. Si Ollama corre en el host, no necesitas este
servicio: el preset ya apunta a `127.0.0.1:11434`.

## Ruteo recomendado

Planificador con el modelo local más grande que tu RAM permita;
workers con el preset equilibrado o ligero. En la tarea, ordena la
cadena de perfiles con el planificador primero y el worker después, o
activa rotación si quieres repartir workers entre perfiles locales.
Mezcla válida: planificador en la nube + workers locales para bajar
costo sin perder tanta calidad de planificación.

## Estimación de costo antes de correr

```bash
curl -X POST http://localhost:8787/api/llm/cost-estimate \
  -H "Authorization: Bearer <token>" -H "Content-Type: application/json" \
  -d '{"horas": 2}'
# o con tokens explícitos:
# -d '{"tokens_entrada": 500000, "tokens_salida": 60000}'
```

Estima por perfil: Ollama/local = **0**; nube = precios por millón del
perfil (EUR, como el libro de costos). Sin tokens explícitos asume
120k de entrada y 15k de salida por hora activa, y lo declara en la
respuesta. Perfiles de nube sin precios se marcan
`precio_definido: false`: su costo no es fiable hasta definirlos.
