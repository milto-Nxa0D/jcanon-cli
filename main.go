package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "jcanon: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	input, outPath, err := parseArgs(args)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(input)
	if err != nil {
		return fmt.Errorf("read %s: %w", input, err)
	}
	canonical, err := Canonicalize(data)
	if err != nil {
		return fmt.Errorf("canonicalize %s: %w", input, err)
	}
	canonical = append(canonical, '\n')

	if outPath == "" {
		_, err = os.Stdout.Write(canonical)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(outPath, canonical, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

func parseArgs(args []string) (string, string, error) {
	var input string
	var outPath string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--out":
			i++
			if i >= len(args) {
				return "", "", fmt.Errorf("--out needs a path")
			}
			outPath = args[i]
		case strings.HasPrefix(arg, "--out="):
			outPath = strings.TrimPrefix(arg, "--out=")
			if outPath == "" {
				return "", "", fmt.Errorf("--out needs a path")
			}
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown flag %s", arg)
		default:
			if input != "" {
				return "", "", fmt.Errorf("usage: jcanon in.json [--out out.json]")
			}
			input = arg
		}
	}
	if input == "" {
		return "", "", fmt.Errorf("usage: jcanon in.json [--out out.json]")
	}
	return input, outPath, nil
}
