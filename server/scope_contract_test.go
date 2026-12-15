package server

import (
	"strings"
	"testing"
	"time"
)

var scopeNow = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func contratoValido() *scopeContractReq {
	return &scopeContractReq{
		Nombre:        "Laboratorio",
		AutorizadoPor: "Propietario",
		Vence:         "2027-01-31T23:59:59Z",
		Objetivos:     []string{"lab.ejemplo.local", "*.lab.ejemplo.local", "192.168.56.0/24"},
	}
}

func TestScopeContractValidate(t *testing.T) {
	if err := contratoValido().validate(scopeNow); err != nil {
		t.Fatalf("contrato válido rechazado: %v", err)
	}
	vencido := contratoValido()
	vencido.Vence = "2026-01-01T00:00:00Z"
	if err := vencido.validate(scopeNow); err == nil || !strings.Contains(err.Error(), "venció") {
		t.Fatalf("contrato vencido aceptado: %v", err)
	}
	sinObjetivos := contratoValido()
	sinObjetivos.Objetivos = nil
	if err := sinObjetivos.validate(scopeNow); err == nil {
		t.Fatal("contrato sin objetivos aceptado")
	}
	malo := contratoValido()
	malo.Objetivos = []string{"no-es-un-objetivo"}
	if err := malo.validate(scopeNow); err == nil {
		t.Fatal("objetivo inválido aceptado")
	}
}

func TestScopeContractAllowsHost(t *testing.T) {
	c := contratoValido()
	for host, want := range map[string]bool{
		"lab.ejemplo.local":     true,
		"api.lab.ejemplo.local": true,
		"192.168.56.10":         true,
		"192.168.57.10":         false,
		"otro.example.com":      false,
		"ejemplo.local":         false,
	} {
		if got := c.allowsHost(host); got != want {
			t.Errorf("allowsHost(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestScopeContractMentionedHosts(t *testing.T) {
	c := contratoValido()
	if err := c.checkMentionedHosts("Probar https://lab.ejemplo.local/app y 192.168.56.10"); err != nil {
		t.Fatalf("hosts en alcance rechazados: %v", err)
	}
	err := c.checkMentionedHosts("Probar https://fuera.example.com/app")
	if err == nil || !strings.Contains(err.Error(), "fuera.example.com") {
		t.Fatalf("host fuera de alcance aceptado: %v", err)
	}
}

func TestScopeRowForObjetivo(t *testing.T) {
	for objetivo, want := range map[string][2]string{
		"lab.ejemplo.local":   {"root_domain", "lab.ejemplo.local"},
		"*.lab.ejemplo.local": {"root_domain", "lab.ejemplo.local"},
		"192.168.56.0/24":     {"ip", "192.168.56.0/24"},
		"127.0.0.1":           {"ip", "127.0.0.1"},
	} {
		kind, value, err := scopeRowForObjetivo(objetivo)
		if err != nil || kind != want[0] || value != want[1] {
			t.Errorf("scopeRowForObjetivo(%q) = %q,%q,%v; want %q,%q", objetivo, kind, value, err, want[0], want[1])
		}
	}
}

func TestScopeContractRequiredEnv(t *testing.T) {
	t.Setenv("ARTEX_REQUIRE_SCOPE_CONTRACT", "1")
	if !scopeContractRequired() {
		t.Fatal("ARTEX_REQUIRE_SCOPE_CONTRACT=1 no activa el requisito")
	}
	t.Setenv("ARTEX_REQUIRE_SCOPE_CONTRACT", "")
	if scopeContractRequired() {
		t.Fatal("sin variable no debe exigirse contrato")
	}
}
