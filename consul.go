package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const requestTimeout = 30 * time.Second

type consul struct {
	client *http.Client
	addr   string
	token  string
}

func newConsul(addr, token string) *consul {
	// Not rejected: the consul CLI accepts CONSUL_HTTP_ADDR without a scheme.
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	return &consul{
		client: &http.Client{Timeout: requestTimeout},
		addr:   strings.TrimRight(addr, "/"),
		token:  token,
	}
}

func (c *consul) readAll(ctx context.Context) (state, error) {
	policies, err := c.readPolicies(ctx)
	if err != nil {
		return state{}, err
	}
	var tokens []storedToken
	if err := c.get(ctx, "acl/tokens", &tokens); err != nil {
		return state{}, err
	}
	// Not compared: every declared secret would seem to differ.
	if slices.ContainsFunc(tokens, func(t storedToken) bool { return t.SecretID == hiddenSecretID }) {
		return state{}, errors.New("the token cannot read secret IDs, which takes acl:write")
	}
	return state{policies, tokens}, nil
}

func (c *consul) readPolicies(ctx context.Context) ([]storedPolicy, error) {
	var policies []storedPolicy
	if err := c.get(ctx, "acl/policies", &policies); err != nil {
		return nil, err
	}
	// Not taken from the list alone: it leaves out the rules.
	for i := range policies {
		if err := c.get(ctx, "acl/policy/"+policies[i].ID, &policies[i]); err != nil {
			return nil, err
		}
	}
	return policies, nil
}

// Not check-and-set, unlike a KV write: the ACL API has none, and accepts an
// update that is based on an old version.
func (c *consul) apply(ctx context.Context, change change) error {
	switch desired := change.desired.(type) {
	case policy:
		return c.put(ctx, resourcePath("acl/policy", change), policyBody(desired))
	case token:
		return c.put(ctx, resourcePath("acl/token", change), newTokenBody(desired))
	}
	return fmt.Errorf("cannot write a %T", change.desired)
}

func resourcePath(endpoint string, change change) string {
	if change.action == create {
		return endpoint
	}
	return endpoint + "/" + change.storedID
}

type policyBody struct {
	Name        string
	Description string
	Rules       string
	Datacenters []string
}

type tokenBody struct {
	AccessorID  string
	SecretID    string
	Description string
	Policies    []policyLink
}

func newTokenBody(t token) tokenBody {
	body := tokenBody{AccessorID: t.AccessorID, SecretID: t.SecretID, Description: t.Description, Policies: []policyLink{}}
	for _, name := range t.Policies {
		body.Policies = append(body.Policies, policyLink{name})
	}
	return body
}

func (c *consul) get(ctx context.Context, path string, result any) error {
	body, err := c.send(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, result)
}

func (c *consul) put(ctx context.Context, path string, payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = c.send(ctx, http.MethodPut, path, bytes.NewReader(encoded))
	return err
}

func (c *consul) send(ctx context.Context, method, path string, payload io.Reader) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.addr+"/v1/"+path, payload)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		request.Header.Set("X-Consul-Token", c.token)
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: consul returned %d: %s", path, response.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}
