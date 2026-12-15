package server

import (
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestLocalPresets(t *testing.T) {
	presets := localPresets()
	if len(presets) < 4 {
		t.Fatalf("presets = %d", len(presets))
	}
	roles := map[string]bool{}
	for _, p := range presets {
		roles[p.Rol] = true
		if p.Perfil["format"] != "ollama" {
			t.Fatalf("preset %s formato %v", p.Nombre, p.Perfil["format"])
		}
		if p.Perfil["price_input_per_m"] != 0 || p.ComandoPull == "" {
			t.Fatalf("preset %s incompleto: %+v", p.Nombre, p)
		}
	}
	if !roles["worker"] || !roles["planificador"] {
		t.Fatalf("faltan roles: %v", roles)
	}
}

func TestEstimateCost(t *testing.T) {
	local := &db.LLMProfile{Name: "Ollama", Format: "ollama", Model: "qwen3:8b"}
	if got := estimateCost(local, 1000000, 1000000); got["costo_estimado_eur"] != 0.0 || got["local"] != true {
		t.Fatalf("local debe costar 0: %v", got)
	}
	nube := &db.LLMProfile{Name: "Nube", Format: "openai", Model: "x", PriceInputPerM: 2, PriceOutputPerM: 10}
	got := estimateCost(nube, 120000, 15000)
	// 0.12M*2 + 0.015M*10 = 0.24 + 0.15 = 0.39
	if got["costo_estimado_eur"] != 0.39 {
		t.Fatalf("costo nube = %v, want 0.39", got["costo_estimado_eur"])
	}
}

func TestCloudPresets(t *testing.T) {
	presets := cloudPresets()
	if len(presets) != 4 {
		t.Fatalf("presets nube = %d", len(presets))
	}
	formatos := map[string]bool{}
	for _, p := range presets {
		formatos[p.Perfil["format"].(string)] = true
		if p.Perfil["price_input_per_m"] == 0 {
			t.Fatalf("preset %s sin precio de referencia", p.Nombre)
		}
	}
	if !formatos["anthropic"] || !formatos["openai-responses"] {
		t.Fatalf("faltan formatos: %v", formatos)
	}
}
