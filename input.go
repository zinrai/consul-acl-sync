package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
)

type input struct {
	Policies []policy `json:"policies"`
	Tokens   []token  `json:"tokens"`
}

type policy struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Rules       string   `json:"rules"`
	Datacenters []string `json:"datacenters"`
}

type token struct {
	AccessorID  string   `json:"accessor_id"`
	SecretID    string   `json:"secret_id"`
	Description string   `json:"description"`
	Policies    []string `json:"policies"`
}

func (p policy) String() string {
	return "policy " + p.Name
}

func (t token) String() string {
	return "token " + tokenLabel(t.AccessorID, t.Description)
}

func parseInput(r io.Reader) (input, error) {
	var parsed *input
	// Not lenient about unknown fields: a misspelt "policies" would take every
	// policy away from a token.
	if err := json.UnmarshalRead(r, &parsed, json.RejectUnknownMembers(true)); err != nil {
		return input{}, err
	}
	if parsed == nil {
		return input{}, errors.New("want a JSON object, got null")
	}
	if err := validatePolicies(parsed.Policies); err != nil {
		return input{}, err
	}
	return *parsed, validateTokens(parsed.Tokens)
}

func validatePolicies(policies []policy) error {
	seen := map[string]bool{}
	for i, p := range policies {
		if p.Name == "" {
			return fmt.Errorf("policy #%d has no name", i+1)
		}
		if seen[p.Name] {
			return fmt.Errorf("policy %s is declared twice", p.Name)
		}
		seen[p.Name] = true
	}
	return nil
}

func validateTokens(tokens []token) error {
	seen := map[string]bool{}
	for i, t := range tokens {
		// Not left to Consul: it would generate the missing ID, and every run
		// would create another token.
		if t.AccessorID == "" || t.SecretID == "" {
			return fmt.Errorf("token #%d (%q) needs both accessor_id and secret_id", i+1, t.Description)
		}
		if seen[t.AccessorID] {
			return fmt.Errorf("token %s is declared twice", t.AccessorID)
		}
		seen[t.AccessorID] = true
		// Not left to Consul: it stores the name once, and every run would report
		// a difference.
		if name, repeated := repeatedName(t.Policies); repeated {
			return fmt.Errorf("token %s names policy %s twice", t.AccessorID, name)
		}
	}
	return nil
}

func repeatedName(names []string) (string, bool) {
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return name, true
		}
		seen[name] = true
	}
	return "", false
}
