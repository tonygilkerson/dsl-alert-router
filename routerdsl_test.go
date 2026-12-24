package main

import (
	"strings"
	"testing"
)

func TestValidateRouterSpec_CatchesAllThreeInvariants(t *testing.T) {
	raw := []byte(`
rules:
  - name: dup
    when: { field: muted, op: "==", value: true }
    route: silent
  - name: dup
    when: { field: severity, op: "==", value: urgent }
    route: sms
  - name: after-catch-all
    when: { field: age_minutes, op: ">=", value: 0 }
    route: digest
  - name: shadowed
    when: { field: age_minutes, op: ">", value: 60 }
    route: page
`)
	spec, err := ParseRouterSpec(raw)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	diags := ValidateRouterSpec(spec)
	joined := strings.Join(diags, "\n")

	for _, want := range []string{
		"duplicate rule name",
		"invalid \"sms\"",
		"expected severity",
		"unreachable rule after catch-all",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing diagnostic %q in:\n%s", want, joined)
		}
	}
}