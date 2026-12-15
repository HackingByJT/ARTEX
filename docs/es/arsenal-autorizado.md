# Arsenal autorizado (Fase 7)

Más potencia ofensiva, siempre dentro del contrato de alcance. ARTEX
ya trae nuclei, sqlmap, ffuf, dalfox, httpx y nmap; esta fase añade:

## Módulos de verificación con contrato obligatorio

```bash
python3 tools/arsenal/checks.py contrato.json https://lab.ejemplo.local
python3 tools/arsenal/checks.py contrato.json https://lab.ejemplo.local --jwt <token>
```

Chequeos no destructivos: cabeceras de seguridad, CORS que refleja
origen con credenciales, archivos expuestos (`.env`, `.git`,
phpinfo, Actuator, Swagger/OpenAPI), introspección GraphQL y análisis
de JWT (alg none, sin expiración, datos sensibles).

**Sin contrato vigente, o con el objetivo fuera de alcance, no se
envía ni una petición.** La validación reusa `tools/scopeguard/`.

## Plantillas nuclei propias

En `tools/arsenal/plantillas-nuclei/`: `.env` expuesto, `.git`
expuesto, cabeceras de seguridad e introspección GraphQL.

```bash
nuclei -u https://lab.ejemplo.local -t tools/arsenal/plantillas-nuclei/
```

Úsalas solo contra objetivos de tu contrato; nuclei no conoce tu
alcance, así que la lista de objetivos la pones tú desde el contrato.

## Priorización KEV/EPSS

```bash
python3 tools/arsenal/priorizar.py hallazgos.json kev.json epss.json
```

Ordena hallazgos CVE: primero los del catálogo CISA KEV (explotados
en el mundo real, P1), luego por EPSS. Sin red: tú aportas los
archivos KEV/EPSS descargados.

## Laboratorios medibles

Manifiestos de benchmark en `tools/benchmark/laboratorios/` para
DVWA, OWASP Juice Shop y WebGoat. Puntúa una corrida contra tu
laboratorio y compara recall entre versiones:

```bash
python3 tools/benchmark/score.py \
  tools/benchmark/laboratorios/juice-shop.json evidencia-tarea-1.json
```

## Regla de la casa

Potencia máxima contra objetivos autorizados: laboratorio propio,
cliente con contrato escrito o bug bounty dentro de alcance. Fuera
de eso, el arsenal no se usa.
