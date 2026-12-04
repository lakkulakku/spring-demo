package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var guiFiles embed.FS

type calculationRequest struct {
	Expression string `json:"expression"`
	Mode       string `json:"mode"`
	Answer     string `json:"answer"`
}

type calculationResponse struct {
	Result string `json:"result,omitempty"`
	Answer string `json:"answer,omitempty"`
	Error  string `json:"error,omitempty"`
}

func serveGUI(address string, output io.Writer) error {
	server := &http.Server{
		Addr:              address,
		Handler:           guiHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	fmt.Fprintln(output, "공학 계산기 GUI: http://"+address)
	return server.ListenAndServe()
}

func guiHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, guiFiles, "web/index.html")
	})
	mux.HandleFunc("GET /style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, guiFiles, "web/style.css")
	})
	mux.HandleFunc("GET /calculator.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, guiFiles, "web/calculator.js")
	})
	mux.HandleFunc("POST /calculate", calculateHTTP)
	return mux
}

func calculateHTTP(w http.ResponseWriter, r *http.Request) {
	var req calculationRequest
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 24*1024))
	if err != nil || json.Unmarshal(body, &req) != nil || (req.Mode != "deg" && req.Mode != "rad") {
		writeCalculation(w, http.StatusBadRequest, calculationResponse{Error: "수식과 각도 단위를 확인해 주세요."})
		return
	}
	var previous *number
	if req.Answer != "" {
		value, err := parseGUIAnswer(req.Answer)
		if err != nil {
			writeCalculation(w, http.StatusBadRequest, calculationResponse{Error: "이전 결과를 사용할 수 없습니다."})
			return
		}
		previous = &value
	}
	result, err := evaluate(strings.TrimSpace(req.Expression), req.Mode == "deg", previous)
	if err != nil {
		writeCalculation(w, http.StatusUnprocessableEntity, calculationResponse{Error: err.Error()})
		return
	}
	response := calculationResponse{Result: result.String()}
	if result.integer != nil {
		response.Answer = result.integer.String()
	} else {
		// Preserve the exact floating-point value and its type between requests.
		response.Answer = strconv.FormatFloat(result.real, 'e', -1, 64)
	}
	writeCalculation(w, http.StatusOK, response)
}

func parseGUIAnswer(text string) (number, error) {
	if len(text) > 3700 {
		return number{}, errRange
	}
	if strings.ContainsAny(text, ".eE") {
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return number{}, errSyntax
		}
		return realNumber(value)
	}
	value, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return number{}, errSyntax
	}
	return integerNumber(value)
}

func writeCalculation(w http.ResponseWriter, status int, result calculationResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(result)
}
