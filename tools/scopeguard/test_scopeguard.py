import unittest
from datetime import datetime, timezone

from scopeguard import permitir, validar_contrato

AHORA = datetime(2026, 12, 15, tzinfo=timezone.utc)

CONTRATO = {
    "nombre": "Laboratorio",
    "autorizado_por": "Propietario",
    "vence": "2027-01-31T23:59:59Z",
    "objetivos": ["lab.ejemplo.local", "*.lab.ejemplo.local", "192.168.56.0/24"],
    "rutas_permitidas": ["/app", "/api"],
    "acciones_prohibidas": ["dos"],
    "max_peticiones_por_segundo": 5,
}


class TestScopeguard(unittest.TestCase):
    def test_contrato_valido(self):
        self.assertEqual(validar_contrato(CONTRATO, ahora=AHORA), [])

    def test_contrato_vencido(self):
        vencido = dict(CONTRATO, vence="2026-01-01T00:00:00Z")
        self.assertTrue(validar_contrato(vencido, ahora=AHORA))
        ok, _ = permitir(vencido, "https://lab.ejemplo.local/app", ahora=AHORA)
        self.assertFalse(ok)

    def test_host_exacto_y_subdominio(self):
        self.assertTrue(permitir(CONTRATO, "https://lab.ejemplo.local/app", ahora=AHORA)[0])
        self.assertTrue(permitir(CONTRATO, "https://api.lab.ejemplo.local/api/v1", ahora=AHORA)[0])

    def test_fuera_de_alcance(self):
        self.assertFalse(permitir(CONTRATO, "https://otro.example.com/app", ahora=AHORA)[0])
        self.assertFalse(permitir(CONTRATO, "https://lab.ejemplo.local/admin", ahora=AHORA)[0])

    def test_cidr(self):
        self.assertTrue(permitir(CONTRATO, "http://192.168.56.10/app", ahora=AHORA)[0])
        self.assertFalse(permitir(CONTRATO, "http://192.168.57.10/app", ahora=AHORA)[0])

    def test_campos_requeridos(self):
        self.assertTrue(validar_contrato({"nombre": "x"}, ahora=AHORA))


if __name__ == "__main__":
    unittest.main()
