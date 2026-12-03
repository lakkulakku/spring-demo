package main

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		want        []string
		wantResults int
	}{
		{
			name:        "help and angle modes",
			input:       "help\nrad\nsin(pi/6)\ndeg\nasin(0.5)\nq\n",
			want:        []string{"수식 예시", "각도 단위 = 라디안\n", "[RAD] 수식: 결과: 0.5\n", "각도 단위 = 도\n", "[DEG] 수식: 결과: 30\n"},
			wantResults: 2,
		},
		{
			name:        "decimal arithmetic prompts",
			input:       "+\n0.1\n0.2\n/\n1\n3\nq\n",
			want:        []string{"첫 번째 숫자:", "두 번째 숫자:", "결과: 0.3\n", "결과: 0.3333333333333333333333333333\n"},
			wantResults: 2,
		},
		{
			name:        "previous successful answer survives errors",
			input:       "+\n0.1\n0.2\n/\n3\n-0\nans * 2\nsqrt(-1)\nans + 1\nq\n",
			want:        []string{"결과: 0.3\n", "0으로 나눌 수 없습니다.", "결과: 0.6\n", "함수의 정의역을 벗어났습니다.", "결과: 1.6\n"},
			wantResults: 3,
		},
		{
			name:        "invalid decimal recovers",
			input:       "+\nNaN\n2^5\nq\n",
			want:        []string{"유효한 숫자를 입력해 주세요.", "결과: 32\n"},
			wantResults: 1,
		},
		{
			name:  "quit stops reading",
			input: "q\n2^5\n",
			want:  []string{"[DEG] 수식:"},
		},
		{
			name:  "EOF during decimal calculation",
			input: "*\n2\n",
			want:  []string{"첫 번째 숫자:", "두 번째 숫자:"},
		},
		{
			name: "EOF at prompt",
			want: []string{"[DEG] 수식:"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var output strings.Builder
			if err := run(strings.NewReader(tc.input), &output); err != nil {
				t.Fatalf("run: %v", err)
			}
			got := output.String()
			if count := strings.Count(got, "결과:"); count != tc.wantResults {
				t.Errorf("run printed %d results, want %d; output:\n%s", count, tc.wantResults, got)
			}
			rest := got
			for _, fragment := range tc.want {
				_, after, found := strings.Cut(rest, fragment)
				if !found {
					t.Fatalf("run output missing %q in order; output:\n%s", fragment, got)
				}
				rest = after
			}
		})
	}
}
