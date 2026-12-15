package server

import (
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestMapCWE(t *testing.T) {
	if got := mapCWE("sqli", "Login"); got.CWE != "CWE-89" {
		t.Fatalf("sqli -> %v", got)
	}
	if got := mapCWE("xss", "Reflected"); got.CWE != "CWE-79" {
		t.Fatalf("xss -> %v", got)
	}
	if got := mapCWE("inventada", "Cosa rara"); got.CWE != "sin mapear" {
		t.Fatalf("desconocida -> %v", got)
	}
}

func TestQualityReport(t *testing.T) {
	findings := []*db.DBFinding{
		{ID: 1, VulnClass: "sqli", Name: "SQLi en login", Severity: "high", Status: "pending", VerificationStatus: "verified", Evidence: "proof"},
		{ID: 2, VulnClass: "sqli", Name: "SQLi en login", Severity: "high", Status: "pending", VerificationStatus: "unverified"},
		{ID: 3, VulnClass: "xss", Name: "XSS buscador", Severity: "medium", Status: "false_positive", VerificationStatus: "false_positive"},
	}
	r := qualityReport(findings)
	if r["total_hallazgos"] != 3 || r["falsos_positivos"] != 1 || r["verificados"] != 1 {
		t.Fatalf("conteos mal: %v", r)
	}
	if tasa := r["tasa_falsos_positivos"].(float64); tasa < 0.33 || tasa > 0.34 {
		t.Fatalf("tasa FP = %v", tasa)
	}
	if r["hallazgos_en_duplicado"] != 2 {
		t.Fatalf("duplicados mal: %v", r["grupos_duplicados"])
	}
	if r["por_cwe"].(map[string]int)["CWE-89"] != 2 {
		t.Fatalf("CWE mal: %v", r["por_cwe"])
	}
}

func TestFindingKeyStable(t *testing.T) {
	a := &db.DBFinding{VulnClass: "SQLi", Name: "SQLi en login!"}
	b := &db.DBFinding{VulnClass: "sqli", Name: "sqli en login"}
	if findingKey(a) != findingKey(b) {
		t.Fatalf("claves distintas: %q vs %q", findingKey(a), findingKey(b))
	}
}
