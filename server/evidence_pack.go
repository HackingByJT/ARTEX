package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

// Fase 3 del fork (evidencia íntegra): paquete de evidencia por tarea
// con cadena de hashes SHA-256 y redacción de secretos.
//
// GET  /api/tasks/{id}/evidence-pack  descarga el paquete JSON.
// POST /api/evidence/verify           recalcula la cadena de un paquete.
//
// Cada entrada de actividad y cada hallazgo lleva hash =
// sha256(hash_anterior + campos canónicos ya redactados). Alterar,
// borrar o reordenar una entrada rompe la cadena y la verificación lo
// detecta. También hay un verificador offline en tools/evidence/.

const evidenceGenesis = "artex-evidencia-v1"

type evidenceEntry struct {
	ID        int64  `json:"id"`
	CreatedAt string `json:"created_at"`
	Kind      string `json:"kind,omitempty"`
	Worker    string `json:"worker,omitempty"`
	Tool      string `json:"tool,omitempty"`
	Summary   string `json:"summary,omitempty"`
	Metadata  string `json:"metadata,omitempty"`
	Hash      string `json:"hash"`
}

type evidenceFinding struct {
	ID                 int64  `json:"id"`
	CreatedAt          string `json:"created_at"`
	Name               string `json:"name,omitempty"`
	VulnClass          string `json:"vuln_class,omitempty"`
	Severity           string `json:"severity,omitempty"`
	Status             string `json:"status,omitempty"`
	VerificationStatus string `json:"verification_status,omitempty"`
	Summary            string `json:"summary,omitempty"`
	Evidence           string `json:"evidence,omitempty"`
	Hash               string `json:"hash"`
}

type evidencePack struct {
	Formato       string            `json:"formato"`
	TareaID       string            `json:"tarea_id"`
	Descripcion   string            `json:"descripcion"`
	Meta          string            `json:"meta"`
	GeneradoEn    string            `json:"generado_en"`
	GeneradoPor   string            `json:"generado_por"`
	Alcance       string            `json:"alcance,omitempty"` // JSON compacto como texto, para verificar offline sin re-serializar
	Actividad     []evidenceEntry   `json:"actividad"`
	Hallazgos     []evidenceFinding `json:"hallazgos"`
	CabezaCadena  string            `json:"cabeza_cadena"`
	HashPaquete   string            `json:"hash_paquete"`
	NotaRedaccion string            `json:"nota_redaccion"`
}

var (
	reBearer   = regexp.MustCompile(`(?i)(authorization\s*:\s*(?:bearer|basic)\s+)[^\s"']+`)
	reCookie   = regexp.MustCompile(`(?i)((?:set-)?cookie\s*:\s*)[^\r\n]+`)
	reKVSecret = regexp.MustCompile(`(?i)\b(password|passwd|pwd|token|api[_-]?key|secret|clave|contraseña)(\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;]+)`)
	reJWT      = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`)
	rePrivKey  = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)
	reURLCreds = regexp.MustCompile(`(https?://)[^/@\s"']+@`)
)

func redactSecrets(s string) string {
	s = rePrivKey.ReplaceAllString(s, "[REDACTADO: clave privada]")
	s = reBearer.ReplaceAllString(s, "${1}[REDACTADO]")
	s = reCookie.ReplaceAllString(s, "${1}[REDACTADO]")
	s = reKVSecret.ReplaceAllString(s, "${1}${2}[REDACTADO]")
	s = reJWT.ReplaceAllString(s, "[REDACTADO: JWT]")
	s = reURLCreds.ReplaceAllString(s, "${1}[REDACTADO]@")
	return s
}

func chainHash(prev string, campos ...string) string {
	h := sha256.New()
	h.Write([]byte(prev))
	for _, c := range campos {
		h.Write([]byte{0})
		h.Write([]byte(c))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (e *evidenceEntry) computeHash(prev string) string {
	return chainHash(prev, strconv.FormatInt(e.ID, 10), e.CreatedAt, e.Kind, e.Worker, e.Tool, e.Summary, e.Metadata)
}

func (f *evidenceFinding) computeHash(prev string) string {
	return chainHash(prev, strconv.FormatInt(f.ID, 10), f.CreatedAt, f.Name, f.VulnClass, f.Severity, f.Status, f.VerificationStatus, f.Summary, f.Evidence)
}

func (p *evidencePack) seal() {
	prev := evidenceGenesis
	for i := range p.Actividad {
		p.Actividad[i].Hash = p.Actividad[i].computeHash(prev)
		prev = p.Actividad[i].Hash
	}
	for i := range p.Hallazgos {
		p.Hallazgos[i].Hash = p.Hallazgos[i].computeHash(prev)
		prev = p.Hallazgos[i].Hash
	}
	p.CabezaCadena = prev
	p.HashPaquete = chainHash(prev, p.TareaID, p.Alcance)
}

// verify devuelve "" si el paquete es íntegro o el motivo del fallo.
func (p *evidencePack) verify() string {
	if p.Formato != "artex-evidencia-v1" {
		return "formato no reconocido"
	}
	prev := evidenceGenesis
	for i := range p.Actividad {
		if p.Actividad[i].computeHash(prev) != p.Actividad[i].Hash {
			return fmt.Sprintf("actividad %d alterada o fuera de orden", p.Actividad[i].ID)
		}
		prev = p.Actividad[i].Hash
	}
	for i := range p.Hallazgos {
		if p.Hallazgos[i].computeHash(prev) != p.Hallazgos[i].Hash {
			return fmt.Sprintf("hallazgo %d alterado o fuera de orden", p.Hallazgos[i].ID)
		}
		prev = p.Hallazgos[i].Hash
	}
	if prev != p.CabezaCadena {
		return "la cabeza de la cadena no coincide (faltan o sobran entradas)"
	}
	if chainHash(prev, p.TareaID, p.Alcance) != p.HashPaquete {
		return "el hash del paquete no coincide (alcance o tarea alterados)"
	}
	return ""
}

func (s *Server) evidencePackHandler(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	taskID, _ := strconv.ParseInt(t.ID, 10, 64)
	pack := evidencePack{
		Formato:       "artex-evidencia-v1",
		TareaID:       t.ID,
		Descripcion:   redactSecrets(t.Description),
		Meta:          redactSecrets(t.Goal),
		GeneradoEn:    time.Now().UTC().Format(time.RFC3339),
		GeneradoPor:   s.approver(r),
		Actividad:     []evidenceEntry{},
		Hallazgos:     []evidenceFinding{},
		NotaRedaccion: "Secretos redactados antes de hashear: Authorization, cookies, password/token/api_key/secret, JWT, claves privadas y credenciales en URL.",
	}
	if as := s.m.Assets(); as != nil {
		if rows, err := as.ListTaskScopeWithSources(taskID); err == nil {
			grants, _ := s.m.PG().TaskEgressGrants(taskID)
			alcance, _ := json.Marshal(map[string]any{"scope": rows, "egress": grants})
			pack.Alcance = redactSecrets(string(alcance))
		}
	}
	since := int64(0)
	for {
		items, cursor, err := t.Store.ActivityList(nil, since, 1000)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		for _, a := range items {
			pack.Actividad = append(pack.Actividad, evidenceEntry{
				ID: a.ID, CreatedAt: a.CreatedAt.UTC().Format(time.RFC3339Nano),
				Kind: a.Kind, Worker: a.Worker, Tool: a.Tool,
				Summary: redactSecrets(a.Summary), Metadata: redactSecrets(string(a.Metadata)),
			})
		}
		if len(items) == 0 || cursor <= since {
			break
		}
		since = cursor
		if len(pack.Actividad) >= 100000 {
			break
		}
	}
	findings, err := s.m.PG().ListFindingsFiltered(db.FindingFilter{TaskID: t.ID}, 10000)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	for _, f := range findings {
		pack.Hallazgos = append(pack.Hallazgos, evidenceFinding{
			ID: f.ID, CreatedAt: f.CreatedAt.UTC().Format(time.RFC3339Nano),
			Name: f.Name, VulnClass: f.VulnClass, Severity: f.Severity, Status: f.Status,
			VerificationStatus: f.VerificationStatus,
			Summary:            redactSecrets(f.Summary), Evidence: redactSecrets(f.Evidence),
		})
	}
	pack.seal()
	body, err := json.MarshalIndent(pack, "", "  ")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"evidencia-tarea-%s.json\"", t.ID))
	w.WriteHeader(200)
	_, _ = w.Write(body)
}

func (s *Server) evidenceVerifyHandler(w http.ResponseWriter, r *http.Request) {
	var pack evidencePack
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20))
	if err := dec.Decode(&pack); err != nil {
		writeErr(w, 400, "paquete no válido: "+err.Error())
		return
	}
	motivo := pack.verify()
	writeJSON(w, 200, map[string]any{
		"integro":   motivo == "",
		"motivo":    motivo,
		"tarea_id":  pack.TareaID,
		"actividad": len(pack.Actividad),
		"hallazgos": len(pack.Hallazgos),
		"cabeza":    strings.TrimSpace(pack.CabezaCadena),
	})
}
