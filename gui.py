"""브라우저 GUI와 계산·그래프 API."""

import json
import math
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlsplit

from scientific import (
    CalculationError, NUMBER, RANGE_ERROR, SYNTAX_ERROR, bounded_float,
    checked, display, evaluate,
)

WEB = Path(__file__).resolve().parent / "web"
ASSETS = {
    "/": ("index.html", "text/html"),
    "/style.css": ("style.css", "text/css"),
    "/calculator.js": ("calculator.js", "application/javascript"),
    "/plot.js": ("plot.js", "application/javascript"),
}
API = {"/calculate", "/plot"}
MAX_BODY = 24 * 1024
PLOT_SAMPLES = 201
PLOT_LIMIT = 1e9
REQUEST_ERROR = "수식과 각도 단위를 확인해 주세요."
ANSWER_ERROR = "이전 결과를 사용할 수 없습니다."
PLOT_RANGE_ERROR = "−10억부터 10억 사이에서 x 시작값을 끝값보다 작게 입력해 주세요."


def decode_answer(text):
    if len(text) > 3700:
        raise CalculationError(RANGE_ERROR)
    unsigned = text.removeprefix("+").removeprefix("-")
    if not NUMBER.fullmatch(unsigned):
        raise CalculationError(SYNTAX_ERROR)
    try:
        return checked(float(text) if any(mark in text for mark in ".eE") else int(text))
    except ValueError:
        raise CalculationError(SYNTAX_ERROR) from None


def calculate(request):
    answer = None
    if request.get("answer") is not None and not isinstance(request["answer"], str):
        return 400, {"error": REQUEST_ERROR}
    if text := request.get("answer"):
        try:
            answer = decode_answer(text)
        except CalculationError:
            return 400, {"error": ANSWER_ERROR}
    result = evaluate(request["expression"], request["mode"] == "deg", answer)
    return 200, {"result": display(result), "answer": repr(result)}


def sample_plot(expression, degrees, minimum, maximum):
    points = []
    first_error = None
    has_value = False
    for index in range(PLOT_SAMPLES):
        fraction = index / (PLOT_SAMPLES - 1)
        x = minimum * (1 - fraction) + maximum * fraction
        try:
            y = bounded_float(evaluate(expression, degrees, x=x))
        except CalculationError as error:
            if first_error is None:
                first_error = error
            y = None
        else:
            has_value = True
        points.append({"x": x, "y": y})
    if not has_value:
        raise first_error
    return points


def plot(request):
    minimum, maximum = request.get("min"), request.get("max")
    for bound in (minimum, maximum):
        if bound is not None and type(bound) not in (int, float):
            return 400, {"error": REQUEST_ERROR}
        if isinstance(bound, float) and not math.isfinite(bound):
            return 400, {"error": REQUEST_ERROR}
    if minimum is None or maximum is None or not -PLOT_LIMIT <= minimum < maximum <= PLOT_LIMIT:
        return 400, {"error": PLOT_RANGE_ERROR}
    points = sample_plot(request["expression"], request["mode"] == "deg", minimum, maximum)
    return 200, {"points": points}


def api_response(path, payload):
    try:
        request = json.loads(payload)
    except (ValueError, RecursionError):
        return 400, {"error": REQUEST_ERROR}
    if not isinstance(request, dict) or request.get("mode") not in ("rad", "deg"):
        return 400, {"error": REQUEST_ERROR}
    source = request.get("expression")
    if source is not None and not isinstance(source, str):
        return 400, {"error": REQUEST_ERROR}
    request["expression"] = (source or "").strip()
    try:
        return calculate(request) if path == "/calculate" else plot(request)
    except CalculationError as error:
        return 422, {"error": str(error)}


class Handler(BaseHTTPRequestHandler):
    timeout = 10

    def send_content(self, status, content_type, body, allow=None):
        self.send_response(status)
        self.send_header("Content-Type", f"{content_type}; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        if allow:
            self.send_header("Allow", allow)
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def send_json(self, status, result):
        body = json.dumps(result, ensure_ascii=False, allow_nan=False).encode("utf-8")
        self.send_content(status, "application/json", body)

    def route(self):
        try:
            path = urlsplit(self.path).path
        except ValueError:
            self.send_content(400, "text/plain", b"Bad Request\n")
            return
        if path in ASSETS:
            if self.command not in {"GET", "HEAD"}:
                self.send_content(405, "text/plain", b"Method Not Allowed\n", "GET, HEAD")
                return
            filename, content_type = ASSETS[path]
            self.send_content(200, content_type, (WEB / filename).read_bytes())
        elif path in API:
            if self.command != "POST":
                self.send_content(405, "text/plain", b"Method Not Allowed\n", "POST")
                return
            try:
                length = int(self.headers.get("Content-Length", "0"))
            except ValueError:
                length = -1
            if not 0 <= length <= MAX_BODY:
                self.send_json(400, {"error": REQUEST_ERROR})
                return
            self.send_json(*api_response(path, self.rfile.read(length)))
        else:
            self.send_content(404, "text/plain", b"Not Found\n")

    do_GET = do_HEAD = do_POST = do_PUT = do_PATCH = do_DELETE = do_OPTIONS = route


def serve(address, output):
    host, separator, port = address.rpartition(":")
    if not separator:
        raise ValueError("주소를 호스트:포트 형식으로 입력해 주세요.")
    port_number = int(port)
    if not 0 <= port_number <= 65535:
        raise ValueError("포트는 0부터 65535까지 입력해 주세요.")
    with ThreadingHTTPServer((host, port_number), Handler) as server:
        print(f"공학 계산기 GUI: http://{host}:{server.server_port}", file=output, flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
