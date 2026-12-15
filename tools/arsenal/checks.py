#!/usr/bin/env python3
"""Módulos de verificación del arsenal autorizado (Fase 7).

Chequeos web no destructivos que solo corren contra objetivos dentro
de un contrato de alcance vigente: sin contrato válido, o con el
objetivo fuera de alcance, no se envía ni una petición.

Uso:
    checks.py <contrato.json> <url-base> [--jwt <token>]

Salida: JSON con hallazgos (clase, severidad, evidencia breve).
Solo biblioteca estándar.
"""

import base64
import json
import ssl
import sys
import urllib.error
import urllib.request
from pathlib import Path
from urllib.parse import urljoin, urlparse

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "scopeguard"))
from scopeguard import cargar_contrato, permitir, validar_contrato  # noqa: E402

TIMEOUT = 8
UA = {"User-Agent": "ARTEX-arsenal-autorizado/1.0"}


def _pedir(url, metodo="GET", datos=None, cabeceras=None):
    req = urllib.request.Request(url, method=metodo, data=datos)
    for k, v in {**UA, **(cabeceras or {})}.items():
        req.add_header(k, v)
    ctx = ssl.create_default_context()
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    try:
        with urllib.request.urlopen(req, timeout=TIMEOUT, context=ctx) as r:
            return r.status, dict(r.headers), r.read(65536).decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, dict(e.headers), e.read(65536).decode("utf-8", "replace")
    except Exception as e:  # red caída, TLS, timeout
        return 0, {}, f"error: {e}"


def _hallazgo(clase, severidad, titulo, evidencia):
    return {"clase": clase, "severidad": severidad, "titulo": titulo, "evidencia": evidencia[:300]}


def check_cabeceras(base, estado, cab, _cuerpo):
    hallazgos = []
    faltan = [h for h in ("Content-Security-Policy", "X-Content-Type-Options",
                          "X-Frame-Options", "Referrer-Policy") if h not in cab]
    if faltan:
        hallazgos.append(_hallazgo("misconfig", "low",
                                   "Cabeceras de seguridad ausentes", ", ".join(faltan)))
    if urlparse(base).scheme == "https" and "Strict-Transport-Security" not in cab:
        hallazgos.append(_hallazgo("misconfig", "low", "Sin HSTS", base))
    servidor = cab.get("Server", "")
    if any(c.isdigit() for c in servidor):
        hallazgos.append(_hallazgo("info-disclosure", "info",
                                   "Versión del servidor expuesta", servidor))
    return hallazgos


def check_cors(base, _estado, _cab, _cuerpo):
    _e, cab, _c = _pedir(base, cabeceras={"Origin": "https://origen-no-autorizado.example"})
    acao = cab.get("Access-Control-Allow-Origin", "")
    acac = cab.get("Access-Control-Allow-Credentials", "")
    if acao == "https://origen-no-autorizado.example" and acac.lower() == "true":
        return [_hallazgo("cors", "high",
                          "CORS refleja cualquier origen con credenciales", acao)]
    if acao == "*":
        return [_hallazgo("cors", "medium", "CORS abierto a cualquier origen", acao)]
    return []


RUTAS_EXPUESTAS = [
    ("/.env", "APP_KEY", "Archivo .env expuesto"),
    ("/.git/config", "[core]", "Repositorio .git expuesto"),
    ("/.git/HEAD", "ref:", "Repositorio .git expuesto"),
    ("/phpinfo.php", "phpinfo()", "phpinfo expuesto"),
    ("/server-status", "Apache Server Status", "server-status expuesto"),
    ("/actuator/env", "propertySources", "Spring Actuator env expuesto"),
    ("/swagger-ui.html", "swagger", "Swagger UI expuesto"),
    ("/openapi.json", "openapi", "Esquema OpenAPI expuesto"),
]


def check_expuestos(base, _e, _c, _cu):
    hallazgos = []
    for ruta, marca, titulo in RUTAS_EXPUESTAS:
        estado, _cab, cuerpo = _pedir(urljoin(base + "/", ruta.lstrip("/")))
        if estado == 200 and marca.lower() in cuerpo.lower():
            hallazgos.append(_hallazgo("exposure", "high", titulo, ruta))
    return hallazgos


def check_graphql(base, _e, _c, _cu):
    consulta = json.dumps({"query": "{__schema{queryType{name}}}"}).encode()
    for ruta in ("/graphql", "/api/graphql"):
        estado, _cab, cuerpo = _pedir(
            urljoin(base + "/", ruta.lstrip("/")), metodo="POST", datos=consulta,
            cabeceras={"Content-Type": "application/json"})
        if estado == 200 and "__schema" in cuerpo:
            return [_hallazgo("graphql", "medium",
                              "Introspección GraphQL habilitada", ruta)]
    return []


def check_jwt(token):
    """Analiza un JWT sin verificar firma: alg none, expiración, datos sensibles."""
    hallazgos = []
    partes = token.split(".")
    if len(partes) != 3:
        return [_hallazgo("jwt", "info", "Token no tiene formato JWT", "")]
    def decodificar(parte):
        relleno = "=" * (-len(parte) % 4)
        return json.loads(base64.urlsafe_b64decode(parte + relleno))
    try:
        cabecera, carga = decodificar(partes[0]), decodificar(partes[1])
    except Exception:
        return [_hallazgo("jwt", "info", "JWT no decodificable", "")]
    if str(cabecera.get("alg", "")).lower() in ("none", ""):
        hallazgos.append(_hallazgo("jwt", "critical", "JWT con alg none", str(cabecera)))
    if "exp" not in carga:
        hallazgos.append(_hallazgo("jwt", "medium", "JWT sin expiración (exp)", ""))
    sensibles = [k for k in carga if k.lower() in ("password", "clave", "secret", "tarjeta")]
    if sensibles:
        hallazgos.append(_hallazgo("jwt", "high",
                                   "Datos sensibles dentro del JWT", ", ".join(sensibles)))
    return hallazgos


def ejecutar(contrato, base, jwt=None):
    errores = validar_contrato(contrato)
    if errores:
        raise ValueError("contrato inválido: " + "; ".join(errores))
    permitido, motivo = permitir(contrato, base)
    if not permitido:
        raise ValueError(f"objetivo fuera de alcance: {motivo}")
    estado, cab, cuerpo = _pedir(base)
    hallazgos = []
    hallazgos += check_cabeceras(base, estado, cab, cuerpo)
    hallazgos += check_cors(base, estado, cab, cuerpo)
    hallazgos += check_expuestos(base, estado, cab, cuerpo)
    hallazgos += check_graphql(base, estado, cab, cuerpo)
    if jwt:
        hallazgos += check_jwt(jwt)
    return {"objetivo": base, "estado_http": estado, "hallazgos": hallazgos}


def main(argv):
    if len(argv) < 3:
        print(__doc__)
        return 2
    contrato = cargar_contrato(argv[1])
    jwt = argv[argv.index("--jwt") + 1] if "--jwt" in argv else None
    try:
        resultado = ejecutar(contrato, argv[2], jwt)
    except ValueError as e:
        print(f"RECHAZADO: {e}", file=sys.stderr)
        return 1
    print(json.dumps(resultado, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
