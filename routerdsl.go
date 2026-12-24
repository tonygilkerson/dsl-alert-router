package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type RouterSpec struct {
	Rules []AlertRule `yaml:"rules"`
}

type AlertRule struct {
	Name  string    `yaml:"name"`
	When  Condition `yaml:"when"`
	Route string    `yaml:"route"`
}

type Condition struct {
	Field string `yaml:"field"`
	Op    string `yaml:"op"`
	Value any    `yaml:"value"`
}

var (
	allowedRoutes     = []string{"silent", "digest", "page"}
	allowedSeverities = []string{"info", "warning", "critical"}
	boolOps           = []string{"==", "!="}
	numOps            = []string{">=", "<=", ">", "<", "=="}
)

func ParseRouterSpec(raw []byte) (RouterSpec, error) {
	var spec RouterSpec
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&spec); err != nil {
		return RouterSpec{}, fmt.Errorf("parse error: %w", err)
	}
	return spec, nil
}

// ValidateRouterSpec enforces the 3 semantic invariants and returns
// line-level diagnostics suitable for an LLM repair prompt.
func ValidateRouterSpec(spec RouterSpec) []string {
	var diags []string
	seenNames := make(map[string]bool, len(spec.Rules))
	seenCatchAll := false

	if len(spec.Rules) == 0 {
		return []string{"rules: must contain at least one rule"}
	}

	for i, r := range spec.Rules {
		path := fmt.Sprintf("rules[%d](%s)", i, r.Name)

		// Invariant 1: unique rule names & valid routes.
		if strings.TrimSpace(r.Name) == "" {
			diags = append(diags, path+": name cannot be empty")
		} else if seenNames[r.Name] {
			diags = append(diags, path+": duplicate rule name")
		}
		seenNames[r.Name] = true

		if !slices.Contains(allowedRoutes, r.Route) {
			diags = append(diags, fmt.Sprintf("%s.route: invalid %q (valid: %v)", path, r.Route, allowedRoutes))
		}

		// Invariant 3: unreachable rules after a catch-all.
		if seenCatchAll {
			diags = append(diags, path+": unreachable rule after catch-all")
		}

		// Invariant 2: field/op/value type consistency.
		switch r.When.Field {
		case "muted":
			if !slices.Contains(boolOps, r.When.Op) {
				diags = append(diags, fmt.Sprintf("%s.when.op: %q invalid for muted", path, r.When.Op))
			}
			if _, ok := r.When.Value.(bool); !ok {
				diags = append(diags, fmt.Sprintf("%s.when.value: expected bool for muted, got %T", path, r.When.Value))
			}
		case "severity":
			if !slices.Contains(boolOps, r.When.Op) {
				diags = append(diags, fmt.Sprintf("%s.when.op: %q invalid for severity", path, r.When.Op))
			}
			sev, ok := r.When.Value.(string)
			if !ok || !slices.Contains(allowedSeverities, sev) {
				diags = append(diags, fmt.Sprintf("%s.when.value: expected severity in %v, got %v", path, allowedSeverities, r.When.Value))
			}
		case "age_minutes":
			if !slices.Contains(numOps, r.When.Op) {
				diags = append(diags, fmt.Sprintf("%s.when.op: %q invalid for age_minutes", path, r.When.Op))
			}
			num, ok := toFloat64(r.When.Value)
			if !ok || num < 0 {
				diags = append(diags, fmt.Sprintf("%s.when.value: expected non-negative number, got %v", path, r.When.Value))
			}
			if num == 0 && (r.When.Op == ">=" || r.When.Op == ">") {
				seenCatchAll = true
			}
		default:
			diags = append(diags, fmt.Sprintf("%s.when.field: unknown field %q", path, r.When.Field))
		}
	}

	return diags
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

type Alert struct {
	Muted      bool
	Severity   string
	AgeMinutes float64
}

func Evaluate(spec RouterSpec, a Alert) (string, bool) {
	for _, r := range spec.Rules {
		switch r.When.Field {
		case "muted":
			want, ok := r.When.Value.(bool)
			if !ok {
				continue
			}
			if (r.When.Op == "==" && a.Muted == want) || (r.When.Op == "!=" && a.Muted != want) {
				return r.Route, true
			}
		case "severity":
			want, ok := r.When.Value.(string)
			if !ok {
				continue
			}
			if (r.When.Op == "==" && a.Severity == want) || (r.When.Op == "!=" && a.Severity != want) {
				return r.Route, true
			}
		case "age_minutes":
			want, ok := toFloat64(r.When.Value)
			if !ok {
				continue
			}
			if matchNum(a.AgeMinutes, r.When.Op, want) {
				return r.Route, true
			}
		}
	}
	return "", false
}

func matchNum(got float64, op string, want float64) bool {
	switch op {
	case ">=":
		return got >= want
	case "<=":
		return got <= want
	case ">":
		return got > want
	case "<":
		return got < want
	case "==":
		return got == want
	default:
		return false
	}
}

