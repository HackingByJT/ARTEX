package server

import (
	"strings"
	"testing"
)

func paqueteEjemplo() *evidencePack {
	p := &evidencePack{
		Formato: "artex-evidencia-v1", TareaID: "7",
		Alcance: `{"scope":[]}`,
		Actividad: []evidenceEntry{
			{ID: 1, CreatedAt: "2026-12-15T10:00:00Z", Kind: "scope_contract", Summary: "contrato aplicado"},
			{ID: 2, CreatedAt: "2026-12-15T10:01:00Z", Kind: "tool", Tool: "http", Summary: "GET /app 200"},
		},
		Hallazgos: []evidenceFinding{
			{ID: 3, CreatedAt: "2026-12-15T10:02:00Z", Name: "XSS", Severity: "medium", Evidence: "payload reflejado"},
		},
	}
	p.seal()
	return p
}

func TestEvidencePackVerify(t *testing.T) {
	if motivo := paqueteEjemplo().verify(); motivo != "" {
		t.Fatalf("paquete íntegro rechazado: %s", motivo)
	}
	alterado := paqueteEjemplo()
	alterado.Actividad[1].Summary = "GET /admin 200"
	if motivo := alterado.verify(); motivo == "" {
		t.Fatal("actividad alterada no detectada")
	}
	borrado := paqueteEjemplo()
	borrado.Actividad = borrado.Actividad[:1]
	if motivo := borrado.verify(); motivo == "" {
		t.Fatal("entrada borrada no detectada")
	}
	alcance := paqueteEjemplo()
	alcance.Alcance = `{"scope":["otro"]}`
	if motivo := alcance.verify(); motivo == "" {
		t.Fatal("alcance alterado no detectado")
	}
}

func TestRedactSecrets(t *testing.T) {
	in := "Authorization: Bearer abc123secreto\nCookie: sesion=xyz\npassword=hunter2 token: abc\nhttps://user:pass@lab.ejemplo.local/ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
	out := redactSecrets(in)
	for _, secreto := range []string{"abc123secreto", "sesion=xyz", "hunter2", "user:pass", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"} {
		if strings.Contains(out, secreto) {
			t.Errorf("secreto no redactado: %s en %q", secreto, out)
		}
	}
	if !strings.Contains(out, "lab.ejemplo.local") {
		t.Errorf("la redacción borró el host: %q", out)
	}
}
