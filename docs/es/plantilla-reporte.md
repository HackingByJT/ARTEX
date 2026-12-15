# Plantilla de reporte en español

Usa esta estructura para el reporte final de cada tarea. Todo hallazgo
sin evidencia ligada se marca como **no confirmado**, nunca como
confirmado.

## Resumen ejecutivo

- Objetivo y alcance autorizado (contrato, vigencia, quién autorizó).
- Periodo de la prueba y ventana de tiempo usada.
- Conteo de hallazgos por severidad: críticos, altos, medios, bajos,
  informativos.

## Alcance y método

- Activos dentro de alcance y activos excluidos.
- Enfoque: exploración autónoma con planificador y workers,
  aprobaciones humanas registradas y límites de ruido aplicados.
- Herramientas y modelos utilizados.

## Hallazgos

Para cada hallazgo:

### [Severidad] Título claro del hallazgo

- **Activo afectado:**
- **Estado:** confirmado con evidencia / no confirmado / corregido
  (retest) / no reproducible.
- **Descripción:** qué es y por qué importa, en lenguaje claro.
- **Evidencia:** request/response o salida que lo prueba, ligada al
  tráfico capturado.
- **Impacto:** qué podría hacer un atacante con esto.
- **Remediación:** corrección concreta y verificable.
- **Referencias:** CWE / OWASP cuando aplique.

## Cobertura

- Activos probados contra activos en alcance.
- Direcciones exploradas y direcciones descartadas, con motivo.

## Limitaciones

- Qué no se probó y por qué (alcance, tiempo, presupuesto, bloqueos).
- Falsos positivos descartados durante la verificación.

## Anexos

- Línea de tiempo de la tarea.
- Aprobaciones humanas y decisiones registradas.
- Paquete de evidencia exportado.
