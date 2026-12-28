package main

import (
	"fmt"
	"slices"
	"strings"
)

type action string

const (
	create action = "create"
	update action = "update"
)

type change struct {
	action   action
	desired  fmt.Stringer
	storedID string
	details  []string
}

func (c change) String() string {
	return fmt.Sprintf("%s %s: %s", c.action, c.desired, strings.Join(c.details, ", "))
}

func plan(current state, desired input) (changes []change, unmanaged []string) {
	// Not tokens first: Consul rejects a token whose policies do not exist yet.
	changes = append(policyChanges(current.policies, desired.Policies), tokenChanges(current.tokens, desired.Tokens)...)
	// Not deleted: Consul cannot restore them, and a new token would need its
	// secret handed out again.
	unmanaged = append(unmanagedPolicies(current.policies, desired.Policies), unmanagedTokens(current.tokens, desired.Tokens)...)
	return changes, unmanaged
}

func policyChanges(current []storedPolicy, desired []policy) []change {
	var changes []change
	for _, want := range desired {
		i := slices.IndexFunc(current, func(p storedPolicy) bool { return p.Name == want.Name })
		if i < 0 {
			changes = append(changes, change{create, want, "", policyDetails(want)})
			continue
		}
		if differences := policyDifferences(current[i], want); len(differences) > 0 {
			changes = append(changes, change{update, want, current[i].ID, differences})
		}
	}
	return changes
}

func policyDetails(p policy) []string {
	details := []string{fmt.Sprintf("rules %q", p.Rules)}
	if p.Description != "" {
		details = append(details, fmt.Sprintf("description %q", p.Description))
	}
	if len(p.Datacenters) > 0 {
		details = append(details, fmt.Sprintf("datacenters %v", p.Datacenters))
	}
	return details
}

func policyDifferences(current storedPolicy, desired policy) []string {
	differences := descriptionDifference(current.Description, desired.Description)
	if current.Rules != desired.Rules {
		differences = append(differences, fmt.Sprintf("rules %q -> %q", current.Rules, desired.Rules))
	}
	return append(differences, setDifference("datacenters", current.Datacenters, desired.Datacenters)...)
}

func tokenChanges(current []storedToken, desired []token) []change {
	var changes []change
	for _, want := range desired {
		i := slices.IndexFunc(current, func(t storedToken) bool { return t.AccessorID == want.AccessorID })
		if i < 0 {
			changes = append(changes, change{create, want, "", tokenDetails(want)})
			continue
		}
		if differences := tokenDifferences(current[i], want); len(differences) > 0 {
			changes = append(changes, change{update, want, current[i].AccessorID, differences})
		}
	}
	return changes
}

// Not every field: the output ends up in logs, where the secret must not.
func tokenDetails(t token) []string {
	return []string{fmt.Sprintf("policies %v", t.Policies)}
}

func tokenDifferences(current storedToken, desired token) []string {
	differences := descriptionDifference(current.Description, desired.Description)
	differences = append(differences, setDifference("policies", current.policyNames(), desired.Policies)...)
	// Not printed with the two secrets: the output ends up in logs.
	if current.SecretID != desired.SecretID {
		differences = append(differences, "secret_id differs")
	}
	if current.Local {
		differences = append(differences, "local -> global")
	}
	if current.ExpirationTime != "" {
		differences = append(differences, "expires "+current.ExpirationTime+" -> never")
	}
	// Not ignored: the input cannot declare them, and any update of the token
	// removes them.
	for _, grant := range current.undeclarableGrants() {
		differences = append(differences, grant+" -> none")
	}
	return differences
}

func unmanagedPolicies(current []storedPolicy, desired []policy) []string {
	var unmanaged []string
	for _, stored := range current {
		declared := slices.ContainsFunc(desired, func(p policy) bool { return p.Name == stored.Name })
		if !declared && !stored.isBuiltin() {
			unmanaged = append(unmanaged, "policy "+stored.Name)
		}
	}
	return unmanaged
}

func unmanagedTokens(current []storedToken, desired []token) []string {
	var unmanaged []string
	for _, stored := range current {
		declared := slices.ContainsFunc(desired, func(t token) bool { return t.AccessorID == stored.AccessorID })
		// Not every anonymous token: what it is granted, every request without a
		// token is granted.
		if !declared && !stored.isUnusedAnonymous() {
			unmanaged = append(unmanaged, "token "+tokenLabel(stored.AccessorID, stored.Description))
		}
	}
	return unmanaged
}

func descriptionDifference(current, desired string) []string {
	if current == desired {
		return nil
	}
	return []string{fmt.Sprintf("description %q -> %q", current, desired)}
}

func setDifference(name string, current, desired []string) []string {
	current, desired = slices.Sorted(slices.Values(current)), slices.Sorted(slices.Values(desired))
	if slices.Equal(current, desired) {
		return nil
	}
	return []string{fmt.Sprintf("%s %v -> %v", name, current, desired)}
}

func tokenLabel(accessorID, description string) string {
	if description == "" {
		return accessorID
	}
	return fmt.Sprintf("%s (%q)", accessorID, description)
}
