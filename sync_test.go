package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyncWithoutApplyOnlyReads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("request = %s %s", r.Method, r.URL)
		}
		if r.URL.Path == "/v1/acl/tokens" {
			io.WriteString(w, `[{"AccessorID": "a", "SecretID": "s"}]`)
			return
		}
		io.WriteString(w, `[]`)
	}))
	t.Cleanup(server.Close)

	for name, test := range map[string]struct {
		input   string
		differs bool
		line    string
	}{
		"same":      {`{"tokens": [{"accessor_id": "a", "secret_id": "s"}]}`, false, "0 change(s), 0 unmanaged"},
		"create":    {`{"policies": [{"name": "p"}], "tokens": [{"accessor_id": "a", "secret_id": "s"}]}`, true, "create policy p: rules \"\"\n"},
		"unmanaged": {`{}`, true, "unmanaged token a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			differs, err := sync(t.Context(), newConsul(server.URL, ""), strings.NewReader(test.input), &out, false)
			if err != nil {
				t.Fatal(err)
			}
			if differs != test.differs || !strings.Contains(out.String(), test.line) {
				t.Errorf("sync() = %v, output %q", differs, out.String())
			}
		})
	}
}

func TestSyncReportsWriteWithoutEffect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `[]`)
	}))
	t.Cleanup(server.Close)
	differs, err := sync(t.Context(), newConsul(server.URL, ""), strings.NewReader(`{"policies": [{"name": "p"}]}`), io.Discard, true)
	if err != nil {
		t.Fatal(err)
	}
	if !differs {
		t.Error("sync() reported no differences")
	}
}
