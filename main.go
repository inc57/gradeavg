package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func parseArgs(args []string) (string, string, error) {
	var csvPath string
	var weightsPath string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--weights":
			if i+1 >= len(args) {
				return "", "", errors.New("--weights needs a file path")
			}
			i++
			if weightsPath != "" {
				return "", "", errors.New("--weights may only be set once")
			}
			weightsPath = args[i]
		case strings.HasPrefix(arg, "--weights="):
			if weightsPath != "" {
				return "", "", errors.New("--weights may only be set once")
			}
			weightsPath = strings.TrimPrefix(arg, "--weights=")
			if weightsPath == "" {
				return "", "", errors.New("--weights needs a file path")
			}
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown flag %q", arg)
		default:
			if csvPath != "" {
				return "", "", fmt.Errorf("unexpected argument %q", arg)
			}
			csvPath = arg
		}
	}
	if csvPath == "" {
		return "", "", errors.New("grades CSV path is required")
	}
	if weightsPath == "" {
		return "", "", errors.New("--weights is required")
	}
	return csvPath, weightsPath, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	csvPath, weightsPath, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "gradeavg: %v\n", err)
		return 2
	}

	weights, err := LoadWeights(weightsPath)
	if err != nil {
		fmt.Fprintf(stderr, "gradeavg: %v\n", err)
		return 1
	}

	file, err := os.Open(csvPath)
	if err != nil {
		fmt.Fprintf(stderr, "gradeavg: open grades: %v\n", err)
		return 1
	}
	defer file.Close()

	averages, err := ComputeAverages(file, weights)
	if err != nil {
		fmt.Fprintf(stderr, "gradeavg: %v\n", err)
		return 1
	}

	fmt.Fprintln(stdout, "student,average")
	for _, row := range averages {
		fmt.Fprintf(stdout, "%s,%.2f\n", row.Student, row.Average)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
