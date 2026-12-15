#!/usr/bin/env python3
"""Verificador offline del paquete de evidencia de ARTEX (Fase 3).

Uso: python3 verify.py evidencia-tarea-<id>.json
Recalcula la cadena de hashes SHA-256 sin conectarse al servidor.
Sale con código 0 si el paquete es íntegro, 1 si fue alterado.
"""
import hashlib
import json
import sys

GENESIS = "artex-evidencia-v1"


def chain_hash(prev, *campos):
    h = hashlib.sha256()
    h.update(prev.encode())
    for campo in campos:
        h.update(b"\x00")
        h.update(str(campo).encode())
    return h.hexdigest()


def verify(pack):
    if pack.get("formato") != "artex-evidencia-v1":
        return "formato no reconocido"
    prev = GENESIS
    for e in pack.get("actividad", []):
        esperado = chain_hash(
            prev, e["id"], e["created_at"], e.get("kind", ""), e.get("worker", ""),
            e.get("tool", ""), e.get("summary", ""), e.get("metadata", ""),
        )
        if esperado != e.get("hash"):
            return f"actividad {e['id']} alterada o fuera de orden"
        prev = e["hash"]
    for f in pack.get("hallazgos", []):
        esperado = chain_hash(
            prev, f["id"], f["created_at"], f.get("name", ""), f.get("vuln_class", ""),
            f.get("severity", ""), f.get("status", ""), f.get("verification_status", ""),
            f.get("summary", ""), f.get("evidence", ""),
        )
        if esperado != f.get("hash"):
            return f"hallazgo {f['id']} alterado o fuera de orden"
        prev = f["hash"]
    if prev != pack.get("cabeza_cadena"):
        return "la cabeza de la cadena no coincide (faltan o sobran entradas)"
    if chain_hash(prev, pack.get("tarea_id", ""), pack.get("alcance", "")) != pack.get("hash_paquete"):
        return "el hash del paquete no coincide (alcance o tarea alterados)"
    return ""


def main():
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    with open(sys.argv[1], encoding="utf-8") as fh:
        pack = json.load(fh)
    motivo = verify(pack)
    if motivo:
        print(f"NO ÍNTEGRO: {motivo}")
        return 1
    print(f"ÍNTEGRO: tarea {pack.get('tarea_id')}, "
          f"{len(pack.get('actividad', []))} actividades, "
          f"{len(pack.get('hallazgos', []))} hallazgos, "
          f"cabeza {pack.get('cabeza_cadena', '')[:16]}…")
    return 0


if __name__ == "__main__":
    sys.exit(main())
