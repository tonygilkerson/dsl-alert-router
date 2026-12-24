package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	var (
		specPath  string
		alertJSON string
		muted     bool
		severity  string
		age       float64
	)

	flag.StringVar(&specPath, "spec", "", "path to alert router YAML spec")
	flag.StringVar(&alertJSON, "json", "", "sample alert as JSON (overrides -muted, -severity, -age)")
	flag.BoolVar(&muted, "muted", false, "whether the alert is muted")
	flag.StringVar(&severity, "severity", "", "alert severity (info, warning, critical)")
	flag.Float64Var(&age, "age", 0, "alert age in minutes")
	flag.Parse()

	if specPath == "" {
		fmt.Fprintln(os.Stderr, "usage: go run . -spec alert_router.yaml [-json '{...}' | -muted -severity critical -age 5]")
		os.Exit(2)
	}

	raw, err := os.ReadFile(specPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read spec: %v\n", err)
		os.Exit(1)
	}

	spec, err := ParseRouterSpec(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse spec: %v\n", err)
		os.Exit(1)
	}

	if diags := ValidateRouterSpec(spec); len(diags) > 0 {
		for _, d := range diags {
			fmt.Fprintln(os.Stderr, d)
		}
		os.Exit(1)
	}

	alert, err := buildAlert(alertJSON, muted, severity, age)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid alert: %v\n", err)
		os.Exit(2)
	}

	route, matched := Evaluate(spec, alert)
	if !matched {
		fmt.Println("route: <none>")
		return
	}
	fmt.Printf("route: %s\n", route)
}

func buildAlert(alertJSON string, muted bool, severity string, age float64) (Alert, error) {
	if strings.TrimSpace(alertJSON) != "" {
		var a Alert
		if err := json.Unmarshal([]byte(alertJSON), &a); err != nil {
			return Alert{}, fmt.Errorf("decode json: %w", err)
		}
		return a, nil
	}
	if strings.TrimSpace(severity) == "" {
		return Alert{}, errors.New("-severity is required when -json is not set")
	}
	if age < 0 {
		return Alert{}, errors.New("-age must be non-negative")
	}
	return Alert{
		Muted:      muted,
		Severity:   severity,
		AgeMinutes: age,
	}, nil
}