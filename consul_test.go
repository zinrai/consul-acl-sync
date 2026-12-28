package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplySendsDeclaredResource(t *testing.T) {
	declaredPolicy := policy{Name: "p", Rules: "r"}
	declaredToken := token{AccessorID: "a", SecretID: "s", Policies: []string{"p"}}
	for name, test := range map[string]struct {
		change change
		want   string
	}{
		"create policy": {
			change{action: create, desired: declaredPolicy},
			`PUT /v1/acl/policy {"Name":"p","Description":"","Rules":"r","Datacenters":null}`,
		},
		"update policy": {
			change{action: update, desired: declaredPolicy, storedID: "id"},
			`PUT /v1/acl/policy/id {"Name":"p","Description":"","Rules":"r","Datacenters":null}`,
		},
		"create token": {
			change{action: create, desired: declaredToken},
			`PUT /v1/acl/token {"AccessorID":"a","SecretID":"s","Description":"","Policies":[{"Name":"p"}]}`,
		},
		"update token": {
			change{action: update, desired: declaredToken, storedID: "a"},
			`PUT /v1/acl/token/a {"AccessorID":"a","SecretID":"s","Description":"","Policies":[{"Name":"p"}]}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var got string
			server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				got = r.Method + " " + r.RequestURI + " " + string(body)
			}))
			t.Cleanup(server.Close)
			if err := newConsul(server.URL, "").apply(t.Context(), test.change); err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("request = %s\nwant      %s", got, test.want)
			}
		})
	}
}

func TestApplyReportsFailedWrite(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Permission denied", http.StatusForbidden)
	}))
	t.Cleanup(server.Close)
	if err := newConsul(server.URL, "").apply(t.Context(), change{action: create, desired: policy{Name: "p"}}); err == nil {
		t.Error("apply() succeeded")
	}
}

func TestReadAllRejectsHiddenSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/acl/tokens" {
			io.WriteString(w, `[{"AccessorID": "a", "SecretID": "<hidden>"}]`)
			return
		}
		io.WriteString(w, `[]`)
	}))
	t.Cleanup(server.Close)
	if _, err := newConsul(server.URL, "").readAll(t.Context()); err == nil {
		t.Error("readAll() succeeded")
	}
}
