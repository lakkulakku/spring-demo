package main

import (
	"bufio"
	"errors"
	"io"
	"os"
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
			name:        "blank input and integer answer retain precision",
			input:       "\n2^53 + 1\nans - 2^53\nq\n",
			want:        []string{"결과: 9007199254740993\n", "결과: 1\n"},
			wantResults: 2,
		},
		{
			name:        "decimal subtraction and multiplication",
			input:       "-\n2e-1\n0.05\n*\n-1.25\n8\nq\n",
			want:        []string{"결과: 0.15\n", "결과: -10\n"},
			wantResults: 2,
		},
		{
			name:        "invalid second operand and exponent overflow",
			input:       "+\n1\n+-2\n+\n1e1001\n7\nq\n",
			want:        []string{"두 번째 숫자:", "유효한 숫자를 입력해 주세요.", "계산 가능한 숫자 범위를 벗어났습니다.", "결과: 7\n"},
			wantResults: 1,
		},
		{
			name:        "case-insensitive terminal commands",
			input:       " RAD \nCOS(0)\ncos(0)\n DEG \ncos(60)\n Q \n1 + 1\n",
			want:        []string{"각도 단위 = 라디안", "지원하지 않는 함수", "결과: 1\n", "각도 단위 = 도", "결과: 0.5\n"},
			wantResults: 2,
		},
		{
			name:        "compound syntax failure retains the earlier answer",
			input:       "12\n(1+)\nans / 4\nq\n",
			want:        []string{"결과: 12\n", "수식의 문법이나 괄호를 확인해 주세요.", "결과: 3\n"},
			wantResults: 2,
		},
		{
			name:        "signed decimal exponent",
			input:       "+\n +1e-3 \n -2e-3 \nq\n",
			want:        []string{"결과: -0.001\n"},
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
			name:  "EOF before first operand",
			input: "+\n",
			want:  []string{"첫 번째 숫자:"},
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

func TestBasicCalculationRejectsUnsupportedOperator(t *testing.T) {
	input := bufio.NewScanner(strings.NewReader("4\n2\n"))
	if _, err := basicCalculation(input, io.Discard, "%"); !errors.Is(err, errSyntax) {
		t.Fatalf("basicCalculation with unsupported operator: %v, want %v", err, errSyntax)
	}
}

type failingReader struct {
	err error
}

func (reader failingReader) Read([]byte) (int, error) {
	return 0, reader.err
}

func TestRunCommandReportsInputFailure(t *testing.T) {
	var stderr strings.Builder
	var exitCodes []int
	readError := errors.New("input failure")
	runCommand(nil, failingReader{err: readError}, io.Discard, &stderr, func(code int) {
		exitCodes = append(exitCodes, code)
	})
	if len(exitCodes) != 1 || exitCodes[0] != 1 {
		t.Errorf("exit codes = %v, want [1]", exitCodes)
	}
	if got, want := stderr.String(), "입력을 읽을 수 없습니다: input failure\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestMainEntryPoint(t *testing.T) {
	stdin, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if _, err := stdin.WriteString("2^5\nq\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	stdout, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()

	originalStdin, originalStdout := os.Stdin, os.Stdout
	defer func() { os.Stdin, os.Stdout = originalStdin, originalStdout }()
	os.Stdin, os.Stdout = stdin, stdout
	main()

	output, err := os.ReadFile(stdout.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "결과: 32\n") {
		t.Errorf("main output = %q, want result 32", output)
	}
}
