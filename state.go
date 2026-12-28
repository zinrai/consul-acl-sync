package main

const (
	hiddenSecretID           = "<hidden>"
	globalManagementPolicyID = "00000000-0000-0000-0000-000000000001"
	globalReadOnlyPolicyID   = "00000000-0000-0000-0000-000000000002"
	anonymousTokenAccessorID = "00000000-0000-0000-0000-000000000002"
)

type state struct {
	policies []storedPolicy
	tokens   []storedToken
}

type storedPolicy struct {
	ID          string
	Name        string
	Description string
	Rules       string
	Datacenters []string
}

func (p storedPolicy) isBuiltin() bool {
	return p.ID == globalManagementPolicyID || p.ID == globalReadOnlyPolicyID
}

type storedToken struct {
	AccessorID        string
	SecretID          string
	Description       string
	Local             bool
	ExpirationTime    string
	Policies          []policyLink
	Roles             []struct{ Name string }
	ServiceIdentities []struct{ ServiceName string }
	NodeIdentities    []struct{ NodeName string }
	TemplatedPolicies []struct{ TemplateName string }
}

func (t storedToken) isUnusedAnonymous() bool {
	return t.AccessorID == anonymousTokenAccessorID && len(t.Policies) == 0 && len(t.undeclarableGrants()) == 0
}

func (t storedToken) policyNames() []string {
	names := make([]string, len(t.Policies))
	for i, link := range t.Policies {
		names[i] = link.Name
	}
	return names
}

func (t storedToken) undeclarableGrants() []string {
	var grants []string
	for _, role := range t.Roles {
		grants = append(grants, "role "+role.Name)
	}
	for _, identity := range t.ServiceIdentities {
		grants = append(grants, "service identity "+identity.ServiceName)
	}
	for _, identity := range t.NodeIdentities {
		grants = append(grants, "node identity "+identity.NodeName)
	}
	for _, template := range t.TemplatedPolicies {
		grants = append(grants, "templated policy "+template.TemplateName)
	}
	return grants
}

type policyLink struct {
	Name string
}
