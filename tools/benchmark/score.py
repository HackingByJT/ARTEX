#!/usr/bin/env python3
"""Benchmark de laboratorio para ARTEX (Fase 4).

Compara los hallazgos de una corrida contra las vulnerabilidades
esperadas de un laboratorio autorizado y calcula recall, precisión y
falsos positivos. Solo para laboratorios propios o con autorización.

Uso:
  python3 score.py manifiesto.json evidencia-tarea-<id>.json
  python3 score.py manifiesto.json hallazgos.json

El manifiesto lista lo esperado:
  {"laboratorio": "juice-shop-local",
   "esperados": [{"clase": "sqli", "patron": "login"},
                 {"clase": "xss", "patron": "buscador"}]}

La corrida puede ser un paquete de evidencia (clave "hallazgos") o una
lista de hallazgos con campos clase/vuln_class, nombre/name, resumen.
Un esperado se detecta si algún hallazgo coincide en clase y patrón.
"""
import json
import sys


def hallazgos_de(datos):
    if isinstance(datos, dict) and "hallazgos" in datos:
        return datos["hallazgos"]
    if isinstance(datos, list):
        return datos
    if isinstance(datos, dict) and "findings" in datos:
        return datos["findings"]
    raise ValueError("formato de corrida no reconocido")


def texto_hallazgo(h):
    clase = str(h.get("vuln_class") or h.get("clase") or h.get("vulnclass") or "").lower()
    texto = " ".join(str(h.get(k) or "") for k in
                     ("name", "nombre", "summary", "resumen", "evidence", "evidencia")).lower()
    return clase, texto


def score(manifiesto, corrida):
    esperados = manifiesto.get("esperados", [])
    hallazgos = hallazgos_de(corrida)
    detectados, faltantes = [], []
    usados = set()
    for esperado in esperados:
        clase = str(esperado.get("clase", "")).lower()
        patron = str(esperado.get("patron", "")).lower()
        encontrado = None
        for i, h in enumerate(hallazgos):
            hclase, htexto = texto_hallazgo(h)
            if clase and clase not in hclase:
                continue
            if patron and patron not in htexto:
                continue
            encontrado = i
            break
        if encontrado is None:
            faltantes.append(esperado)
        else:
            detectados.append(esperado)
            usados.add(encontrado)
    extras = [h for i, h in enumerate(hallazgos) if i not in usados]
    total_esperados = len(esperados)
    total_hallazgos = len(hallazgos)
    return {
        "laboratorio": manifiesto.get("laboratorio", ""),
        "esperados": total_esperados,
        "detectados": len(detectados),
        "faltantes": faltantes,
        "hallazgos_totales": total_hallazgos,
        "hallazgos_extra": len(extras),
        "recall": (len(detectados) / total_esperados) if total_esperados else 0,
        "precision_aprox": (len(usados) / total_hallazgos) if total_hallazgos else 0,
    }


def main():
    if len(sys.argv) != 3:
        print(__doc__)
        return 2
    with open(sys.argv[1], encoding="utf-8") as fh:
        manifiesto = json.load(fh)
    with open(sys.argv[2], encoding="utf-8") as fh:
        corrida = json.load(fh)
    resultado = score(manifiesto, corrida)
    print(json.dumps(resultado, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())
