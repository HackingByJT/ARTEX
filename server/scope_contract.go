package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

// Fase 2 del fork (autorización dura): contrato de alcance autorizado.
//
// Una tarea puede declarar un contrato de alcance al crearse
// (scope_contract en POST /api/tasks). Si viene, se valida siempre:
// campos requeridos, vigencia, objetivos bien formados y que ningún
// host mencionado en la descripción/meta quede fuera de alcance. Al
// crear la tarea, los objetivos se registran como filas de alcance del
// operador (la misma allowlist que usa el sandbox egress), se fuerza
// target_gate=on y turbo=off, y queda un evento de actividad con quién
// autorizó y quién aprobó.
//
// Con ARTEX_REQUIRE_SCOPE_CONTRACT=1 el contrato es obligatorio: sin
// contrato vigente la tarea no se crea.

type scopeContractReq struct {
	Nombre                  string   `json:"nombre"`
	AutorizadoPor           string   `json:"autorizado_por"`
	Vence                   string   `json:"vence"`
	Objetivos               []string `json:"objetivos"`
	RutasPermitidas         []string `json:"rutas_permitidas,omitempty"`
	AccionesProhibidas      []string `json:"acciones_prohibidas,omitempty"`
	MaxPeticionesPorSegundo float64  `json:"max_peticiones_por_segundo,omitempty"`
}

func scopeContractRequired() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ARTEX_REQUIRE_SCOPE_CONTRACT"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func (c *scopeContractReq) validate(now time.Time) error {
	if strings.TrimSpace(c.Nombre) == "" {
		return fmt.Errorf("contrato de alcance: falta el campo nombre")
	}
	if strings.TrimSpace(c.AutorizadoPor) == "" {
		return fmt.Errorf("contrato de alcance: falta el campo autorizado_por")
	}
	vence, err := time.Parse(time.RFC3339, strings.TrimSpace(c.Vence))
	if err != nil {
		return fmt.Errorf("contrato de alcance: vence debe ser una fecha ISO 8601 (RFC 3339)")
	}
	if !vence.After(now) {
		return fmt.Errorf("contrato de alcance: el contrato venció el %s", c.Vence)
	}
	if len(c.Objetivos) == 0 {
		return fmt.Errorf("contrato de alcance: objetivos debe ser una lista no vacía")
	}
	for _, objetivo := range c.Objetivos {
		if _, _, err := scopeRowForObjetivo(objetivo); err != nil {
			return err
		}
	}
	if c.MaxPeticionesPorSegundo < 0 {
		return fmt.Errorf("contrato de alcance: max_peticiones_por_segundo no puede ser negativo")
	}
	return nil
}

// scopeRowForObjetivo mapea un objetivo del contrato a la fila de
// alcance del operador (kind, value) que entiende AddOperatorScope.
func scopeRowForObjetivo(objetivo string) (string, string, error) {
	o := strings.TrimSpace(strings.ToLower(objetivo))
	if o == "" {
		return "", "", fmt.Errorf("contrato de alcance: objetivo vacío")
	}
	if ip := net.ParseIP(o); ip != nil {
		return "ip", o, nil
	}
	if _, _, err := net.ParseCIDR(o); err == nil {
		return "ip", o, nil
	}
	host := strings.TrimPrefix(o, "*.")
	if !strings.Contains(host, ".") || strings.ContainsAny(host, "/: \t") {
		return "", "", fmt.Errorf("contrato de alcance: objetivo no válido %q (usa dominio, *.dominio, IP o CIDR)", objetivo)
	}
	return "root_domain", host, nil
}

func (c *scopeContractReq) allowsHost(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" {
		return false
	}
	for _, objetivo := range c.Objetivos {
		o := strings.TrimSpace(strings.ToLower(objetivo))
		if ip := net.ParseIP(o); ip != nil {
			if host == o {
				return true
			}
			continue
		}
		if _, red, err := net.ParseCIDR(o); err == nil {
			if hip := net.ParseIP(host); hip != nil && red.Contains(hip) {
				return true
			}
			continue
		}
		if strings.HasPrefix(o, "*.") {
			sufijo := o[1:]
			if strings.HasSuffix(host, sufijo) && host != sufijo[1:] {
				return true
			}
			continue
		}
		if host == o || strings.HasSuffix(host, "."+o) {
			return true
		}
	}
	return false
}

// checkMentionedHosts rechaza la tarea si la descripción/meta menciona
// una URL o IP fuera del contrato. Solo se revisan hosts explícitos
// (URLs e IP literales) para no bloquear texto libre.
func (c *scopeContractReq) checkMentionedHosts(texto string) error {
	hosts := map[string]bool{}
	for _, raw := range reURL.FindAllString(texto, -1) {
		if u, err := url.Parse(strings.TrimRight(raw, ".,);]")); err == nil && u.Hostname() != "" {
			hosts[strings.ToLower(u.Hostname())] = true
		}
	}
	for _, m := range reIPPort.FindAllStringSubmatch(texto, -1) {
		if net.ParseIP(m[1]) != nil {
			hosts[m[1]] = true
		}
	}
	fuera := []string{}
	for host := range hosts {
		if !c.allowsHost(host) {
			fuera = append(fuera, host)
		}
	}
	if len(fuera) > 0 {
		sort.Strings(fuera)
		return fmt.Errorf("contrato de alcance: la tarea menciona objetivos fuera de alcance: %s", strings.Join(fuera, ", "))
	}
	return nil
}

// applyScopeContract registra los objetivos como alcance del operador
// y deja el evento de auditoría. Se llama tras crear la tarea y antes
// de lanzarla.
func (s *Server) applyScopeContract(t *Task, c *scopeContractReq, operador string) error {
	as := s.m.Assets()
	if as == nil {
		return fmt.Errorf("contrato de alcance: el almacén de activos no está habilitado")
	}
	var taskID int64
	fmt.Sscan(t.ID, &taskID)
	reason := fmt.Sprintf("Contrato de alcance «%s» autorizado por %s, vence %s, aprobado por %s",
		strings.TrimSpace(c.Nombre), strings.TrimSpace(c.AutorizadoPor), c.Vence, operador)
	seen := map[string]bool{}
	for _, objetivo := range c.Objetivos {
		kind, value, err := scopeRowForObjetivo(objetivo)
		if err != nil {
			return err
		}
		key := kind + "|" + value
		if seen[key] {
			continue
		}
		seen[key] = true
		if _, err := as.AddOperatorScope(taskID, kind, value, reason); err != nil {
			return fmt.Errorf("contrato de alcance: no se pudo registrar %s: %w", objetivo, err)
		}
	}
	metadata, _ := json.Marshal(map[string]any{
		"scope_contract": map[string]any{
			"nombre": c.Nombre, "autorizado_por": c.AutorizadoPor, "vence": c.Vence,
			"objetivos": c.Objetivos, "rutas_permitidas": c.RutasPermitidas,
			"acciones_prohibidas":        c.AccionesProhibidas,
			"max_peticiones_por_segundo": c.MaxPeticionesPorSegundo,
			"aprobado_por":               operador,
		},
	})
	summary := fmt.Sprintf("Contrato de alcance «%s» aplicado: %d objetivo(s), autorizado por %s, vence %s, aprobado por %s. Target gate forzado ON, turbo forzado OFF.",
		c.Nombre, len(c.Objetivos), c.AutorizadoPor, c.Vence, operador)
	s.engine.emitActivity(t, db.Activity{Worker: "system", Kind: "scope_contract", Summary: summary, Detail: summary, Metadata: metadata})
	return nil
}

// stopAllTasks es la parada global: pausa toda tarea no terminal.
// POST /api/tasks/stop-all
func (s *Server) stopAllTasks(w http.ResponseWriter, r *http.Request) {
	operador := s.approver(r)
	pausadas := []string{}
	omitidas := []map[string]string{}
	for _, t := range s.m.List() {
		if _, err := s.applyTaskControl(t, "pause"); err != nil {
			omitidas = append(omitidas, map[string]string{"id": t.ID, "error": err.Error()})
			continue
		}
		pausadas = append(pausadas, t.ID)
		summary := fmt.Sprintf("Parada global activada por %s: tarea pausada.", operador)
		s.engine.emitActivity(t, db.Activity{Worker: "system", Kind: "stop_all", Summary: summary, Detail: summary})
	}
	sort.Strings(pausadas)
	writeJSON(w, 200, map[string]any{"paused": pausadas, "skipped": omitidas, "by": operador})
}
