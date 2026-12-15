#!/usr/bin/env python3
"""Validador del contrato de alcance autorizado.

Comprueba que un objetivo está dentro del alcance declarado antes de
ejecutar cualquier tarea. Solo biblioteca estándar.

Uso:
    scopeguard.py validar <contrato.json>
    scopeguard.py permitir <contrato.json> <url-u-host>
"""

import ipaddress
import json
import sys
from datetime import datetime, timezone
from urllib.parse import urlparse

CAMPOS_REQUERIDOS = ("nombre", "autorizado_por", "vence", "objetivos")


def cargar_contrato(ruta):
    with open(ruta, encoding="utf-8") as f:
        return json.load(f)


def _parse_fecha(valor):
    texto = valor.replace("Z", "+00:00")
    fecha = datetime.fromisoformat(texto)
    if fecha.tzinfo is None:
        fecha = fecha.replace(tzinfo=timezone.utc)
    return fecha


def validar_contrato(contrato, ahora=None):
    """Devuelve lista de errores; vacía si el contrato es válido."""
    errores = []
    for campo in CAMPOS_REQUERIDOS:
        if not contrato.get(campo):
            errores.append(f"falta el campo requerido: {campo}")
    if errores:
        return errores
    if not isinstance(contrato["objetivos"], list) or not contrato["objetivos"]:
        errores.append("objetivos debe ser una lista no vacía")
    try:
        vence = _parse_fecha(contrato["vence"])
    except (ValueError, AttributeError):
        errores.append("vence no es una fecha ISO 8601 válida")
        return errores
    ahora = ahora or datetime.now(timezone.utc)
    if vence <= ahora:
        errores.append(f"el contrato venció el {contrato['vence']}")
    limite = contrato.get("max_peticiones_por_segundo")
    if limite is not None and (not isinstance(limite, (int, float)) or limite <= 0):
        errores.append("max_peticiones_por_segundo debe ser un número positivo")
    return errores


def _host_de(objetivo):
    if "://" in objetivo:
        parsed = urlparse(objetivo)
        return (parsed.hostname or "").lower(), parsed.path or "/"
    return objetivo.split("/")[0].split(":")[0].lower(), "/"


def _coincide_objetivo(host, patron):
    patron = patron.strip().lower()
    if not patron:
        return False
    # CIDR o IP exacta
    try:
        red = ipaddress.ip_network(patron, strict=False)
        return ipaddress.ip_address(host) in red
    except ValueError:
        pass
    if patron.startswith("*."):
        sufijo = patron[1:]  # ".ejemplo.com"
        return host.endswith(sufijo) and host != sufijo[1:]
    return host == patron


def permitir(contrato, objetivo, ahora=None):
    """(True, motivo) si el objetivo está en alcance; si no, (False, motivo)."""
    errores = validar_contrato(contrato, ahora=ahora)
    if errores:
        return False, "; ".join(errores)
    host, ruta = _host_de(objetivo)
    if not host:
        return False, "objetivo sin host válido"
    if not any(_coincide_objetivo(host, p) for p in contrato["objetivos"]):
        return False, f"{host} no está en la lista de objetivos autorizados"
    rutas = contrato.get("rutas_permitidas") or []
    if rutas and not any(ruta == r or ruta.startswith(r.rstrip("/") + "/") for r in rutas):
        return False, f"la ruta {ruta} no está en rutas_permitidas"
    return True, f"{host}{ruta} está dentro del alcance de «{contrato['nombre']}»"


def main(argv):
    if len(argv) < 3 or argv[1] not in ("validar", "permitir"):
        print(__doc__.strip(), file=sys.stderr)
        return 2
    try:
        contrato = cargar_contrato(argv[2])
    except (OSError, json.JSONDecodeError) as e:
        print(f"no se pudo leer el contrato: {e}", file=sys.stderr)
        return 2
    if argv[1] == "validar":
        errores = validar_contrato(contrato)
        if errores:
            for error in errores:
                print(f"ERROR: {error}")
            return 1
        print(f"Contrato válido: {contrato['nombre']} (vence {contrato['vence']})")
        return 0
    if len(argv) < 4:
        print("falta el objetivo a comprobar", file=sys.stderr)
        return 2
    ok, motivo = permitir(contrato, argv[3])
    print(("PERMITIDO: " if ok else "DENEGADO: ") + motivo)
    return 0 if ok else 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
