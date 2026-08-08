package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWeights(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(path, []byte(`{"math":0.5,"science":0.3,"english":0.2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	weights, err := LoadWeights(path)
	if err != nil {
		t.Fatalf("LoadWeights returned error: %v", err)
	}
	if weights["math"] != 0.5 {
		t.Fatalf("math weight = %v, want 0.5", weights["math"])
	}
}

func TestLoadWeightsRejectsNegative(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(path, []byte(`{"math":-1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWeights(path); err == nil {
		t.Fatal("LoadWeights accepted a negative weight")
	}
}

func TestComputeAverages(t *testing.T) {
	input := "student,math,science,english\nAda,90,80,100\nGrace,100,90,80\n"
	weights := Weights{"math": 0.5, "science": 0.3, "english": 0.2}
	got, err := ComputeAverages(strings.NewReader(input), weights)
	if err != nil {
		t.Fatalf("ComputeAverages returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2", len(got))
	}
	if got[0].Student != "Ada" || got[1].Student != "Grace" {
		t.Fatalf("rows are not sorted by student: %+v", got)
	}
	if diff := got[0].Average - 89.0; diff > 0.0001 || diff < -0.0001 {
		t.Fatalf("Ada average = %v, want 89", got[0].Average)
	}
}

func TestComputeAveragesMissingWeight(t *testing.T) {
	input := "student,math,science\nAda,90,80\n"
	weights := Weights{"math": 0.5}
	if _, err := ComputeAverages(strings.NewReader(input), weights); err == nil {
		t.Fatal("ComputeAverages accepted a missing weight")
	}
}

func TestComputeAveragesMalformedScore(t *testing.T) {
	input := "student,math\nAda,high\n"
	weights := Weights{"math": 1}
	if _, err := ComputeAverages(strings.NewReader(input), weights); err == nil {
		t.Fatal("ComputeAverages accepted a non-numeric score")
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantCSV     string
		wantWeights string
		wantErr     bool
	}{
		{name: "positional first", args: []string{"grades.csv", "--weights", "weights.json"}, wantCSV: "grades.csv", wantWeights: "weights.json"},
		{name: "equals form", args: []string{"--weights=weights.json", "grades.csv"}, wantCSV: "grades.csv", wantWeights: "weights.json"},
		{name: "missing csv", args: []string{"--weights", "weights.json"}, wantErr: true},
		{name: "missing weights", args: []string{"grades.csv"}, wantErr: true},
		{name: "unknown flag", args: []string{"grades.csv", "--verbose"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			csvPath, weightsPath, err := parseArgs(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatal("parseArgs returned nil error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs returned error: %v", err)
			}
			if csvPath != tc.wantCSV || weightsPath != tc.wantWeights {
				t.Fatalf("got (%q, %q), want (%q, %q)", csvPath, weightsPath, tc.wantCSV, tc.wantWeights)
			}
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "grades.csv")
	weightsPath := filepath.Join(dir, "weights.json")
	if err := os.WriteFile(csvPath, []byte("student,math,science\nAda,90,80\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(weightsPath, []byte(`{"math":0.5,"science":0.5}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{csvPath, "--weights", weightsPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "student,average\nAda,85.00\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}
