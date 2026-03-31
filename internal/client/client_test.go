package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestWhoAmIUsesBearerTokenAndParsesFullResponse(t *testing.T) {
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
		_, _ = io.WriteString(w, `{
			"id": "8ab14f12-b771-4254-bb0f-6e0b4f0dd04f",
			"label": "customer-support",
			"agnt_key_hash": "agnt_3f41e0d6f8a1...",
			"is_active": true,
			"phone_number": {
				"id": "5d9c7874-1db1-4d32-9ef0-3f216a7bd0db",
				"number": "+13156200700",
				"country_iso2": "US",
				"created_at": "2026-03-13T00:00:00Z"
			},
			"email_inbox": {
				"id": "7bc353f3-540d-4c57-b4f7-3298b6ce8e89",
				"address": "support@example.com",
				"created_at": "2026-03-13T00:00:00Z"
			},
			"wallet": {
				"id": "0db70fd2-0af2-4d91-a396-61ab8ea461ad",
				"provider": "privy",
				"chain": "base",
				"address": "0xabc",
				"custody": "self-custodial",
				"status": "active",
				"delegated": true,
				"spend_policy": {
					"asset": "USDC",
					"chain": "base",
					"max_per_tx_atomic": "1000000",
					"max_daily_atomic": "10000000"
				},
				"created_at": "2026-03-13T00:00:00Z"
			},
			"created_at": "2026-03-13T00:00:00Z"
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WhoAmI(context.Background())
	if err != nil {
		t.Fatalf("WhoAmI() error = %v", err)
	}

	if response.ID != "8ab14f12-b771-4254-bb0f-6e0b4f0dd04f" {
		t.Fatalf("response.ID = %q", response.ID)
	}
	if !response.IsActive {
		t.Fatal("response.IsActive = false, want true")
	}
	if response.Label == nil || *response.Label != "customer-support" {
		t.Fatalf("response.Label = %#v", response.Label)
	}
	if response.PhoneNumber == nil || response.PhoneNumber.Number != "+13156200700" {
		t.Fatalf("response.PhoneNumber = %#v", response.PhoneNumber)
	}
	if response.EmailInbox == nil || response.EmailInbox.Address != "support@example.com" {
		t.Fatalf("response.EmailInbox = %#v", response.EmailInbox)
	}
	if response.Wallet == nil || response.Wallet.Address != "0xabc" || response.Wallet.Chain != "base" {
		t.Fatalf("response.Wallet = %#v", response.Wallet)
	}
}

func TestWhoAmIAllowsOptionalResourcesToBeNull(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"id": "agent_123",
			"is_active": true,
			"phone_number": null,
			"email_inbox": null,
			"wallet": null
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WhoAmI(context.Background())
	if err != nil {
		t.Fatalf("WhoAmI() error = %v", err)
	}

	if response.PhoneNumber != nil || response.EmailInbox != nil || response.Wallet != nil {
		t.Fatalf("optional resources should be nil: %+v", response)
	}
}

func TestWhoAmIMapsUnauthorizedError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"detail":"Invalid AGNT_KEY"}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	_, err := cli.WhoAmI(context.Background())
	expectAPIError(t, err, ErrorCategoryAuth, http.StatusUnauthorized, "Invalid AGNT_KEY")
}

func TestListInboxIncludesQueryParametersAndParsesPagination(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/v1/email/inbox" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("limit"); got != "20" {
			t.Fatalf("limit = %q", got)
		}
		if got := r.URL.Query().Get("cursor"); got != "opaque-cursor" {
			t.Fatalf("cursor = %q", got)
		}
		if got := r.URL.Query().Get("direction"); got != "outbound" {
			t.Fatalf("direction = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"items": [
				{
					"id": "8a8f6a4c-9f23-4e7f-8948-3a39bde16b76",
					"direction": "outbound",
					"subject": "Hello from AgentID",
					"from": "support@example.com",
					"to": ["user@example.com"],
					"cc": [],
					"bcc": [],
					"reply_to": [],
					"text": "This email was sent with AGNT_KEY.",
					"html": null,
					"attachments": [],
					"headers": {},
					"parsed_data": {},
					"status": "queued",
					"received_at": null,
					"sent_at": "2026-03-13T00:01:00+00:00",
					"created_at": "2026-03-13T00:01:00+00:00"
				}
			],
			"next_cursor": "next-page-token"
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.ListInbox(context.Background(), 20, "opaque-cursor", "outbound")
	if err != nil {
		t.Fatalf("ListInbox() error = %v", err)
	}

	if len(response.Items) != 1 {
		t.Fatalf("len(response.Items) = %d", len(response.Items))
	}
	if response.Items[0].ID != "8a8f6a4c-9f23-4e7f-8948-3a39bde16b76" {
		t.Fatalf("message ID = %q", response.Items[0].ID)
	}
	if response.NextCursor == nil || *response.NextCursor != "next-page-token" {
		t.Fatalf("next cursor = %#v", response.NextCursor)
	}
}

func TestListInboxMapsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{
			name:          "business rule",
			statusCode:    http.StatusBadRequest,
			body:          `{"detail":"Invalid cursor"}`,
			wantCategory:  ErrorCategoryAPIValidation,
			wantDetailSub: "Invalid cursor",
		},
		{
			name:          "unauthorized",
			statusCode:    http.StatusUnauthorized,
			body:          `{"detail":"Invalid AGNT_KEY"}`,
			wantCategory:  ErrorCategoryAuth,
			wantDetailSub: "Invalid AGNT_KEY",
		},
		{
			name:          "validation",
			statusCode:    http.StatusUnprocessableEntity,
			body:          `{"detail":[{"loc":["query","limit"],"msg":"Input should be less than or equal to 100","type":"less_than_equal"}]}`,
			wantCategory:  ErrorCategoryAPIValidation,
			wantDetailSub: "query",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.ListInbox(context.Background(), 101, "", "")
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestGetEmailMessageUsesPathAndMapsErrors(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("method = %s", r.Method)
			}
			if r.URL.Path != "/v1/email/messages/msg_123" {
				t.Fatalf("path = %s", r.URL.Path)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"id": "msg_123",
				"direction": "inbound",
				"status": "received",
				"created_at": "2026-03-13T00:00:00+00:00",
				"from": "sender@example.com",
				"to": ["agent@example.com"],
				"cc": [],
				"bcc": [],
				"reply_to": [],
				"text": "Use 123456 to finish login.",
				"html": "<p>Use 123456 to finish login.</p>",
				"attachments": [],
				"headers": {},
				"parsed_data": {
					"verification_codes": ["123456"]
				},
				"subject": "Your verification code",
				"received_at": "2026-03-13T00:00:00+00:00",
				"sent_at": null
			}`)
		}))
		defer server.Close()

		cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
		response, err := cli.GetEmailMessage(context.Background(), "msg_123")
		if err != nil {
			t.Fatalf("GetEmailMessage() error = %v", err)
		}
		if response.ID != "msg_123" || response.Status != "received" {
			t.Fatalf("unexpected response: %+v", response)
		}
	})

	errorTests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{"missing inbox", http.StatusBadRequest, `{"detail":"No email inbox provisioned"}`, ErrorCategoryAPIValidation, "No email inbox provisioned"},
		{"unauthorized", http.StatusUnauthorized, `{"detail":"Invalid AGNT_KEY"}`, ErrorCategoryAuth, "Invalid AGNT_KEY"},
		{"not found", http.StatusNotFound, `{"detail":"Message not found"}`, ErrorCategoryAPI, "Message not found"},
	}

	for _, tt := range errorTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.GetEmailMessage(context.Background(), "msg_123")
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestSendEmailMarshalsRequestAndParsesResponse(t *testing.T) {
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

		var request SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if len(request.To) != 1 || request.To[0] != "user@example.com" {
			t.Fatalf("request.To = %#v", request.To)
		}
		if request.Subject != "Hello" || request.BodyText != "Plain text" {
			t.Fatalf("unexpected request: %+v", request)
		}
		if request.Category != "transactional" {
			t.Fatalf("request.Category = %q", request.Category)
		}
		if len(request.CC) != 1 || request.CC[0] != "cc@example.com" {
			t.Fatalf("request.CC = %#v", request.CC)
		}
		if request.Headers["X-Campaign"] != "spring-launch" {
			t.Fatalf("request.Headers = %#v", request.Headers)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"status": "sent",
			"data": {
				"id": "uuid",
				"direction": "outbound",
				"status": "queued",
				"created_at": "2026-03-13T00:01:00+00:00",
				"to": ["user@example.com"],
				"cc": [],
				"bcc": [],
				"reply_to": [],
				"attachments": [],
				"headers": {},
				"parsed_data": {}
			}
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.SendEmail(context.Background(), SendEmailRequest{
		To:       []string{"user@example.com"},
		CC:       []string{"cc@example.com"},
		Subject:  "Hello",
		BodyText: "Plain text",
		Category: "transactional",
		Headers:  map[string]string{"X-Campaign": "spring-launch"},
	})
	if err != nil {
		t.Fatalf("SendEmail() error = %v", err)
	}

	if response.Status != "sent" || response.Data.ID != "uuid" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestSendEmailMapsValidationAndThrottleErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{
			name:          "validation",
			statusCode:    http.StatusUnprocessableEntity,
			body:          `{"detail":[{"loc":["body","to"],"msg":"field required","type":"missing"}]}`,
			wantCategory:  ErrorCategoryAPIValidation,
			wantDetailSub: "field required",
		},
		{
			name:          "throttle",
			statusCode:    http.StatusTooManyRequests,
			body:          `{"detail":"Rate limit exceeded"}`,
			wantCategory:  ErrorCategoryAPI,
			wantDetailSub: "Rate limit exceeded",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if tt.statusCode == http.StatusTooManyRequests {
					w.Header().Set("Retry-After", "5")
				}
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.SendEmail(context.Background(), SendEmailRequest{
				To:       []string{"user@example.com"},
				Subject:  "Hello",
				BodyText: "Plain text",
			})
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestReplyEmailUsesPathAndBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/email/reply/msg_123" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}

		var request ReplyEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if request.BodyText != "Thanks for your message" {
			t.Fatalf("request.BodyText = %q", request.BodyText)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"status":"sent",
			"data":{
				"id":"reply_123",
				"direction":"outbound",
				"status":"queued",
				"created_at":"2026-03-13T00:01:00+00:00",
				"to":["sender@example.com"],
				"cc":[],
				"bcc":[],
				"reply_to":[],
				"attachments":[],
				"headers":{},
				"parsed_data":{}
			}
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.ReplyEmail(context.Background(), "msg_123", ReplyEmailRequest{BodyText: "Thanks for your message"})
	if err != nil {
		t.Fatalf("ReplyEmail() error = %v", err)
	}
	if response.Status != "sent" || response.Data.ID != "reply_123" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestGetPhoneNumberHandlesProvisionedAndNullResponses(t *testing.T) {
	t.Parallel()

	t.Run("provisioned", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/sms/number" {
				t.Fatalf("path = %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"number":"+13156200700","country_iso2":"US","provider":"textverified"}`)
		}))
		defer server.Close()

		cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
		response, err := cli.GetPhoneNumber(context.Background())
		if err != nil {
			t.Fatalf("GetPhoneNumber() error = %v", err)
		}
		if response == nil || response.Number != "+13156200700" || response.Provider != "textverified" {
			t.Fatalf("unexpected response: %#v", response)
		}
	})

	t.Run("null", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "null")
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
	})
}

func TestListSMSIncludesQueryParametersAndParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/v1/sms/messages" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("limit"); got != "20" {
			t.Fatalf("limit = %q", got)
		}
		if got := r.URL.Query().Get("offset"); got != "5" {
			t.Fatalf("offset = %q", got)
		}
		if got := r.URL.Query().Get("direction"); got != "inbound" {
			t.Fatalf("direction = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `[
			{
				"message_id": "uuid",
				"direction": "inbound",
				"from_number": "61476882350",
				"to_number": "3156200700",
				"raw_payload": {
					"source": "textverified",
					"provider_message_id": "01KKR4RYSNNNSBYFS8XF4X6KYE",
					"raw_message": "test"
				},
				"created_at": "2026-03-15T07:01:10.069868+00:00"
			}
		]`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.ListSMS(context.Background(), 20, 5, "inbound")
	if err != nil {
		t.Fatalf("ListSMS() error = %v", err)
	}
	if len(response) != 1 || response[0].MessageID != "uuid" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestListSMSMapsValidationError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"detail":[{"loc":["query","limit"],"msg":"Input should be less than or equal to 100","type":"less_than_equal"}]}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	_, err := cli.ListSMS(context.Background(), 101, 0, "")
	expectAPIError(t, err, ErrorCategoryAPIValidation, http.StatusUnprocessableEntity, "less than or equal")
}

func TestWaitForCodeMarshalsRequestAndMapsErrors(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/sms/wait-for-code" {
				t.Fatalf("path = %s", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s", r.Method)
			}

			var request WaitForCodeRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if request.ServiceName != "brevo" || request.Timeout != 300 {
				t.Fatalf("unexpected request: %+v", request)
			}
			if request.RequestID == nil || *request.RequestID != "otp-req-1" {
				t.Fatalf("request.RequestID = %#v", request.RequestID)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"code": "766136",
				"from_number": "8556428544",
				"raw_message": "Your Brevo activation code is 766136.",
				"received_at": "2026-03-11T11:58:17.554867+00:00",
				"request_id": "otp-req-1"
			}`)
		}))
		defer server.Close()

		requestID := "otp-req-1"
		cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
		response, err := cli.WaitForCode(context.Background(), WaitForCodeRequest{
			ServiceName: "brevo",
			Timeout:     300,
			RequestID:   &requestID,
		})
		if err != nil {
			t.Fatalf("WaitForCode() error = %v", err)
		}
		if response.Code == nil || *response.Code != "766136" {
			t.Fatalf("response.Code = %#v", response.Code)
		}
	})

	errorTests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{"missing number", http.StatusBadRequest, `{"detail":"No phone number provisioned"}`, ErrorCategoryAPIValidation, "No phone number provisioned"},
		{"unauthorized", http.StatusUnauthorized, `{"detail":"Invalid AGNT_KEY"}`, ErrorCategoryAuth, "Invalid AGNT_KEY"},
		{"timeout", http.StatusRequestTimeout, `{"detail":"Timed out waiting for verification code"}`, ErrorCategoryTimeout, "Timed out waiting"},
	}

	for _, tt := range errorTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.WaitForCode(context.Background(), WaitForCodeRequest{Timeout: 300})
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestWalletBalanceParsesResponseAndMapsErrors(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/wallet/balance" {
				t.Fatalf("path = %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"wallet_id": "wallet_xxx",
				"address": "0xabc",
				"chain": "base",
				"assets": [
					{
						"asset": "ETH",
						"chain": "base",
						"token_address": null,
						"decimals": 18,
						"amount_atomic": "0",
						"formatted_amount": "0",
						"symbol": "ETH"
					},
					{
						"asset": "USDC",
						"chain": "base",
						"token_address": "0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
						"decimals": 6,
						"amount_atomic": "0",
						"formatted_amount": "0",
						"symbol": "USDC"
					}
				]
			}`)
		}))
		defer server.Close()

		cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
		response, err := cli.WalletBalance(context.Background())
		if err != nil {
			t.Fatalf("WalletBalance() error = %v", err)
		}
		if response.WalletID != "wallet_xxx" || len(response.Assets) != 2 {
			t.Fatalf("unexpected response: %+v", response)
		}
	})

	errorTests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{"missing wallet", http.StatusBadRequest, `{"detail":"No wallet provisioned"}`, ErrorCategoryAPIValidation, "No wallet provisioned"},
		{"unauthorized", http.StatusUnauthorized, `{"detail":"Invalid AGNT_KEY"}`, ErrorCategoryAuth, "Invalid AGNT_KEY"},
	}

	for _, tt := range errorTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.WalletBalance(context.Background())
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestWalletAddressParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/wallet/address" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"address":"0xabc","chain":"base"}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WalletAddress(context.Background())
	if err != nil {
		t.Fatalf("WalletAddress() error = %v", err)
	}
	if response.Address != "0xabc" || response.Chain != "base" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestWalletPolicyParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/wallet/policy" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"asset":"USDC",
			"chain":"base",
			"token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
			"decimals":6,
			"max_per_tx_atomic":"1000000",
			"max_daily_atomic":"10000000",
			"allowlisted_addresses":["0x1111111111111111111111111111111111111111"]
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WalletPolicy(context.Background())
	if err != nil {
		t.Fatalf("WalletPolicy() error = %v", err)
	}
	if response.Asset != "USDC" || response.Decimals != 6 {
		t.Fatalf("unexpected response: %+v", response)
	}
	if len(response.AllowlistedAddresses) != 1 {
		t.Fatalf("allowlisted = %#v", response.AllowlistedAddresses)
	}
}

func TestWalletIntentsIncludesQueryAndParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/wallet/intents" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("limit"); got != "20" {
			t.Fatalf("limit = %q", got)
		}
		if got := r.URL.Query().Get("cursor"); got != "next-page-token" {
			t.Fatalf("cursor = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"items":[
				{
					"id":"uuid",
					"status":"pending_confirmation",
					"asset":"USDC",
					"chain":"base",
					"token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
					"recipient_address":"0x1111111111111111111111111111111111111111",
					"amount_atomic":"1000000",
					"tx_hash":null,
					"failure_reason":null,
					"created_at":"2026-03-13T00:00:00Z",
					"updated_at":"2026-03-13T00:00:00Z",
					"confirmed_at":null
				}
			],
			"next_cursor":"next-page-token-2"
		}`)
	}))
	defer server.Close()

	cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
	response, err := cli.WalletIntents(context.Background(), 20, "next-page-token")
	if err != nil {
		t.Fatalf("WalletIntents() error = %v", err)
	}
	if len(response.Items) != 1 || response.Items[0].ID != "uuid" {
		t.Fatalf("unexpected response: %+v", response)
	}
	if response.NextCursor == nil || *response.NextCursor != "next-page-token-2" {
		t.Fatalf("next cursor = %#v", response.NextCursor)
	}
}

func TestWalletSendMarshalsRequestAndMapsErrors(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/wallet/send" {
				t.Fatalf("path = %s", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Fatalf("method = %s", r.Method)
			}

			var request TransferIntentCreateRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if request.To != "0x1111111111111111111111111111111111111111" {
				t.Fatalf("request.To = %q", request.To)
			}
			if request.AmountAtomic != "1000000" || request.Asset != "USDC" || request.Chain != "base" {
				t.Fatalf("unexpected request: %+v", request)
			}
			if request.IdempotencyKey == nil || *request.IdempotencyKey != "send-001" {
				t.Fatalf("request.IdempotencyKey = %#v", request.IdempotencyKey)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"id": "uuid",
				"status": "pending_confirmation",
				"asset": "USDC",
				"chain": "base",
				"token_address": "0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
				"recipient_address": "0x1111111111111111111111111111111111111111",
				"amount_atomic": "1000000",
				"tx_hash": null,
				"failure_reason": null,
				"created_at": "2026-03-13T00:00:00Z",
				"updated_at": "2026-03-13T00:00:00Z",
				"confirmed_at": null
			}`)
		}))
		defer server.Close()

		idempotencyKey := "send-001"
		cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
		response, err := cli.WalletSend(context.Background(), TransferIntentCreateRequest{
			To:             "0x1111111111111111111111111111111111111111",
			Asset:          "USDC",
			Chain:          "base",
			AmountAtomic:   "1000000",
			IdempotencyKey: &idempotencyKey,
		})
		if err != nil {
			t.Fatalf("WalletSend() error = %v", err)
		}
		if response.Status != "pending_confirmation" || response.ID != "uuid" {
			t.Fatalf("unexpected response: %+v", response)
		}
	})

	errorTests := []struct {
		name          string
		statusCode    int
		body          string
		wantCategory  string
		wantDetailSub string
	}{
		{"missing wallet", http.StatusBadRequest, `{"detail":"No wallet provisioned"}`, ErrorCategoryAPIValidation, "No wallet provisioned"},
		{"unauthorized", http.StatusUnauthorized, `{"detail":"Invalid AGNT_KEY"}`, ErrorCategoryAuth, "Invalid AGNT_KEY"},
		{"spend policy", http.StatusForbidden, `{"detail":"Spend policy violation"}`, ErrorCategoryAuth, "Spend policy violation"},
		{"idempotency conflict", http.StatusConflict, `{"detail":"Request conflicts with existing runtime state"}`, ErrorCategoryAPIValidation, "existing runtime state"},
	}

	for _, tt := range errorTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			cli := New(server.URL, "agnt_test", 5*time.Second, server.Client())
			_, err := cli.WalletSend(context.Background(), TransferIntentCreateRequest{
				To:           "0x1111111111111111111111111111111111111111",
				AmountAtomic: "1000000",
			})
			expectAPIError(t, err, tt.wantCategory, tt.statusCode, tt.wantDetailSub)
		})
	}
}

func TestDoJSONMapsTimeoutRequestErrors(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return nil, &url.Error{
				Op:  req.Method,
				URL: req.URL.String(),
				Err: timeoutNetError{},
			}
		}),
	}

	cli := New("https://api.agent-id.dev", "agnt_test", 5*time.Second, httpClient)
	_, err := cli.WhoAmI(context.Background())
	expectAPIError(t, err, ErrorCategoryTimeout, 0, "")
}

func TestDoJSONMapsNetworkRequestErrors(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return nil, &url.Error{
				Op:  req.Method,
				URL: req.URL.String(),
				Err: errors.New("dial tcp: connection refused"),
			}
		}),
	}

	cli := New("https://api.agent-id.dev", "agnt_test", 5*time.Second, httpClient)
	_, err := cli.WhoAmI(context.Background())
	expectAPIError(t, err, ErrorCategoryNetwork, 0, "")
}

func expectAPIError(t *testing.T, err error, wantCategory string, wantStatusCode int, wantDetailSubstring string) *Error {
	t.Helper()

	if err == nil {
		t.Fatal("error = nil, want error")
	}

	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	if apiErr.Category != wantCategory {
		t.Fatalf("category = %q, want %q", apiErr.Category, wantCategory)
	}
	if apiErr.StatusCode != wantStatusCode {
		t.Fatalf("status code = %d, want %d", apiErr.StatusCode, wantStatusCode)
	}
	if wantDetailSubstring != "" && !strings.Contains(detailString(apiErr.Detail), wantDetailSubstring) {
		t.Fatalf("detail = %q, want substring %q", detailString(apiErr.Detail), wantDetailSubstring)
	}

	return apiErr
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type timeoutNetError struct{}

func (timeoutNetError) Error() string   { return "timeout" }
func (timeoutNetError) Timeout() bool   { return true }
func (timeoutNetError) Temporary() bool { return true }
