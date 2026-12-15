#!/usr/bin/env python3
"""Pruebas del arsenal autorizado contra un laboratorio local efímero."""

import base64
import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

import checks
import priorizar

CONTRATO = {
    "nombre": "Lab local", "autorizado_por": "Propietario",
    "vence": "2099-12-31T23:59:59Z", "objetivos": ["127.0.0.1"],
}


class Lab(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def _responder(self, codigo, cuerpo, tipo="text/html", extra=None):
        datos = cuerpo.encode()
        self.send_response(codigo)
        self.send_header("Content-Type", tipo)
        self.send_header("Server", "LabServer/1.2.3")
        for k, v in (extra or {}).items():
            self.send_header(k, v)
        self.end_headers()
        self.wfile.write(datos)

    def do_GET(self):
        if self.path == "/.env":
            self._responder(200, "APP_KEY=secreto\nDB_PASSWORD=x\n", "text/plain")
        elif self.path == "/":
            origen = self.headers.get("Origin", "")
            extra = {}
            if origen:
                extra = {"Access-Control-Allow-Origin": origen,
                         "Access-Control-Allow-Credentials": "true"}
            self._responder(200, "<h1>lab</h1>", extra=extra)
        else:
            self._responder(404, "no")

    def do_POST(self):
        if self.path == "/graphql":
            self._responder(200, '{"data":{"__schema":{"queryType":{"name":"Query"}}}}',
                            "application/json")
        else:
            self._responder(404, "no")


class TestArsenal(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.servidor = HTTPServer(("127.0.0.1", 0), Lab)
        cls.base = f"http://127.0.0.1:{cls.servidor.server_address[1]}"
        threading.Thread(target=cls.servidor.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls):
        cls.servidor.shutdown()

    def test_detecta_en_laboratorio(self):
        resultado = checks.ejecutar(CONTRATO, self.base)
        clases = {h["clase"] for h in resultado["hallazgos"]}
        self.assertIn("exposure", clases)      # .env
        self.assertIn("cors", clases)          # refleja origen con credenciales
        self.assertIn("graphql", clases)       # introspección
        self.assertIn("misconfig", clases)     # cabeceras ausentes

    def test_fuera_de_alcance_no_toca_red(self):
        with self.assertRaises(ValueError):
            checks.ejecutar(CONTRATO, "http://fuera.example.com")

    def test_contrato_vencido_rechazado(self):
        vencido = dict(CONTRATO, vence="2020-01-01T00:00:00Z")
        with self.assertRaises(ValueError):
            checks.ejecutar(vencido, self.base)

    def test_jwt_alg_none(self):
        def b64(obj):
            return base64.urlsafe_b64encode(json.dumps(obj).encode()).decode().rstrip("=")
        token = f"{b64({'alg': 'none'})}.{b64({'sub': '1'})}."
        clases = {h["severidad"] for h in checks.check_jwt(token)}
        self.assertIn("critical", clases)

    def test_priorizar_kev_primero(self):
        hallazgos = [{"cve": "CVE-1"}, {"cve": "CVE-2"}, {"cve": "CVE-3"}]
        orden = priorizar.priorizar(hallazgos, {"CVE-3"}, {"CVE-1": 0.9, "CVE-2": 0.1})
        self.assertEqual([h["cve"] for h in orden], ["CVE-3", "CVE-1", "CVE-2"])
        self.assertEqual(orden[0]["prioridad"], "P1")


if __name__ == "__main__":
    unittest.main()
