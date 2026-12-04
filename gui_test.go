package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGUIAssets(t *testing.T) {
	handler := guiHandler()
	for _, tc := range []struct {
		path, contentType, content string
	}{
		{"/", "text/html", "공학 계산기"},
		{"/style.css", "text/css", ".keypads"},
		{"/calculator.js", "javascript", "addHistory"},
		{"/plot.js", "javascript", "drawChart"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK ||
				!strings.Contains(rec.Header().Get("Content-Type"), tc.contentType) ||
				!strings.Contains(rec.Body.String(), tc.content) {
				t.Errorf("GET %s returned status %d, type %q, or unexpected content", tc.path, rec.Code, rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestGUICalculation(t *testing.T) {
	handler := guiHandler()
	tests := []struct {
		name, request string
		status        int
		result, state string
		message       string
	}{
		{name: "degrees", request: "{\"expression\":\"sin(30)\",\"mode\":\"deg\"}", status: 200, result: "0.5"},
		{name: "radians", request: "{\"expression\":\" sin(pi/6) + 1 \",\"mode\":\"rad\"}", status: 200, result: "1.5"},
		{name: "integer answer", request: "{\"expression\":\"ans - 2^53\",\"mode\":\"deg\",\"answer\":\"9007199254740993\"}", status: 200, result: "1", state: "1"},
		{name: "real answer", request: "{\"expression\":\"ans * 4\",\"mode\":\"deg\",\"answer\":\"2.5e-01\"}", status: 200, result: "1", state: "1e+00"},
		{name: "missing angle mode", request: "{}", status: 400, message: "각도 단위"},
		{name: "invalid answer", request: "{\"expression\":\"2\",\"mode\":\"deg\",\"answer\":\"invalid\"}", status: 400, message: "이전 결과"},
		{name: "invalid real answer", request: "{\"expression\":\"2\",\"mode\":\"deg\",\"answer\":\"1e!\"}", status: 400, message: "이전 결과"},
		{name: "large answer", request: "{\"expression\":\"2\",\"mode\":\"deg\",\"answer\":\"" + strings.Repeat("1", 3701) + "\"}", status: 400, message: "이전 결과"},
		{name: "large request", request: strings.Repeat(" ", 25*1024), status: 400, message: "각도 단위"},
		{name: "invalid calculation", request: "{\"expression\":\"1/0\",\"mode\":\"deg\"}", status: 422, message: "0으로 나눌 수 없습니다"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(tc.request)))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body.String())
			}
			var reply calculationResponse
			if err := json.NewDecoder(rec.Body).Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if reply.Result != tc.result || (tc.state != "" && reply.Answer != tc.state) {
				t.Errorf("response = %+v, want result %q and answer %q", reply, tc.result, tc.state)
			}
			if !strings.Contains(reply.Error, tc.message) {
				t.Errorf("error = %q, want %q", reply.Error, tc.message)
			}
		})
	}
}

func TestGUIStartFailure(t *testing.T) {
	var stderr strings.Builder
	code := 0
	runCommand([]string{"-gui", "127.0.0.1:-1"}, strings.NewReader(""), io.Discard, &stderr, func(status int) {
		code = status
	})
	if code != 1 || !strings.Contains(stderr.String(), "GUI를 시작할 수 없습니다") {
		t.Errorf("exit status = %d, stderr = %q", code, stderr.String())
	}
}
