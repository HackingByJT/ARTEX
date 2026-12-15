#!/usr/bin/env python3
"""Prioriza hallazgos CVE con KEV/EPSS (Fase 7), sin red.

Uso:
    priorizar.py <hallazgos.json> <kev.json> <epss.json>

- hallazgos.json: lista de objetos con al menos {"cve": "CVE-..."}.
- kev.json: catálogo CISA KEV (formato oficial: {"vulnerabilities":
  [{"cveID": ...}]}) o lista simple de CVE.
- epss.json: mapa {"CVE-...": 0.97} o lista [{"cve":..., "epss":...}].

Orden: primero KEV (explotado en el mundo real), luego EPSS mayor.
Solo biblioteca estándar.
"""

import json
import sys


def _cargar(ruta):
    with open(ruta, encoding="utf-8") as f:
        return json.load(f)


def conjunto_kev(datos):
    if isinstance(datos, dict):
        return {v.get("cveID", "").upper() for v in datos.get("vulnerabilities", [])}
    return {str(v).upper() for v in datos}


def mapa_epss(datos):
    if isinstance(datos, dict):
        return {k.upper(): float(v) for k, v in datos.items()}
    return {str(d["cve"]).upper(): float(d["epss"]) for d in datos}


def priorizar(hallazgos, kev, epss):
    def clave(h):
        cve = str(h.get("cve", "")).upper()
        return (0 if cve in kev else 1, -epss.get(cve, 0.0))
    ordenados = sorted(hallazgos, key=clave)
    for h in ordenados:
        cve = str(h.get("cve", "")).upper()
        h["en_kev"] = cve in kev
        h["epss"] = epss.get(cve)
        h["prioridad"] = "P1" if cve in kev else ("P2" if (epss.get(cve) or 0) >= 0.5 else "P3")
    return ordenados


def main(argv):
    if len(argv) != 4:
        print(__doc__)
        return 2
    resultado = priorizar(_cargar(argv[1]), conjunto_kev(_cargar(argv[2])),
                          mapa_epss(_cargar(argv[3])))
    print(json.dumps(resultado, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
