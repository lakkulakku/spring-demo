package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGUIAnswerRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, expression, nextExpression, nextResult string
	}{
		{"large integer", "2^100 + 1", "ans - 2^100", "1"},
		{"float precision", "1.0000000000000002", "(ans - 1) * 2^52", "1"},
		{"negative zero", "-0.0", "ans", "-0"},
		{"largest float", "1.7976931348623157e308", "ans / 2", "8.98846567431158e+307"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := guiHandler()
			request := calculationRequest{Expression: tc.expression, Mode: "rad"}
			calculate := func(request calculationRequest) calculationResponse {
				t.Helper()
				body, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/calculate", bytes.NewReader(body)))
				if rec.Code != http.StatusOK {
					t.Fatalf("calculate %q: status %d, body %s", request.Expression, rec.Code, rec.Body.String())
				}
				var reply calculationResponse
				if err := json.NewDecoder(rec.Body).Decode(&reply); err != nil {
					t.Fatal(err)
				}
				return reply
			}
			first := calculate(request)
			if first.Answer == "" {
				t.Fatal("missing serialized answer")
			}
			next := calculate(calculationRequest{Expression: tc.nextExpression, Mode: "rad", Answer: first.Answer})
			if next.Result != tc.nextResult {
				t.Errorf("%s after %s = %q, want %q", tc.nextExpression, tc.expression, next.Result, tc.nextResult)
			}
		})
	}
}

func TestGUIRouting(t *testing.T) {
	handler := guiHandler()
	for _, tc := range []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{name: "unknown page", method: http.MethodGet, path: "/missing", status: http.StatusNotFound},
		{name: "calculation requires POST", method: http.MethodGet, path: "/calculate", status: http.StatusMethodNotAllowed, allow: "POST"},
		{name: "plot requires POST", method: http.MethodGet, path: "/plot", status: http.StatusMethodNotAllowed, allow: "POST"},
		{name: "home supports HEAD", method: http.MethodHead, path: "/", status: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status || rec.Header().Get("Allow") != tc.allow {
				t.Errorf("got HTTP %d with Allow %q, want %d with Allow %q", rec.Code, rec.Header().Get("Allow"), tc.status, tc.allow)
			}
			if tc.method == http.MethodHead && rec.Body.Len() != 0 {
				t.Errorf("HEAD returned a body: %q", rec.Body.String())
			}
		})
	}
}

func FuzzEvaluate(f *testing.F) {
	for _, seed := range []string{
		"2^3^2", "--.5e2", "1/0", "sqrt(-1)", "sin(pi/6)", "perm(20, 5)",
		"ans+1", "x+1", "log(1,)", "(*2)", "1\x00", "\xff", strings.Repeat("(", 1001),
	} {
		f.Add(seed, false)
	}
	f.Fuzz(func(t *testing.T, expression string, degrees bool) {
		result, err := evaluate(expression, degrees, nil)
		if err != nil {
			return
		}
		if result.integer != nil {
			if result.integer.BitLen() > maxBits {
				t.Errorf("returned integer exceeds the bit limit")
			}
			return
		}
		if math.IsNaN(result.real) || math.IsInf(result.real, 0) {
			t.Errorf("returned a non-finite result without an error: %g", result.real)
		}
	})
}
