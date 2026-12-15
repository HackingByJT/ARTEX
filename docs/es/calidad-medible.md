# Calidad medible (Fase 4)

## Métricas por tarea

Botón **Calidad** en el detalle de la tarea, o por API:

```bash
curl http://localhost:8787/api/tasks/<id>/quality \
  -H "Authorization: Bearer <token>"
```

Devuelve: total de hallazgos, distribución por severidad, verificación
y estado, mapeo **CWE** y **OWASP Top 10 2021** por clase, falsos
positivos y su tasa, verificados y su tasa, hallazgos con evidencia y
su tasa, y grupos duplicados (misma clase + nombre normalizado).

## Comparar corridas

```bash
curl "http://localhost:8787/api/quality/compare?a=<tarea-vieja>&b=<tarea-nueva>" \
  -H "Authorization: Bearer <token>"
```

Clasifica los hallazgos en **nuevos en B**, **resueltos desde A** y
**persisten**, con CWE/OWASP de cada uno. Sirve para retests: lo que
persiste no se corrigió; lo nuevo puede ser regresión o cobertura nueva.

## Benchmark de laboratorio

Para medir recall y precisión contra vulnerabilidades conocidas, solo
en laboratorios propios o con autorización escrita:

1. Corre una tarea contra tu laboratorio con contrato de alcance.
2. Descarga el paquete de evidencia (Fase 3).
3. Puntúa contra tu manifiesto de esperados:

```bash
python3 tools/benchmark/score.py tools/benchmark/manifiesto.ejemplo.json \
  evidencia-tarea-<id>.json
```

Salida: esperados, detectados, faltantes, hallazgos extra, `recall` y
`precision_aprox`. La precisión es aproximada porque un hallazgo extra
puede ser real aunque no esté en el manifiesto; revísalos antes de
contarlos como falsos positivos.

Repite el benchmark tras cambiar modelo, prompts o presupuesto y
compara números, no impresiones.
