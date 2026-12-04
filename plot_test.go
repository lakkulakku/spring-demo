package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSamplePlot(t *testing.T) {
	for _, tc := range []struct {
		name, expression string
		degrees          bool
		min, max         float64
		middle           float64
		firstUndefined   bool
		middleUndefined  bool
	}{
		{name: "polynomial", expression: "x^2 + 1", min: -2, max: 2, middle: 1},
		{name: "degrees", expression: "sin(x)", degrees: true, min: 0, max: 60, middle: 0.5},
		{name: "radians", expression: "cos(x)", min: 0, max: 2 * math.Pi, middle: -1},
		{name: "undefined midpoint", expression: "1/x", min: -5, max: 5, middleUndefined: true},
		{name: "partial domain", expression: "ln(x)", min: -1, max: 5, middle: math.Log(2), firstUndefined: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			points, err := samplePlot(tc.expression, tc.degrees, tc.min, tc.max)
			if err != nil {
				t.Fatal(err)
			}
			if len(points) != 201 || points[0].X != tc.min || points[len(points)-1].X != tc.max {
				t.Fatalf("unexpected sample count or endpoint coordinates")
			}
			if undefined := points[0].Y == nil; undefined != tc.firstUndefined {
				t.Errorf("first sample undefined = %v, want %v", undefined, tc.firstUndefined)
			}
			middle := points[100].Y
			if undefined := middle == nil; undefined != tc.middleUndefined {
				t.Fatalf("middle sample undefined = %v, want %v", undefined, tc.middleUndefined)
			}
			if middle != nil && math.Abs(*middle-tc.middle) > 1e-12 {
				t.Errorf("middle value = %v, want %v", *middle, tc.middle)
			}
		})
	}
}

func TestPlotHTTP(t *testing.T) {
	handler := guiHandler()
	for _, tc := range []struct {
		name, request string
		status        int
		message       string
	}{
		{"empty request", "", http.StatusBadRequest, "각도 단위"},
		{"trailing JSON", "{\"mode\":\"rad\"}{}", http.StatusBadRequest, "각도 단위"},
		{"non-numeric range", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":\"0\",\"max\":2}", http.StatusBadRequest, "각도 단위"},
		{"equal range", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":2,\"max\":2}", http.StatusBadRequest, "x 시작값"},
		{"range limit endpoints", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":-1e9,\"max\":1e9}", http.StatusOK, ""},
		{"negative infinity from decimal syntax", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":-1e400,\"max\":2}", http.StatusBadRequest, "각도 단위"},
		{"undefined previous answer", "{\"expression\":\"ans+x\",\"mode\":\"rad\",\"min\":-2,\"max\":2}", http.StatusUnprocessableEntity, "아직 이전 계산 결과"},
		{"success", "{\"expression\":\" x^2 \",\"mode\":\"rad\",\"min\":-2,\"max\":2}", http.StatusOK, ""},
		{"invalid mode", "{\"expression\":\"x\",\"mode\":\"other\"}", http.StatusBadRequest, "각도 단위"},
		{"missing range", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":0}", http.StatusBadRequest, "x 시작값"},
		{"reversed range", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":2,\"max\":-2}", http.StatusBadRequest, "x 시작값"},
		{"range too large", "{\"expression\":\"x\",\"mode\":\"rad\",\"min\":0,\"max\":1e10}", http.StatusBadRequest, "x 시작값"},
		{"invalid expression", "{\"expression\":\"x+\",\"mode\":\"rad\",\"min\":-2,\"max\":2}", http.StatusUnprocessableEntity, "문법"},
		{"no point in domain", "{\"expression\":\"ln(x)\",\"mode\":\"rad\",\"min\":-2,\"max\":-1}", http.StatusUnprocessableEntity, "정의역"},
		{"unplottable integer", "{\"expression\":\"fact(200)\",\"mode\":\"rad\",\"min\":-2,\"max\":2}", http.StatusUnprocessableEntity, "범위"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/plot", strings.NewReader(tc.request)))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body.String())
			}
			var reply plotResponse
			if err := json.NewDecoder(rec.Body).Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(reply.Error, tc.message) {
				t.Errorf("error = %q, want %q", reply.Error, tc.message)
			}
			if tc.status == http.StatusOK && (len(reply.Points) != 201 || reply.Error != "") {
				t.Errorf("expected 201 points and no error, got %d points and %q", len(reply.Points), reply.Error)
			}
		})
	}
}

func TestPlotIdentitySamples(t *testing.T) {
	points, err := samplePlot("x", false, -3, 7)
	if err != nil {
		t.Fatal(err)
	}
	for index, point := range points {
		want := -3 + float64(index)*0.05
		if math.Abs(point.X-want) > 1e-12 || point.Y == nil || *point.Y != point.X {
			t.Fatalf("sample %d has x=%g and y=%v, want the identity at x=%g", index, point.X, point.Y, want)
		}
		if index > 0 && point.X <= points[index-1].X {
			t.Fatalf("sample %d is out of order", index)
		}
	}
}

func TestPlotSquareRootDomainSamples(t *testing.T) {
	points, err := samplePlot("sqrt(x)", false, -1, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, point := range points {
		if point.X < 0 {
			if point.Y != nil {
				t.Fatalf("sqrt(%g) should have a gap", point.X)
			}
			continue
		}
		if point.Y == nil || *point.Y != math.Sqrt(point.X) {
			t.Fatalf("missing or invalid square root at x=%g", point.X)
		}
	}
}
