import http.client
import json
import math
import threading
import unittest
from html.parser import HTMLParser
from http.server import ThreadingHTTPServer

from gui import Handler, MAX_BODY, sample_plot


class QuietHandler(Handler):
    def log_message(self, *args):
        pass


class HTTPTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = ThreadingHTTPServer(("127.0.0.1", 0), QuietHandler)
        cls.addClassCleanup(cls.server.server_close)
        thread = threading.Thread(target=cls.server.serve_forever, daemon=True)
        thread.start()
        cls.addClassCleanup(thread.join)
        cls.addClassCleanup(cls.server.shutdown)

    def request(self, method, path, payload=None, headers=None):
        if isinstance(payload, dict):
            payload = json.dumps(payload).encode()
        connection = http.client.HTTPConnection(*self.server.server_address, timeout=5)
        try:
            connection.request(method, path, payload, {"Host": "localhost", **(headers or {})})
            response = connection.getresponse()
            return response.status, dict(response.getheaders()), response.read()
        finally:
            connection.close()

    def post(self, path, payload):
        status, headers, body = self.request("POST", path, payload)
        self.assertEqual(headers["Content-Type"], "application/json; charset=utf-8")
        return status, json.loads(body)

    def test_assets(self):
        for path, content_type, content in (
            ("/", "text/html", "공학 계산기"),
            ("/style.css", "text/css", ".keypads"),
            ("/calculator.js", "application/javascript", "addHistory"),
            ("/plot.js", "application/javascript", "drawChart"),
        ):
            with self.subTest(path=path):
                status, headers, body = self.request("GET", path)
                self.assertEqual(status, 200)
                self.assertTrue(headers["Content-Type"].startswith(content_type))
                self.assertIn(content, body.decode())

    def test_graph_presets_match_their_curves(self):
        class Presets(HTMLParser):
            def __init__(self):
                super().__init__()
                self.values = {}

            def handle_starttag(self, tag, attrs):
                attributes = dict(attrs)
                if "data-preset" in attributes:
                    self.values[attributes["data-preset"]] = attributes

        expected = {
            "wave": (0, 0.5),
            "polynomial": (0, 0),
            "reciprocal": (0, None),
            "logarithm": (3, math.log(3)),
            "quadratic": (0, -4),
            "absolute": (0, 0),
            "root": (4, 2),
            "growth": (0, 1),
            "decay": (3, math.exp(-3)),
            "damped": (0, 0),
            "normal": (0, 1 / math.sqrt(math.tau)),
            "logistic": (0, 0.5),
        }
        status, _, body = self.request("GET", "/")
        self.assertEqual(status, 200)
        parser = Presets()
        parser.feed(body.decode())
        self.assertEqual(parser.values.keys(), expected.keys())
        for name, (midpoint_x, midpoint_y) in expected.items():
            with self.subTest(preset=name):
                preset = parser.values[name]
                minimum, maximum = (float(preset[key]) for key in ("data-min", "data-max"))
                status, reply = self.post("/plot", {
                    "expression": preset["data-expression"], "mode": preset["data-mode"],
                    "min": minimum, "max": maximum,
                })
                self.assertEqual(status, 200, reply)
                points = reply["points"]
                self.assertEqual(len(points), 201)
                self.assertEqual((points[0]["x"], points[-1]["x"]), (minimum, maximum))
                midpoint = points[100]
                self.assertAlmostEqual(midpoint["x"], midpoint_x)
                if midpoint_y is None:
                    self.assertIsNone(midpoint["y"])
                else:
                    self.assertAlmostEqual(midpoint["y"], midpoint_y)

    def test_routing(self):
        for method, path, expected, allow in (
            ("GET", "/missing", 404, None),
            ("GET", "/calculate", 405, "POST"),
            ("GET", "/plot", 405, "POST"),
            ("POST", "/style.css", 405, "GET, HEAD"),
            ("HEAD", "/", 200, None),
            ("GET", "//[", 404, None),
            ("GET", "http://[", 400, None),
        ):
            with self.subTest(method=method, path=path):
                status, headers, body = self.request(method, path)
                self.assertEqual(status, expected)
                self.assertEqual(headers.get("Allow"), allow)
                if method == "HEAD":
                    self.assertEqual(body, b"")

    def test_evaluation_requests(self):
        for expression, mode, answer, expected in (
            ("sin(30)", "deg", "", "0.5"),
            (" sin(pi/6) + 1 ", "rad", "", "1.5"),
            ("ans - 2^53", "deg", "9007199254740993", "1"),
            ("ans * 4", "deg", "2.5e-01", "1"),
        ):
            with self.subTest(expression=expression):
                status, reply = self.post("/calculate", dict(expression=expression, mode=mode, answer=answer))
                self.assertEqual(status, 200)
                self.assertEqual(reply["result"], expected)
                self.assertTrue(reply["answer"])

    def test_bad_calculation_requests(self):
        good = {"expression": "2", "mode": "deg"}
        for payload, code, message in (
            ({}, 400, "각도 단위"),
            ({"expression": 2, "mode": "deg"}, 400, "수식"),
            ({**good, "answer": 1}, 400, "수식"),
            ({**good, "answer": "invalid"}, 400, "이전 결과"),
            ({**good, "answer": "1e!"}, 400, "이전 결과"),
            ({**good, "answer": "1" * 3701}, 400, "이전 결과"),
            ({**good, "answer": "+-1"}, 400, "이전 결과"),
            ({**good, "answer": "1e309"}, 400, "이전 결과"),
            (b" " * (MAX_BODY + 1), 400, "각도 단위"),
            (b"\xff", 400, "각도 단위"),
            ({"expression": "1/0", "mode": "deg"}, 422, "0으로 나눌 수 없습니다"),
            ({"expression": "\ud800", "mode": "deg"}, 422, "문법"),
        ):
            with self.subTest(code=code, message=message):
                status, reply = self.post("/calculate", payload)
                self.assertEqual(status, code)
                self.assertIn(message, reply["error"])
        bad_length = {"Content-Length": "invalid"}
        status, _, _ = self.request("POST", "/calculate", headers=bad_length)
        self.assertEqual(status, 400)

    def test_answer_round_trip(self):
        for expression, next_expression, expected in (
            ("2^100 + 1", "ans - 2^100", "1"),
            ("1.0000000000000002", "(ans - 1) * 2^52", "1"),
            ("-0.0", "ans", "-0"),
            ("1.7976931348623157e308", "ans / 2", "8.98846567431158e+307"),
        ):
            with self.subTest(expression=expression):
                first_status, first = self.post("/calculate", dict(expression=expression, mode="rad"))
                self.assertEqual(first_status, 200)
                second_status, second = self.post(
                    "/calculate", dict(expression=next_expression, mode="rad", answer=first["answer"]),
                )
                self.assertEqual(second_status, 200)
                self.assertEqual(second["result"], expected)

    def test_plot_requests(self):
        good = {"expression": " x^2 ", "mode": "rad", "min": -2, "max": 2}
        for payload, code, message in (
            (good, 200, ""),
            ({**good, "min": -1e9, "max": 1e9}, 200, ""),
            (b"", 400, "각도 단위"),
            (b'{"mode":"rad"}{}', 400, "각도 단위"),
            ({**good, "mode": "other"}, 400, "각도 단위"),
            ({**good, "min": "0"}, 400, "각도 단위"),
            (b'{"expression":"x","mode":"rad","min":-1e400,"max":2}', 400, "각도 단위"),
            ({**good, "max": None}, 400, "x 시작값"),
            ({**good, "min": 2, "max": 2}, 400, "x 시작값"),
            ({**good, "min": 2, "max": -2}, 400, "x 시작값"),
            ({**good, "max": 1e10}, 400, "x 시작값"),
            ({**good, "expression": "ans+x"}, 422, "아직 이전 계산 결과"),
            ({**good, "expression": "x+"}, 422, "문법"),
            ({**good, "expression": "ln(x)", "max": -1}, 422, "정의역"),
            ({**good, "expression": "fact(200)"}, 422, "범위"),
        ):
            with self.subTest(code=code, message=message):
                status, reply = self.post("/plot", payload)
                self.assertEqual(status, code)
                if code == 200:
                    self.assertEqual(len(reply["points"]), 201)
                else:
                    self.assertIn(message, reply["error"])


class PlotTests(unittest.TestCase):
    def test_plot_middles_and_gaps(self):
        for expression, degrees, minimum, maximum, middle, first_undefined in (
            ("x^2 + 1", False, -2, 2, 1, False),
            ("sin(x)", True, 0, 60, 0.5, False),
            ("cos(x)", False, 0, math.tau, -1, False),
            ("1/x", False, -5, 5, None, False),
            ("ln(x)", False, -1, 5, math.log(2), True),
        ):
            with self.subTest(expression=expression):
                points = sample_plot(expression, degrees, minimum, maximum)
                self.assertEqual(len(points), 201)
                self.assertEqual((points[0]["x"], points[-1]["x"]), (minimum, maximum))
                self.assertEqual(points[0]["y"] is None, first_undefined)
                if middle is None:
                    self.assertIsNone(points[100]["y"])
                else:
                    self.assertAlmostEqual(points[100]["y"], middle)

    def test_identity_samples(self):
        points = sample_plot("x", False, -3, 7)
        for index, point in enumerate(points):
            self.assertAlmostEqual(point["x"], -3 + index * 0.05)
            self.assertEqual(point["y"], point["x"])
            if index > 0:
                self.assertGreater(point["x"], points[index - 1]["x"])

    def test_square_root_domain(self):
        points = sample_plot("sqrt(x)", False, -1, 1)
        for point in points:
            x = point["x"]
            self.assertEqual(point["y"], None if x < 0 else math.sqrt(x))
