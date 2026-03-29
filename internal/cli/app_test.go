package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"net/http"
	"net/http/httptest"
)

func TestRunWhoAmIJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"agent_123","is_active":true}`))
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	app := New(bytes.NewBuffer(nil), &stdout, &stderr, envMap(map[string]string{
		"AGENTID_BASE_URL": server.URL,
		"AGENTID_AGNT_KEY": "agnt_test",
	}), server.Client())

	exitCode := app.Run(context.Background(), []string{"--json", "agent", "whoami"})
	if exitCode != ExitSuccess {
		t.Fatalf("exitCode = %d", exitCode)
	}

	assertGolden(t, "whoami.json", stdout.String())
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunEmailSendReadsInputFromStdin(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/email/send" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"queued","data":{"id":"msg_123","direction":"outbound","status":"queued","created_at":"2026-03-30T00:00:00Z","subject":"Test send","to":["alice@example.com"],"attachments":[],"bcc":[],"cc":[],"headers":{},"parsed_data":{},"reply_to":[]}}`))
	}))
	defer server.Close()

	stdin := bytes.NewBufferString(`{"to":["alice@example.com"],"subject":"Test send","body_text":"hello"}`)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	app := New(stdin, &stdout, &stderr, envMap(map[string]string{
		"AGENTID_BASE_URL": server.URL,
		"AGENTID_AGNT_KEY": "agnt_test",
	}), server.Client())

	exitCode := app.Run(context.Background(), []string{"email", "send", "--input", "-"})
	if exitCode != ExitSuccess {
		t.Fatalf("exitCode = %d", exitCode)
	}

	assertGolden(t, "email-send.txt", stdout.String())
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunAuthErrorJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":"Invalid AGNT_KEY"}`))
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	app := New(bytes.NewBuffer(nil), &stdout, &stderr, envMap(map[string]string{
		"AGENTID_BASE_URL": server.URL,
		"AGENTID_AGNT_KEY": "agnt_test",
	}), server.Client())

	exitCode := app.Run(context.Background(), []string{"--json", "agent", "whoami"})
	if exitCode != ExitAuth {
		t.Fatalf("exitCode = %d", exitCode)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	assertGolden(t, "auth-error.json", stderr.String())
}

func envMap(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func assertGolden(t *testing.T, name string, got string) {
	t.Helper()

	path := filepath.Join("..", "..", "testdata", "golden", name)
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	if got != string(want) {
		t.Fatalf("golden mismatch for %s\nwant:\n%s\ngot:\n%s", name, string(want), got)
	}
}

