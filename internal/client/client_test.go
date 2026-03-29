package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWhoAmIUsesBearerTokenAndParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/v1/agents/me" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer agnt_test" {
			t.Fatalf("authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "agentid-cli/") {
			t.Fatalf("user-agent = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AgentResponse{
			ID:       "agent_123",
			IsActive: true,
		})
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WhoAmI(context.Background())
	if err != nil {
		t.Fatalf("WhoAmI() error = %v", err)
	}

	if response.ID != "agent_123" || !response.IsActive {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestSendEmailMapsValidationErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/email/send" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("content-type = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":[{"loc":["body","to"],"msg":"field required","type":"missing"}]}`))
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	_, err := cli.SendEmail(context.Background(), SendEmailRequest{
		Subject:  "hello",
		BodyText: "body",
	})
	if err == nil {
		t.Fatal("SendEmail() error = nil, want error")
	}

	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	if apiErr.Category != ErrorCategoryAPIValidation {
		t.Fatalf("category = %q", apiErr.Category)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", apiErr.StatusCode)
	}
}

func TestGetPhoneNumberHandlesNullResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("null"))
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.GetPhoneNumber(context.Background())
	if err != nil {
		t.Fatalf("GetPhoneNumber() error = %v", err)
	}
	if response != nil {
		t.Fatalf("response = %#v, want nil", response)
	}
}

