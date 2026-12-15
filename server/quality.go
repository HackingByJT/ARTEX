package server

import (
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/Autumn-27/artex/db"
)

// Fase 4 del fork (calidad medible):
//   GET /api/tasks/{id}/quality          métricas de hallazgos de la tarea
//   GET /api/quality/compare?a=<id>&b=<id>  diff de hallazgos entre corridas
//
// Incluye tasa de falsos positivos, verificación, severidades, mapeo
// CWE/OWASP por clase y grupos duplicados. El benchmark de laboratorio
// vive en tools/benchmark/.

type cweOwasp struct {
	CWE   string `json:"cwe"`
	OWASP string `json:"owasp"`
}

var cweRules = []struct {
	patrones []string
	mapa     cweOwasp
}{
	{[]string{"sqli", "sql_injection", "sql injection"}, cweOwasp{"CWE-89", "A03:2021 Injection"}},
	{[]string{"xss", "cross_site_scripting", "cross-site scripting"}, cweOwasp{"CWE-79", "A03:2021 Injection"}},
	{[]string{"ssrf", "server_side_request_forgery"}, cweOwasp{"CWE-918", "A10:2021 SSRF"}},
	{[]string{"idor", "bola", "broken_access", "access_control", "authz"}, cweOwasp{"CWE-862", "A01:2021 Broken Access Control"}},
	{[]string{"auth_bypass", "authentication", "session"}, cweOwasp{"CWE-287", "A07:2021 Identification and Authentication Failures"}},
	{[]string{"csrf", "cross_site_request_forgery"}, cweOwasp{"CWE-352", "A01:2021 Broken Access Control"}},
	{[]string{"rce", "command_injection", "code_execution", "deserialization"}, cweOwasp{"CWE-78", "A03:2021 Injection"}},
	{[]string{"path_traversal", "lfi", "directory_traversal"}, cweOwasp{"CWE-22", "A01:2021 Broken Access Control"}},
	{[]string{"xxe", "xml_external"}, cweOwasp{"CWE-611", "A05:2021 Security Misconfiguration"}},
	{[]string{"upload", "file_upload"}, cweOwasp{"CWE-434", "A04:2021 Insecure Design"}},
	{[]string{"crypto", "weak_cipher", "tls", "ssl"}, cweOwasp{"CWE-327", "A02:2021 Cryptographic Failures"}},
	{[]string{"info_disclosure", "information_disclosure", "exposure", "leak"}, cweOwasp{"CWE-200", "A01:2021 Broken Access Control"}},
	{[]string{"misconfig", "security_header", "cors"}, cweOwasp{"CWE-16", "A05:2021 Security Misconfiguration"}},
	{[]string{"ssti", "template_injection"}, cweOwasp{"CWE-1336", "A03:2021 Injection"}},
	{[]string{"open_redirect", "redirect"}, cweOwasp{"CWE-601", "A01:2021 Broken Access Control"}},
	{[]string{"race", "race_condition"}, cweOwasp{"CWE-362", "A04:2021 Insecure Design"}},
	{[]string{"dos", "denial_of_service"}, cweOwasp{"CWE-400", "A04:2021 Insecure Design"}},
}

func mapCWE(vulnClass, name string) cweOwasp {
	texto := strings.ToLower(vulnClass + " " + name)
	for _, regla := range cweRules {
		for _, patron := range regla.patrones {
			if strings.Contains(texto, patron) {
				return regla.mapa
			}
		}
	}
	return cweOwasp{"sin mapear", "sin mapear"}
}

var reNoAlfanum = regexp.MustCompile(`[^a-z0-9]+`)

// findingKey identifica un hallazgo entre corridas: clase + nombre
// normalizado. Estable ante cambios de redacción menores del resumen.
func findingKey(f *db.DBFinding) string {
	clase := reNoAlfanum.ReplaceAllString(strings.ToLower(f.VulnClass), "_")
	nombre := strings.Trim(reNoAlfanum.ReplaceAllString(strings.ToLower(f.Name), " "), " ")
	if nombre == "" {
		nombre = strings.Trim(reNoAlfanum.ReplaceAllString(strings.ToLower(f.Summary), " "), " ")
		if len(nombre) > 80 {
			nombre = nombre[:80]
		}
	}
	return clase + "|" + nombre
}

func qualityReport(findings []*db.DBFinding) map[string]any {
	porSeveridad := map[string]int{}
	porVerificacion := map[string]int{}
	porEstado := map[string]int{}
	porCWE := map[string]int{}
	porOWASP := map[string]int{}
	grupos := map[string][]int64{}
	falsosPositivos := 0
	verificados := 0
	conEvidencia := 0
	for _, f := range findings {
		porSeveridad[strings.ToLower(f.Severity)]++
		porVerificacion[f.VerificationStatus]++
		porEstado[f.Status]++
		mapa := mapCWE(f.VulnClass, f.Name)
		porCWE[mapa.CWE]++
		porOWASP[mapa.OWASP]++
		grupos[findingKey(f)] = append(grupos[findingKey(f)], f.ID)
		if f.Status == "false_positive" || f.VerificationStatus == "false_positive" {
			falsosPositivos++
		}
		if f.VerificationStatus == "verified" {
			verificados++
		}
		if strings.TrimSpace(f.Evidence) != "" {
			conEvidencia++
		}
	}
	duplicados := []map[string]any{}
	for clave, ids := range grupos {
		if len(ids) > 1 {
			duplicados = append(duplicados, map[string]any{"clave": clave, "hallazgos": ids})
		}
	}
	sort.Slice(duplicados, func(i, j int) bool { return duplicados[i]["clave"].(string) < duplicados[j]["clave"].(string) })
	total := len(findings)
	tasa := func(n int) float64 {
		if total == 0 {
			return 0
		}
		return float64(n) / float64(total)
	}
	return map[string]any{
		"total_hallazgos":       total,
		"por_severidad":         porSeveridad,
		"por_verificacion":      porVerificacion,
		"por_estado":            porEstado,
		"por_cwe":               porCWE,
		"por_owasp":             porOWASP,
		"falsos_positivos":      falsosPositivos,
		"tasa_falsos_positivos": tasa(falsosPositivos),
		"verificados":           verificados,
		"tasa_verificados":      tasa(verificados),
		"con_evidencia":         conEvidencia,
		"tasa_con_evidencia":    tasa(conEvidencia),
		"grupos_duplicados":     duplicados,
		"hallazgos_en_duplicado": func() int {
			n := 0
			for _, g := range duplicados {
				n += len(g["hallazgos"].([]int64))
			}
			return n
		}(),
	}
}

func (s *Server) taskFindings(taskID string) ([]*db.DBFinding, error) {
	return s.m.PG().ListFindingsFiltered(db.FindingFilter{TaskID: taskID}, 10000)
}

func (s *Server) taskQualityHandler(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	findings, err := s.taskFindings(t.ID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	reporte := qualityReport(findings)
	reporte["tarea_id"] = t.ID
	writeJSON(w, 200, reporte)
}

func (s *Server) qualityCompareHandler(w http.ResponseWriter, r *http.Request) {
	aID, bID := r.URL.Query().Get("a"), r.URL.Query().Get("b")
	if aID == "" || bID == "" {
		writeErr(w, 400, "usa ?a=<tarea>&b=<tarea>")
		return
	}
	indice := func(taskID string) (map[string]*db.DBFinding, error) {
		findings, err := s.taskFindings(taskID)
		if err != nil {
			return nil, err
		}
		out := map[string]*db.DBFinding{}
		for _, f := range findings {
			out[findingKey(f)] = f
		}
		return out, nil
	}
	a, err := indice(aID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	b, err := indice(bID)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	resumen := func(f *db.DBFinding) map[string]any {
		mapa := mapCWE(f.VulnClass, f.Name)
		return map[string]any{"id": f.ID, "nombre": f.Name, "clase": f.VulnClass,
			"severidad": f.Severity, "verificacion": f.VerificationStatus,
			"cwe": mapa.CWE, "owasp": mapa.OWASP}
	}
	nuevos, resueltos, persisten := []map[string]any{}, []map[string]any{}, []map[string]any{}
	for clave, f := range b {
		if _, ok := a[clave]; ok {
			persisten = append(persisten, resumen(f))
		} else {
			nuevos = append(nuevos, resumen(f))
		}
	}
	for clave, f := range a {
		if _, ok := b[clave]; !ok {
			resueltos = append(resueltos, resumen(f))
		}
	}
	writeJSON(w, 200, map[string]any{
		"a": aID, "b": bID,
		"nuevos_en_b": nuevos, "resueltos_desde_a": resueltos, "persisten": persisten,
		"conteos": map[string]int{"nuevos": len(nuevos), "resueltos": len(resueltos), "persisten": len(persisten)},
	})
}
