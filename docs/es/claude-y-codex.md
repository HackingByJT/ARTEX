# Claude y Codex en tu ARTEX (Fase 6)

Dos formas de trabajar con Claude y Codex, combinables.

## 1. Modelos Claude/Codex dentro de ARTEX

Presets listos:

```bash
curl http://localhost:8787/api/llm/cloud-presets \
  -H "Authorization: Bearer <token>"
```

| Preset | Formato | Base | Rol |
|---|---|---|---|
| Claude planificador | `anthropic` | `https://api.anthropic.com` (sin `/v1`) | planificador |
| Claude worker económico | `anthropic` | `https://api.anthropic.com` | worker |
| Codex worker | `openai-responses` | `https://api.openai.com/v1` (con `/v1`) | worker |
| OpenAI planificador | `openai-responses` | `https://api.openai.com/v1` | planificador |

Crea el perfil desde Sistema → LLM con el payload del preset y pega tu
clave. Modelos y precios del preset son **de referencia editables**:
verifica el catálogo vigente de tu cuenta y ajústalos; con precios
puestos, `POST /api/llm/cost-estimate` (Fase 5) estima el costo antes
de correr.

**Letra pequeña:** esto usa claves de API de pago por uso. Una
suscripción Claude Pro/Max o ChatGPT/Codex no sirve como clave de API.

Mezcla recomendada: planificador Claude u OpenAI, workers Codex o
Claude económico, respaldo Ollama local gratis (Fase 5).

## 2. Claude Code / Codex CLI operando ARTEX por MCP

ARTEX trae `artex-mcp-server` (stdio, JSON-RPC): expone tareas,
cobertura, hallazgos y reportes, y permite lanzar tareas y retests a
través de la API autenticada. Compílalo:

```bash
go build -o artex-mcp-server ./cmd/artex-mcp-server
```

Variables: `ARTEX_URL` (ej. `http://127.0.0.1:8787`) y `ARTEX_TOKEN`.

- **Claude Code:** copia `docs/es/ejemplos/mcp-claude-code.json` como
  `.mcp.json` en tu proyecto y ajusta ruta y token.
- **Codex CLI:** añade `docs/es/ejemplos/mcp-codex.toml` a
  `~/.codex/config.toml` y ajusta ruta y token.

Con `ARTEX_REQUIRE_SCOPE_CONTRACT=1` (Fase 2), las tareas que lancen
Claude Code o Codex también necesitan contrato de alcance vigente: la
autorización dura aplica igual venga de donde venga la orden. La
herramienta MCP `artex_create_task` acepta el parámetro
`scope_contract` (con `nombre`, `autorizado_por`, `vence` y
`objetivos`) y lo pasa tal cual al servidor, que es quien lo valida.
