package main

import (
	"strings"
	"testing"
)

func TestParseInputRejectsAmbiguousInput(t *testing.T) {
	for name, input := range map[string]string{
		"null":                 `null`,
		"unknown field":        `{"tokens": [{"accessor_id": "a", "secret_id": "s", "policy": ["p"]}]}`,
		"duplicate field":      `{"tokens": [{"accessor_id": "a", "secret_id": "s", "policies": ["p"], "policies": []}]}`,
		"field in upper case":  `{"policies": [{"name": "p", "rules": "r", "Rules": ""}]}`,
		"token without secret": `{"tokens": [{"accessor_id": "a"}]}`,
		"token without ID":     `{"tokens": [{"secret_id": "s"}]}`,
		"policy named twice":   `{"tokens": [{"accessor_id": "a", "secret_id": "s", "policies": ["p", "p"]}]}`,
		"same policy twice":    `{"policies": [{"name": "p"}, {"name": "p"}]}`,
		"same token twice":     `{"tokens": [{"accessor_id": "a", "secret_id": "s"}, {"accessor_id": "a", "secret_id": "s"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := parseInput(strings.NewReader(input)); err == nil {
				t.Errorf("parseInput() = %+v", got)
			}
		})
	}
}
