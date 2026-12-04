package main

import (
	"math"
	"net/http"
	"strings"
)

const plotSamples = 201
const plotLimit = 1e9

type plotRequest struct {
	Expression string   `json:"expression"`
	Mode       string   `json:"mode"`
	MinX       *float64 `json:"min"`
	MaxX       *float64 `json:"max"`
}

type plotPoint struct {
	X float64  `json:"x"`
	Y *float64 `json:"y"`
}

type plotResponse struct {
	Points []plotPoint `json:"points,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func plotHTTP(w http.ResponseWriter, r *http.Request) {
	var req plotRequest
	if !readGUIRequest(w, r, &req) || (req.Mode != "deg" && req.Mode != "rad") {
		writeGUIResponse(w, http.StatusBadRequest, plotResponse{Error: "수식과 각도 단위를 확인해 주세요."})
		return
	}
	if req.MinX == nil || req.MaxX == nil ||
		math.Abs(*req.MinX) > plotLimit || math.Abs(*req.MaxX) > plotLimit || *req.MinX >= *req.MaxX {
		writeGUIResponse(w, http.StatusBadRequest, plotResponse{Error: "−10억부터 10억 사이에서 x 시작값을 끝값보다 작게 입력해 주세요."})
		return
	}

	points, err := samplePlot(strings.TrimSpace(req.Expression), req.Mode == "deg", *req.MinX, *req.MaxX)
	if err != nil {
		writeGUIResponse(w, http.StatusUnprocessableEntity, plotResponse{Error: err.Error()})
		return
	}
	writeGUIResponse(w, http.StatusOK, plotResponse{Points: points})
}

func samplePlot(expression string, degrees bool, minX, maxX float64) ([]plotPoint, error) {
	points := make([]plotPoint, plotSamples)
	var firstError error
	hasValue := false
	for index := range points {
		fraction := float64(index) / (plotSamples - 1)
		x := minX*(1-fraction) + maxX*fraction
		points[index].X = x
		value, err := evaluateExpression(expression, degrees, nil, &x)
		if err == nil {
			y := value.float()
			if !math.IsInf(y, 0) {
				points[index].Y = &y
				hasValue = true
				continue
			}
			err = errRange
		}
		if firstError == nil {
			firstError = err
		}
	}
	if !hasValue {
		return nil, firstError
	}
	return points, nil
}
