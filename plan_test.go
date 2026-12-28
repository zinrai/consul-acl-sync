package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestPlan(t *testing.T) {
	current := state{
		policies: []storedPolicy{
			{ID: globalManagementPolicyID, Name: "global-management"},
			{ID: "id-same", Name: "same", Rules: "r", Datacenters: []string{"dc2", "dc1"}},
			{ID: "id-spaced", Name: "spaced", Rules: "r \r\n"},
			{ID: "id-wider", Name: "wider", Rules: "read"},
			{ID: "id-stray", Name: "stray"},
		},
		tokens: []storedToken{
			{AccessorID: anonymousTokenAccessorID, Description: "Anonymous Token"},
			{AccessorID: "same", SecretID: "s", Policies: []policyLink{{"b"}, {"a"}}},
			{AccessorID: "wider", SecretID: "s", Policies: []policyLink{{"a"}, {"b"}}},
			{AccessorID: "role", SecretID: "s", Roles: []struct{ Name string }{{"ops"}}, ServiceIdentities: []struct{ ServiceName string }{{"web"}},
				NodeIdentities: []struct{ NodeName string }{{"n1"}}, TemplatedPolicies: []struct{ TemplateName string }{{"builtin/dns"}}},
			{AccessorID: "fixed", SecretID: "old", Local: true, ExpirationTime: "T"},
			{AccessorID: "stray", Description: "d"},
		},
	}
	desired := input{
		Policies: []policy{
			{Name: "new", Rules: "r", Description: "d", Datacenters: []string{"dc1"}},
			{Name: "same", Rules: "r", Datacenters: []string{"dc1", "dc2"}},
			{Name: "spaced", Rules: "r\n"},
			{Name: "wider", Rules: "write"},
		},
		Tokens: []token{
			{AccessorID: "new", SecretID: "s", Policies: []string{"new"}},
			{AccessorID: "same", SecretID: "s", Policies: []string{"a", "b"}},
			{AccessorID: "wider", SecretID: "s", Policies: []string{"a"}},
			{AccessorID: "role", SecretID: "s"},
			{AccessorID: "fixed", SecretID: "new"},
		},
	}
	wantChanges := []change{
		{create, desired.Policies[0], "", []string{`rules "r"`, `description "d"`, "datacenters [dc1]"}},
		{update, desired.Policies[2], "id-spaced", []string{`rules "r \r\n" -> "r\n"`}},
		{update, desired.Policies[3], "id-wider", []string{`rules "read" -> "write"`}},
		{create, desired.Tokens[0], "", []string{"policies [new]"}},
		{update, desired.Tokens[2], "wider", []string{"policies [a b] -> [a]"}},
		{update, desired.Tokens[3], "role", []string{"role ops -> none", "service identity web -> none", "node identity n1 -> none", "templated policy builtin/dns -> none"}},
		{update, desired.Tokens[4], "fixed", []string{"secret_id differs", "local -> global", "expires T -> never"}},
	}
	wantUnmanaged := []string{"policy stray", `token stray ("d")`}
	changes, unmanaged := plan(current, desired)
	if !reflect.DeepEqual(changes, wantChanges) || !reflect.DeepEqual(unmanaged, wantUnmanaged) {
		t.Errorf("plan() =\n%v %v\nwant\n%v %v", changes, unmanaged, wantChanges, wantUnmanaged)
	}
}

func TestPlanAcceptsDeclaredAnonymousToken(t *testing.T) {
	current := state{tokens: []storedToken{{AccessorID: anonymousTokenAccessorID, SecretID: "anonymous"}}}
	desired := input{Tokens: []token{{AccessorID: anonymousTokenAccessorID, SecretID: "anonymous"}}}
	if changes, unmanaged := plan(current, desired); len(changes)+len(unmanaged) > 0 {
		t.Errorf("plan() = %v %v", changes, unmanaged)
	}
}

func TestChangeOmitsSecret(t *testing.T) {
	desired := input{Tokens: []token{
		{AccessorID: "new", SecretID: "hidden"},
		{AccessorID: "old", SecretID: "hidden", Description: "d"},
	}}
	changes, _ := plan(state{tokens: []storedToken{{AccessorID: "old", SecretID: "hidden-too"}}}, desired)
	if len(changes) != 2 {
		t.Fatalf("plan() = %v", changes)
	}
	for _, c := range changes {
		if strings.Contains(c.String(), "hidden") {
			t.Errorf("String() = %s", c)
		}
	}
}

func TestPlanReportsGrantsOfAnonymousToken(t *testing.T) {
	for name, granted := range map[string]storedToken{
		"policy": {AccessorID: anonymousTokenAccessorID, Policies: []policyLink{{"p"}}},
		"role":   {AccessorID: anonymousTokenAccessorID, Roles: []struct{ Name string }{{"r"}}},
	} {
		if _, unmanaged := plan(state{tokens: []storedToken{granted}}, input{}); len(unmanaged) != 1 {
			t.Errorf("%s: unmanaged = %v", name, unmanaged)
		}
	}
}
