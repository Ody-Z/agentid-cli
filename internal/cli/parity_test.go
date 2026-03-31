package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var implementedRuntimeRoutes = map[string]string{
	"GET /v1/agents/me":                "agent whoami",
	"GET /v1/email/inbox":              "email inbox list",
	"GET /v1/email/messages/{message_id}": "email message get",
	"POST /v1/email/send":              "email send",
	"GET /v1/sms/number":               "sms number",
	"GET /v1/sms/messages":             "sms messages",
	"POST /v1/sms/wait-for-code":       "sms wait-for-code",
	"GET /v1/wallet/balance":           "wallet balance",
	"POST /v1/wallet/send":             "wallet send",
}

var documentedSpecGaps = map[string]string{
	"POST /v1/email/reply/{message_id}": "email reply",
	"GET /v1/wallet/address":            "wallet address",
	"GET /v1/wallet/policy":             "wallet policy",
	"GET /v1/wallet/intents":            "wallet intents",
}

func TestRuntimeRouteCoverageMatrixMatchesVendoredOpenAPI(t *testing.T) {
	t.Parallel()

	spec := struct {
		Paths map[string]map[string]any `json:"paths"`
	}{}

	path := filepath.Join("..", "..", "api", "public", "openapi.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	var actual []string
	for path, methods := range spec.Paths {
		if path == "/v1/agents" || path == "/v1/sponsors" {
			continue
		}
		for method := range methods {
			actual = append(actual, strings.ToUpper(method)+" "+path)
		}
	}
	sort.Strings(actual)

	var expected []string
	for route := range implementedRuntimeRoutes {
		expected = append(expected, route)
	}
	for route := range documentedSpecGaps {
		expected = append(expected, route)
	}
	sort.Strings(expected)

	if len(actual) != len(expected) {
		t.Fatalf("runtime route count mismatch\nwant: %v\ngot: %v", expected, actual)
	}
	for i := range expected {
		if expected[i] != actual[i] {
			t.Fatalf("runtime route mismatch\nwant: %v\ngot: %v", expected, actual)
		}
	}
}

func TestDocumentedSpecGapsStayVisible(t *testing.T) {
	for route, command := range documentedSpecGaps {
		route := route
		command := command
		t.Run(route, func(t *testing.T) {
			t.Skipf("public API route is documented but missing CLI surface: %s", command)
		})
	}
}
