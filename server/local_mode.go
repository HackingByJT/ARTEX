package server

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

// Fase 5 del fork (modo gratis/local):
//   GET  /api/llm/local-presets   presets Ollama por nivel de hardware
//   POST /api/llm/cost-estimate   estimación de costo antes de correr
//
// Los presets son payloads listos para crear el perfil LLM (formato
// ollama, sin clave, precios en cero). El ruteo recomendado: modelo
// grande para planificador, modelo rápido para workers.

type localPreset struct {
	Nombre      string         `json:"nombre"`
	Nivel       string         `json:"nivel"`
	RAMMinimaGB int            `json:"ram_minima_gb"`
	Rol         string         `json:"rol"`
	Nota        string         `json:"nota"`
	ComandoPull string         `json:"comando_pull"`
	Perfil      map[string]any `json:"perfil"`
}

func ollamaPerfil(nombre, modelo string, contextoK int) map[string]any {
	return map[string]any{
		"name": nombre, "format": "ollama", "base_url": agent.DefaultOllamaBaseURL,
		"model": modelo, "context_window_k": contextoK,
		"price_input_per_m": 0, "price_output_per_m": 0,
		"price_cache_read_per_m": 0, "price_cache_write_per_m": 0,
	}
}

func localPresets() []localPreset {
	return []localPreset{
		{
			Nombre: "Local ligero (worker)", Nivel: "ligero", RAMMinimaGB: 8, Rol: "worker",
			Nota:        "Para equipos modestos; workers rápidos, planificador en la nube o en el preset equilibrado.",
			ComandoPull: "ollama pull qwen3:4b",
			Perfil:      ollamaPerfil("Ollama ligero (qwen3:4b)", "qwen3:4b", 128),
		},
		{
			Nombre: "Local equilibrado (worker)", Nivel: "equilibrado", RAMMinimaGB: 16, Rol: "worker",
			Nota:        "Buen balance velocidad/calidad para workers en español e inglés.",
			ComandoPull: "ollama pull qwen3:8b",
			Perfil:      ollamaPerfil("Ollama equilibrado (qwen3:8b)", "qwen3:8b", 128),
		},
		{
			Nombre: "Local equilibrado (planificador)", Nivel: "equilibrado", RAMMinimaGB: 16, Rol: "planificador",
			Nota:        "Razonamiento más fuerte para planificar; más lento por turno.",
			ComandoPull: "ollama pull qwen3:14b",
			Perfil:      ollamaPerfil("Ollama planificador (qwen3:14b)", "qwen3:14b", 128),
		},
		{
			Nombre: "Local potente (planificador)", Nivel: "potente", RAMMinimaGB: 32, Rol: "planificador",
			Nota:        "Para estaciones con GPU o mucha RAM; el planificador local más capaz de los presets.",
			ComandoPull: "ollama pull qwen3:32b",
			Perfil:      ollamaPerfil("Ollama potente (qwen3:32b)", "qwen3:32b", 128),
		},
		{
			Nombre: "Local código (worker)", Nivel: "equilibrado", RAMMinimaGB: 16, Rol: "worker",
			Nota:        "Orientado a código y herramientas; útil en tareas con mucho scripting.",
			ComandoPull: "ollama pull qwen2.5-coder:14b",
			Perfil:      ollamaPerfil("Ollama código (qwen2.5-coder:14b)", "qwen2.5-coder:14b", 128),
		},
	}
}

func (s *Server) localPresetsHandler(w http.ResponseWriter, r *http.Request) {
	profiles, _ := s.m.PG().ListProfiles()
	locales := []map[string]any{}
	for _, p := range profiles {
		if strings.EqualFold(p.Format, "ollama") {
			locales = append(locales, map[string]any{"id": p.ID, "nombre": p.Name, "modelo": p.Model})
		}
	}
	writeJSON(w, 200, map[string]any{
		"presets":           localPresets(),
		"perfiles_locales":  locales,
		"ruteo_recomendado": "Planificador con el modelo local más grande que tu RAM permita; workers con el preset equilibrado o ligero. En la tarea, ordena la cadena de perfiles: primero el planificador local, luego el worker local; sin claves ni costo por token.",
		"base_url":          agent.DefaultOllamaBaseURL,
	})
}

type costEstimateReq struct {
	ProfileIDs    []int64 `json:"profile_ids"`
	Horas         float64 `json:"horas"`
	TokensEntrada int64   `json:"tokens_entrada"`
	TokensSalida  int64   `json:"tokens_salida"`
}

// estimateCost calcula el costo estimado por perfil. Los perfiles
// ollama/locales cuestan 0; los de nube usan sus precios por millón
// (EUR, como el libro de costos existente). Sin tokens explícitos se
// asume un ritmo típico documentado en la respuesta.
func estimateCost(p *db.LLMProfile, entrada, salida int64) map[string]any {
	esLocal := strings.EqualFold(p.Format, "ollama")
	costo := 0.0
	if !esLocal {
		costo = float64(entrada)/1e6*p.PriceInputPerM + float64(salida)/1e6*p.PriceOutputPerM
	}
	return map[string]any{
		"perfil_id": p.ID, "nombre": p.Name, "modelo": p.Model, "formato": p.Format,
		"local": esLocal, "costo_estimado_eur": math.Round(costo*10000) / 10000,
		"precio_definido": esLocal || p.PriceInputPerM > 0 || p.PriceOutputPerM > 0,
	}
}

func (s *Server) costEstimateHandler(w http.ResponseWriter, r *http.Request) {
	var req costEstimateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	entrada, salida := req.TokensEntrada, req.TokensSalida
	supuesto := ""
	if entrada <= 0 && salida <= 0 {
		horas := req.Horas
		if horas <= 0 {
			horas = 1
		}
		// Ritmo típico observado en tareas autónomas: ~120k tokens de
		// entrada y ~15k de salida por hora de corrida activa.
		entrada = int64(120000 * horas)
		salida = int64(15000 * horas)
		supuesto = "Sin tokens explícitos: se asumen 120k de entrada y 15k de salida por hora activa. Ajusta con tokens_entrada/tokens_salida."
	}
	profiles, err := s.m.PG().ListProfiles()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	quiero := map[int64]bool{}
	for _, id := range req.ProfileIDs {
		quiero[id] = true
	}
	estimaciones := []map[string]any{}
	for _, p := range profiles {
		if len(quiero) > 0 && !quiero[p.ID] {
			continue
		}
		estimaciones = append(estimaciones, estimateCost(p, entrada, salida))
	}
	writeJSON(w, 200, map[string]any{
		"tokens_entrada": entrada, "tokens_salida": salida,
		"supuesto": supuesto, "estimaciones": estimaciones,
		"nota": "Perfiles Ollama/locales: costo 0. Perfiles de nube sin precios definidos se marcan precio_definido=false y su costo no es fiable.",
	})
}

// Fase 6 del fork: presets de nube (Claude y Codex/OpenAI).
//   GET /api/llm/cloud-presets
// Payloads listos para crear el perfil; la clave la pone el operador.
// Los precios son de referencia y editables: verificar antes de usar.

type cloudPreset struct {
	Nombre string         `json:"nombre"`
	Rol    string         `json:"rol"`
	Nota   string         `json:"nota"`
	Perfil map[string]any `json:"perfil"`
}

func cloudPresets() []cloudPreset {
	return []cloudPreset{
		{
			Nombre: "Claude planificador", Rol: "planificador",
			Nota: "Formato anthropic nativo. Base sin /v1: ARTEX añade /v1/messages. Ajusta modelo y precios al catálogo vigente.",
			Perfil: map[string]any{
				"name": "Claude planificador", "format": "anthropic",
				"base_url": "https://api.anthropic.com", "model": "claude-sonnet-4-5",
				"context_window_k": 200, "reasoning_effort": "high",
				"price_input_per_m": 3, "price_output_per_m": 15,
				"price_cache_read_per_m": 0.3, "price_cache_write_per_m": 3.75,
			},
		},
		{
			Nombre: "Claude worker económico", Rol: "worker",
			Nota: "Modelo rápido y barato para workers; sube a Sonnet si la calidad del benchmark lo pide.",
			Perfil: map[string]any{
				"name": "Claude worker", "format": "anthropic",
				"base_url": "https://api.anthropic.com", "model": "claude-haiku-4-5",
				"context_window_k":  200,
				"price_input_per_m": 1, "price_output_per_m": 5,
				"price_cache_read_per_m": 0.1, "price_cache_write_per_m": 1.25,
			},
		},
		{
			Nombre: "Codex worker", Rol: "worker",
			Nota: "Formato openai-responses. Base con /v1. Modelo por defecto vigente del formato (gpt-5 se apagó el 2026-12-11); ajusta precios al catálogo de tu cuenta. OpenAI puede rechazar prompts ofensivos con cyber_policy: deja un segundo perfil en la cadena de respaldo.",
			Perfil: map[string]any{
				"name": "Codex worker", "format": "openai-responses",
				"base_url": "https://api.openai.com/v1", "model": "gpt-6.2-sol",
				"context_window_k": 400, "reasoning_effort": "medium",
				"price_input_per_m": 1.25, "price_output_per_m": 10,
				"price_cache_read_per_m": 0.125, "price_cache_write_per_m": 0,
			},
		},
		{
			Nombre: "OpenAI planificador", Rol: "planificador",
			Nota: "Alternativa de planificador en OpenAI; mezcla válida con workers Claude u Ollama local. Si OpenAI responde cyber_policy no es error de configuración: la cadena de respaldo pasa al siguiente perfil.",
			Perfil: map[string]any{
				"name": "OpenAI planificador", "format": "openai-responses",
				"base_url": "https://api.openai.com/v1", "model": "gpt-6.2-sol",
				"context_window_k": 400, "reasoning_effort": "high",
				"price_input_per_m": 1.25, "price_output_per_m": 10,
				"price_cache_read_per_m": 0.125, "price_cache_write_per_m": 0,
			},
		},
	}
}

func (s *Server) cloudPresetsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"presets": cloudPresets(),
		"nota":    "Requieren clave de API de pago por uso (la suscripción Claude/ChatGPT no sirve como clave). Modelos y precios son de referencia editables: verifica el catálogo vigente de tu cuenta. Mezcla recomendada: planificador Claude u OpenAI, workers Codex/Claude económico, respaldo Ollama local gratis.",
	})
}
