package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Weights map[string]float64

type StudentAverage struct {
	Student string
	Average float64
}

func LoadWeights(path string) (Weights, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read weights: %w", err)
	}

	var weights Weights
	if err := json.Unmarshal(data, &weights); err != nil {
		return nil, fmt.Errorf("parse weights: %w", err)
	}
	if len(weights) == 0 {
		return nil, errors.New("weights file is empty")
	}

	total := 0.0
	for name, weight := range weights {
		if strings.TrimSpace(name) == "" {
			return nil, errors.New("weight name cannot be blank")
		}
		if math.IsNaN(weight) || math.IsInf(weight, 0) {
			return nil, fmt.Errorf("weight %q must be finite", name)
		}
		if weight < 0 {
			return nil, fmt.Errorf("weight %q cannot be negative", name)
		}
		total += weight
	}
	if total <= 0 {
		return nil, errors.New("weights must sum to a positive value")
	}
	return weights, nil
}

func ComputeAverages(r io.Reader, weights Weights) ([]StudentAverage, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 {
		return nil, errors.New("header needs a student column and at least one score column")
	}
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}
	if !strings.EqualFold(header[0], "student") {
		return nil, fmt.Errorf("first header column must be student, got %q", header[0])
	}

	subjectWeights := make([]float64, len(header)-1)
	totalWeight := 0.0
	seen := make(map[string]bool, len(header)-1)
	for i, subject := range header[1:] {
		if subject == "" {
			return nil, fmt.Errorf("header column %d is blank", i+2)
		}
		key := strings.ToLower(subject)
		if seen[key] {
			return nil, fmt.Errorf("duplicate score column %q", subject)
		}
		seen[key] = true
		weight, ok := weights[subject]
		if !ok {
			weight, ok = weights[key]
		}
		if !ok {
			return nil, fmt.Errorf("missing weight for %q", subject)
		}
		subjectWeights[i] = weight
		totalWeight += weight
	}
	if totalWeight <= 0 {
		return nil, errors.New("weights for score columns must sum to a positive value")
	}

	var averages []StudentAverage
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", line, err)
		}
		if len(record) != len(header) {
			return nil, fmt.Errorf("row %d has %d fields, want %d", line, len(record), len(header))
		}
		student := strings.TrimSpace(record[0])
		if student == "" {
			return nil, fmt.Errorf("row %d has a blank student", line)
		}
		weightedSum := 0.0
		for i, cell := range record[1:] {
			scoreText := strings.TrimSpace(cell)
			if scoreText == "" {
				return nil, fmt.Errorf("row %d column %q is blank", line, header[i+1])
			}
			score, err := strconv.ParseFloat(scoreText, 64)
			if err != nil {
				return nil, fmt.Errorf("row %d column %q: %w", line, header[i+1], err)
			}
			if math.IsNaN(score) || math.IsInf(score, 0) {
				return nil, fmt.Errorf("row %d column %q must be finite", line, header[i+1])
			}
			weightedSum += score * subjectWeights[i]
		}
		averages = append(averages, StudentAverage{
			Student: student,
			Average: weightedSum / totalWeight,
		})
	}

	sort.Slice(averages, func(i, j int) bool {
		return averages[i].Student < averages[j].Student
	})
	return averages, nil
}
