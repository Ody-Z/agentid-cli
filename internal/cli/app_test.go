package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJSONModeSuccessForAllShippedCommands(t *testing.T) {
	t.Parallel()

	fileInputBody := `{"to":"0x1111111111111111111111111111111111111111","asset":"USDC","chain":"base","amount_atomic":"1000000","idempotency_key":"send-001"}`
	fileInputPath := writeTempFile(t, fileInputBody)

	tests := []struct {
		name               string
		args               []string
		stdin              string
		wantMethod         string
		wantPath           string
		wantQuery          map[string]string
		wantRequestJSON    string
		responseStatusCode int
		responseBody       string
		wantJSON           string
	}{
		{
			name:       "agent whoami",
			args:       []string{"--json", "agent", "whoami"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/agents/me",
			responseBody: `{
				"id":"8ab14f12-b771-4254-bb0f-6e0b4f0dd04f",
				"label":"customer-support",
				"agnt_key_hash":"agnt_3f41e0d6f8a1...",
				"is_active":true,
				"phone_number":{"id":"5d9c7874-1db1-4d32-9ef0-3f216a7bd0db","number":"+13156200700","country_iso2":"US","created_at":"2026-03-13T00:00:00Z"},
				"email_inbox":{"id":"7bc353f3-540d-4c57-b4f7-3298b6ce8e89","address":"support@example.com","created_at":"2026-03-13T00:00:00Z"},
				"wallet":{"id":"0db70fd2-0af2-4d91-a396-61ab8ea461ad","provider":"privy","chain":"base","address":"0xabc","custody":"self-custodial","status":"active","delegated":true,"created_at":"2026-03-13T00:00:00Z"},
				"created_at":"2026-03-13T00:00:00Z"
			}`,
			wantJSON: `{
				"id":"8ab14f12-b771-4254-bb0f-6e0b4f0dd04f",
				"label":"customer-support",
				"agnt_key_hash":"agnt_3f41e0d6f8a1...",
				"is_active":true,
				"phone_number":{"id":"5d9c7874-1db1-4d32-9ef0-3f216a7bd0db","number":"+13156200700","country_iso2":"US","created_at":"2026-03-13T00:00:00Z"},
				"email_inbox":{"id":"7bc353f3-540d-4c57-b4f7-3298b6ce8e89","address":"support@example.com","created_at":"2026-03-13T00:00:00Z"},
				"wallet":{"id":"0db70fd2-0af2-4d91-a396-61ab8ea461ad","provider":"privy","chain":"base","address":"0xabc","custody":"self-custodial","status":"active","delegated":true,"spend_policy":null,"created_at":"2026-03-13T00:00:00Z"},
				"created_at":"2026-03-13T00:00:00Z"
			}`,
		},
		{
			name:       "email inbox list",
			args:       []string{"--json", "email", "inbox", "list", "--limit", "20", "--cursor", "next-page-token", "--direction", "outbound"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/email/inbox",
			wantQuery: map[string]string{
				"limit":     "20",
				"cursor":    "next-page-token",
				"direction": "outbound",
			},
			responseBody: `{
				"items":[{
					"id":"8a8f6a4c-9f23-4e7f-8948-3a39bde16b76",
					"direction":"outbound",
					"subject":"Hello from AgentID",
					"from":"support@example.com",
					"to":["user@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"text":"This email was sent with AGNT_KEY.",
					"html":null,
					"attachments":[],
					"headers":{},
					"parsed_data":{},
					"status":"queued",
					"received_at":null,
					"sent_at":"2026-03-13T00:01:00+00:00",
					"created_at":"2026-03-13T00:01:00+00:00"
				}],
				"next_cursor":"next-page-token-2"
			}`,
			wantJSON: `{
				"items":[{
					"id":"8a8f6a4c-9f23-4e7f-8948-3a39bde16b76",
					"direction":"outbound",
					"provider_message_id":null,
					"internet_message_id":null,
					"subject":"Hello from AgentID",
					"from":"support@example.com",
					"to":["user@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"text":"This email was sent with AGNT_KEY.",
					"html":null,
					"attachments":[],
					"headers":{},
					"parsed_data":{},
					"status":"queued",
					"received_at":null,
					"sent_at":"2026-03-13T00:01:00+00:00",
					"created_at":"2026-03-13T00:01:00+00:00"
				}],
				"next_cursor":"next-page-token-2"
			}`,
		},
		{
			name:       "email message get",
			args:       []string{"--json", "email", "message", "get", "msg_123"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/email/messages/msg_123",
			responseBody: `{
				"id":"msg_123",
				"direction":"inbound",
				"provider_message_id":"incoming-1",
				"internet_message_id":"<msg-1@example.com>",
				"subject":"Your verification code",
				"from":"sender@example.com",
				"to":["agent@example.com"],
				"cc":[],
				"bcc":[],
				"reply_to":[],
				"text":"Use 123456 to finish login.",
				"html":"<p>Use <strong>123456</strong> to finish login.</p>",
				"attachments":[],
				"headers":{},
				"parsed_data":{"verification_codes":["123456"]},
				"status":"received",
				"received_at":"2026-03-13T00:00:00+00:00",
				"sent_at":null,
				"created_at":"2026-03-13T00:00:00+00:00"
			}`,
			wantJSON: `{
				"id":"msg_123",
				"direction":"inbound",
				"provider_message_id":"incoming-1",
				"internet_message_id":"<msg-1@example.com>",
				"subject":"Your verification code",
				"from":"sender@example.com",
				"to":["agent@example.com"],
				"cc":[],
				"bcc":[],
				"reply_to":[],
				"text":"Use 123456 to finish login.",
				"html":"<p>Use <strong>123456</strong> to finish login.</p>",
				"attachments":[],
				"headers":{},
				"parsed_data":{"verification_codes":["123456"]},
				"status":"received",
				"received_at":"2026-03-13T00:00:00+00:00",
				"sent_at":null,
				"created_at":"2026-03-13T00:00:00+00:00"
			}`,
		},
		{
			name:            "email reply",
			args:            []string{"--json", "email", "reply", "msg_123", "--input", "-"},
			stdin:           `{"body_text":"Thanks for your message"}`,
			wantMethod:      http.MethodPost,
			wantPath:        "/v1/email/reply/msg_123",
			wantRequestJSON: `{"body_text":"Thanks for your message"}`,
			responseBody: `{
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
			}`,
			wantJSON: `{
				"status":"sent",
				"data":{
					"id":"reply_123",
					"direction":"outbound",
					"from":null,
					"internet_message_id":null,
					"provider_message_id":null,
					"subject":null,
					"status":"queued",
					"created_at":"2026-03-13T00:01:00+00:00",
					"to":["sender@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"text":null,
					"html":null,
					"attachments":[],
					"headers":{},
					"parsed_data":{},
					"received_at":null,
					"sent_at":null
				}
			}`,
		},
		{
			name:            "email send",
			args:            []string{"--json", "email", "send", "--input", "-"},
			stdin:           `{"to":["user@example.com"],"subject":"Hello from AgentID","body_text":"This email was sent with AGNT_KEY.","category":"transactional"}`,
			wantMethod:      http.MethodPost,
			wantPath:        "/v1/email/send",
			wantRequestJSON: `{"to":["user@example.com"],"subject":"Hello from AgentID","body_text":"This email was sent with AGNT_KEY.","category":"transactional"}`,
			responseBody: `{
				"status":"sent",
				"data":{
					"id":"8a8f6a4c-9f23-4e7f-8948-3a39bde16b76",
					"direction":"outbound",
					"status":"queued",
					"created_at":"2026-03-13T00:01:00+00:00",
					"to":["user@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"attachments":[],
					"headers":{},
					"parsed_data":{}
				}
			}`,
			wantJSON: `{
				"status":"sent",
				"data":{
					"id":"8a8f6a4c-9f23-4e7f-8948-3a39bde16b76",
					"direction":"outbound",
					"from":null,
					"internet_message_id":null,
					"provider_message_id":null,
					"subject":null,
					"status":"queued",
					"created_at":"2026-03-13T00:01:00+00:00",
					"to":["user@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"text":null,
					"html":null,
					"attachments":[],
					"headers":{},
					"parsed_data":{},
					"received_at":null,
					"sent_at":null
				}
			}`,
		},
		{
			name:       "sms number",
			args:       []string{"--json", "sms", "number"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/sms/number",
			responseBody: `{
				"number":"+13156200700",
				"country_iso2":"US",
				"provider":"textverified"
			}`,
			wantJSON: `{
				"number":"+13156200700",
				"country_iso2":"US",
				"provider":"textverified"
			}`,
		},
		{
			name:       "sms messages",
			args:       []string{"--json", "sms", "messages", "--limit", "20", "--offset", "5", "--direction", "inbound"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/sms/messages",
			wantQuery: map[string]string{
				"limit":     "20",
				"offset":    "5",
				"direction": "inbound",
			},
			responseBody: `[
				{
					"message_id":"uuid",
					"direction":"inbound",
					"from_number":"61476882350",
					"to_number":"3156200700",
					"raw_payload":{"source":"textverified","provider_message_id":"01KKR4RYSNNNSBYFS8XF4X6KYE","raw_message":"test"},
					"created_at":"2026-03-15T07:01:10.069868+00:00"
				}
			]`,
			wantJSON: `[
				{
					"message_id":"uuid",
					"direction":"inbound",
					"from_number":"61476882350",
					"to_number":"3156200700",
					"raw_payload":{"source":"textverified","provider_message_id":"01KKR4RYSNNNSBYFS8XF4X6KYE","raw_message":"test"},
					"created_at":"2026-03-15T07:01:10.069868+00:00"
				}
			]`,
		},
		{
			name:            "sms wait-for-code",
			args:            []string{"--json", "sms", "wait-for-code", "--input", "-"},
			stdin:           `{"service_name":"brevo","timeout":300,"request_id":"otp-req-1"}`,
			wantMethod:      http.MethodPost,
			wantPath:        "/v1/sms/wait-for-code",
			wantRequestJSON: `{"service_name":"brevo","timeout":300,"request_id":"otp-req-1"}`,
			responseBody: `{
				"code":"766136",
				"from_number":"8556428544",
				"raw_message":"Your Brevo activation code is 766136.",
				"received_at":"2026-03-11T11:58:17.554867+00:00",
				"request_id":"otp-req-1"
			}`,
			wantJSON: `{
				"code":"766136",
				"from_number":"8556428544",
				"raw_message":"Your Brevo activation code is 766136.",
				"received_at":"2026-03-11T11:58:17.554867+00:00",
				"request_id":"otp-req-1"
			}`,
		},
		{
			name:       "wallet balance",
			args:       []string{"--json", "wallet", "balance"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/wallet/balance",
			responseBody: `{
				"wallet_id":"wallet_xxx",
				"address":"0xabc",
				"chain":"base",
				"assets":[
					{"asset":"ETH","chain":"base","token_address":null,"decimals":18,"amount_atomic":"0","formatted_amount":"0","symbol":"ETH"},
					{"asset":"USDC","chain":"base","token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913","decimals":6,"amount_atomic":"0","formatted_amount":"0","symbol":"USDC"}
				]
			}`,
			wantJSON: `{
				"wallet_id":"wallet_xxx",
				"address":"0xabc",
				"chain":"base",
				"assets":[
					{"asset":"ETH","chain":"base","token_address":null,"decimals":18,"amount_atomic":"0","formatted_amount":"0","symbol":"ETH"},
					{"asset":"USDC","chain":"base","token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913","decimals":6,"amount_atomic":"0","formatted_amount":"0","symbol":"USDC"}
				]
			}`,
		},
		{
			name:       "wallet address",
			args:       []string{"--json", "wallet", "address"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/wallet/address",
			responseBody: `{
				"address":"0xabc",
				"chain":"base"
			}`,
			wantJSON: `{
				"address":"0xabc",
				"chain":"base"
			}`,
		},
		{
			name:       "wallet policy",
			args:       []string{"--json", "wallet", "policy"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/wallet/policy",
			responseBody: `{
				"asset":"USDC",
				"chain":"base",
				"token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
				"decimals":6,
				"max_per_tx_atomic":"1000000",
				"max_daily_atomic":"10000000",
				"allowlisted_addresses":["0x1111111111111111111111111111111111111111"]
			}`,
			wantJSON: `{
				"asset":"USDC",
				"chain":"base",
				"token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
				"decimals":6,
				"max_per_tx_atomic":"1000000",
				"max_daily_atomic":"10000000",
				"allowlisted_addresses":["0x1111111111111111111111111111111111111111"]
			}`,
		},
		{
			name:       "wallet intents",
			args:       []string{"--json", "wallet", "intents", "--limit", "20", "--cursor", "next-page-token"},
			wantMethod: http.MethodGet,
			wantPath:   "/v1/wallet/intents",
			wantQuery: map[string]string{
				"limit":  "20",
				"cursor": "next-page-token",
			},
			responseBody: `{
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
			}`,
			wantJSON: `{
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
			}`,
		},
		{
			name:            "wallet send",
			args:            []string{"--json", "wallet", "send", "--input", fileInputPath},
			wantMethod:      http.MethodPost,
			wantPath:        "/v1/wallet/send",
			wantRequestJSON: fileInputBody,
			responseBody: `{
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
			}`,
			wantJSON: `{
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
			}`,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.wantMethod {
					t.Fatalf("method = %s, want %s", r.Method, tt.wantMethod)
				}
				if r.URL.Path != tt.wantPath {
					t.Fatalf("path = %s, want %s", r.URL.Path, tt.wantPath)
				}
				for key, value := range tt.wantQuery {
					if got := r.URL.Query().Get(key); got != value {
						t.Fatalf("query[%s] = %q, want %q", key, got, value)
					}
				}
				if tt.wantRequestJSON != "" {
					assertJSONBody(t, r.Body, tt.wantRequestJSON)
				}

				w.Header().Set("Content-Type", "application/json")
				if tt.responseStatusCode != 0 {
					w.WriteHeader(tt.responseStatusCode)
				}
				_, _ = io.WriteString(w, tt.responseBody)
			}))
			defer server.Close()

			app := newTestApp(bytes.NewBufferString(tt.stdin), envMap(map[string]string{
				"AGENTID_BASE_URL": server.URL,
				"AGENTID_AGNT_KEY": "agnt_test",
			}), server.Client())

			exitCode, stdout, stderr := runApp(t, app, tt.args)
			if exitCode != ExitSuccess {
				t.Fatalf("exitCode = %d", exitCode)
			}
			assertPrettyJSON(t, stdout, tt.wantJSON)
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestHumanReadableSmokeOutput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		args          []string
		responseBody  string
		expectedLines []string
	}{
		{
			name: "agent whoami",
			args: []string{"agent", "whoami"},
			responseBody: `{
				"id":"8ab14f12-b771-4254-bb0f-6e0b4f0dd04f",
				"label":"customer-support",
				"is_active":true,
				"phone_number":{"id":"5d9c7874-1db1-4d32-9ef0-3f216a7bd0db","number":"+13156200700","country_iso2":"US","created_at":"2026-03-13T00:00:00Z"},
				"email_inbox":{"id":"7bc353f3-540d-4c57-b4f7-3298b6ce8e89","address":"support@example.com","created_at":"2026-03-13T00:00:00Z"},
				"wallet":{"id":"0db70fd2-0af2-4d91-a396-61ab8ea461ad","provider":"privy","chain":"base","address":"0xabc","custody":"self-custodial","status":"active","delegated":true,"created_at":"2026-03-13T00:00:00Z"}
			}`,
			expectedLines: []string{
				"Agent 8ab14f12-b771-4254-bb0f-6e0b4f0dd04f",
				"active: true",
				"label: customer-support",
				"email inbox: support@example.com",
				"phone number: +13156200700",
				"wallet: 0xabc (base)",
			},
		},
		{
			name: "email inbox list",
			args: []string{"email", "inbox", "list"},
			responseBody: `{
				"items":[{
					"id":"msg_123",
					"direction":"outbound",
					"subject":"Hello from AgentID",
					"from":"support@example.com",
					"to":["user@example.com"],
					"cc":[],
					"bcc":[],
					"reply_to":[],
					"text":"This email was sent with AGNT_KEY.",
					"html":null,
					"attachments":[],
					"headers":{},
					"parsed_data":{},
					"status":"queued",
					"received_at":null,
					"sent_at":"2026-03-13T00:01:00+00:00",
					"created_at":"2026-03-13T00:01:00+00:00"
				}],
				"next_cursor":"next-page-token"
			}`,
			expectedLines: []string{
				"messages: 1",
				"- msg_123 [queued] from=support@example.com subject=Hello from AgentID",
				"next_cursor: next-page-token",
			},
		},
		{
			name: "sms number",
			args: []string{"sms", "number"},
			responseBody: `{
				"number":"+13156200700",
				"country_iso2":"US",
				"provider":"textverified"
			}`,
			expectedLines: []string{
				"number: +13156200700",
				"provider: textverified",
				"country: US",
			},
		},
		{
			name: "wallet balance",
			args: []string{"wallet", "balance"},
			responseBody: `{
				"wallet_id":"wallet_xxx",
				"address":"0xabc",
				"chain":"base",
				"assets":[
					{"asset":"ETH","chain":"base","token_address":null,"decimals":18,"amount_atomic":"0","formatted_amount":"0","symbol":"ETH"},
					{"asset":"USDC","chain":"base","token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913","decimals":6,"amount_atomic":"0","formatted_amount":"0","symbol":"USDC"}
				]
			}`,
			expectedLines: []string{
				"wallet: 0xabc",
				"chain: base",
				"- 0 ETH (0 atomic)",
				"- 0 USDC (0 atomic)",
			},
		},
		{
			name: "wallet address",
			args: []string{"wallet", "address"},
			responseBody: `{
				"address":"0xabc",
				"chain":"base"
			}`,
			expectedLines: []string{
				"address: 0xabc",
				"chain: base",
			},
		},
		{
			name: "wallet policy",
			args: []string{"wallet", "policy"},
			responseBody: `{
				"asset":"USDC",
				"chain":"base",
				"token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913",
				"decimals":6,
				"max_per_tx_atomic":"1000000",
				"max_daily_atomic":"10000000",
				"allowlisted_addresses":["0x1111111111111111111111111111111111111111"]
			}`,
			expectedLines: []string{
				"asset: USDC",
				"chain: base",
				"decimals: 6",
				"max_per_tx_atomic: 1000000",
				"max_daily_atomic: 10000000",
				"allowlisted_addresses: 0x1111111111111111111111111111111111111111",
			},
		},
		{
			name: "wallet intents",
			args: []string{"wallet", "intents"},
			responseBody: `{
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
				"next_cursor":"next-page-token"
			}`,
			expectedLines: []string{
				"intents: 1",
				"- uuid [pending_confirmation] 1000000 USDC -> 0x1111111111111111111111111111111111111111",
				"next_cursor: next-page-token",
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tt.responseBody)
			}))
			defer server.Close()

			app := newTestApp(bytes.NewBuffer(nil), envMap(map[string]string{
				"AGENTID_BASE_URL": server.URL,
				"AGENTID_AGNT_KEY": "agnt_test",
			}), server.Client())

			exitCode, stdout, stderr := runApp(t, app, tt.args)
			if exitCode != ExitSuccess {
				t.Fatalf("exitCode = %d", exitCode)
			}
			for _, line := range tt.expectedLines {
				if !strings.Contains(stdout, line) {
					t.Fatalf("stdout missing %q:\n%s", line, stdout)
				}
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestStructuredErrorsAndExitCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		args          []string
		httpClient    *http.Client
		statusCode    int
		responseBody  string
		wantExitCode  int
		wantErrJSON   string
	}{
		{
			name:         "auth",
			args:         []string{"--json", "agent", "whoami"},
			statusCode:   http.StatusUnauthorized,
			responseBody: `{"detail":"Invalid AGNT_KEY"}`,
			wantExitCode: ExitAuth,
			wantErrJSON: `{
				"error":{
					"category":"auth",
					"detail":"Invalid AGNT_KEY",
					"message":"API request failed with HTTP 401",
					"operation":"GET /v1/agents/me",
					"status_code":401
				}
			}`,
		},
		{
			name:         "api validation",
			args:         []string{"--json", "agent", "whoami"},
			statusCode:   http.StatusUnprocessableEntity,
			responseBody: `{"detail":[{"loc":["query","limit"],"msg":"field required","type":"missing"}]}`,
			wantExitCode: ExitValidation,
			wantErrJSON: `{
				"error":{
					"category":"api-validation",
					"detail":[{"loc":["query","limit"],"msg":"field required","type":"missing"}],
					"message":"API request failed with HTTP 422",
					"operation":"GET /v1/agents/me",
					"status_code":422
				}
			}`,
		},
		{
			name:         "timeout",
			args:         []string{"--json", "agent", "whoami"},
			statusCode:   http.StatusRequestTimeout,
			responseBody: `{"detail":"Timed out waiting for verification code"}`,
			wantExitCode: ExitTimeout,
			wantErrJSON: `{
				"error":{
					"category":"timeout",
					"detail":"Timed out waiting for verification code",
					"message":"API request failed with HTTP 408",
					"operation":"GET /v1/agents/me",
					"status_code":408
				}
			}`,
		},
		{
			name:         "generic api",
			args:         []string{"--json", "agent", "whoami"},
			statusCode:   http.StatusServiceUnavailable,
			responseBody: `{"detail":"Downstream dependency unavailable"}`,
			wantExitCode: ExitAPI,
			wantErrJSON: `{
				"error":{
					"category":"api",
					"detail":"Downstream dependency unavailable",
					"message":"API request failed with HTTP 503",
					"operation":"GET /v1/agents/me",
					"status_code":503
				}
			}`,
		},
		{
			name: "network",
			args: []string{"--json", "agent", "whoami"},
			httpClient: &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					return nil, &url.Error{
						Op:  req.Method,
						URL: req.URL.String(),
						Err: errors.New("dial tcp: connection refused"),
					}
				}),
			},
			wantExitCode: ExitNetwork,
			wantErrJSON: `{
				"error":{
					"category":"network",
					"message":"request failed",
					"operation":"GET /v1/agents/me"
				}
			}`,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var server *httptest.Server
			httpClient := tt.httpClient
			env := map[string]string{
				"AGENTID_BASE_URL": "https://api.agent-id.dev",
				"AGENTID_AGNT_KEY": "agnt_test",
			}
			if httpClient == nil {
				server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tt.statusCode)
					_, _ = io.WriteString(w, tt.responseBody)
				}))
				defer server.Close()
				httpClient = server.Client()
				env["AGENTID_BASE_URL"] = server.URL
			}

			app := newTestApp(bytes.NewBuffer(nil), envMap(env), httpClient)
			exitCode, stdout, stderr := runApp(t, app, tt.args)
			if exitCode != tt.wantExitCode {
				t.Fatalf("exitCode = %d, want %d", exitCode, tt.wantExitCode)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty", stdout)
			}
			assertPrettyJSON(t, stderr, tt.wantErrJSON)
		})
	}
}

func TestInputIngestionScenarios(t *testing.T) {
	t.Parallel()

	t.Run("stdin input succeeds", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assertJSONBody(t, r.Body, `{"to":["user@example.com"],"subject":"Hello from AgentID","body_text":"This email was sent with AGNT_KEY.","category":"transactional"}`)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"status":"sent","data":{"id":"msg_123","direction":"outbound","status":"queued","created_at":"2026-03-13T00:01:00+00:00","to":["user@example.com"],"cc":[],"bcc":[],"reply_to":[],"attachments":[],"headers":{},"parsed_data":{}}}`)
		}))
		defer server.Close()

		app := newTestApp(bytes.NewBufferString(`{"to":["user@example.com"],"subject":"Hello from AgentID","body_text":"This email was sent with AGNT_KEY.","category":"transactional"}`), envMap(map[string]string{
			"AGENTID_BASE_URL": server.URL,
			"AGENTID_AGNT_KEY": "agnt_test",
		}), server.Client())

		exitCode, _, stderr := runApp(t, app, []string{"email", "send", "--input", "-"})
		if exitCode != ExitSuccess {
			t.Fatalf("exitCode = %d", exitCode)
		}
		if stderr != "" {
			t.Fatalf("stderr = %q, want empty", stderr)
		}
	})

	t.Run("file input succeeds", func(t *testing.T) {
		t.Parallel()

		fileInputPath := writeTempFile(t, `{"to":"0x1111111111111111111111111111111111111111","asset":"USDC","chain":"base","amount_atomic":"1000000"}`)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assertJSONBody(t, r.Body, `{"to":"0x1111111111111111111111111111111111111111","asset":"USDC","chain":"base","amount_atomic":"1000000"}`)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"uuid","status":"pending_confirmation","asset":"USDC","chain":"base","token_address":"0x833589fCD6EDb6E08f4c7C32D4f71b54bdA02913","recipient_address":"0x1111111111111111111111111111111111111111","amount_atomic":"1000000","tx_hash":null,"failure_reason":null,"created_at":"2026-03-13T00:00:00Z","updated_at":"2026-03-13T00:00:00Z","confirmed_at":null}`)
		}))
		defer server.Close()

		app := newTestApp(bytes.NewBuffer(nil), envMap(map[string]string{
			"AGENTID_BASE_URL": server.URL,
			"AGENTID_AGNT_KEY": "agnt_test",
		}), server.Client())

		exitCode, _, stderr := runApp(t, app, []string{"wallet", "send", "--input", fileInputPath})
		if exitCode != ExitSuccess {
			t.Fatalf("exitCode = %d", exitCode)
		}
		if stderr != "" {
			t.Fatalf("stderr = %q, want empty", stderr)
		}
	})

	failureTests := []struct {
		name         string
		args         []string
		stdin        string
		wantExitCode int
		wantErrSub   string
	}{
		{
			name:         "missing input flag",
			args:         []string{"email", "send"},
			wantExitCode: ExitUsage,
			wantErrSub:   "missing --input",
		},
		{
			name:         "empty stdin",
			args:         []string{"email", "send", "--input", "-"},
			stdin:        "",
			wantExitCode: ExitUsage,
			wantErrSub:   "input JSON is empty",
		},
		{
			name:         "malformed stdin json",
			args:         []string{"email", "send", "--input", "-"},
			stdin:        "{",
			wantExitCode: ExitUsage,
			wantErrSub:   "invalid JSON input",
		},
	}

	for _, tt := range failureTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(bytes.NewBufferString(tt.stdin), envMap(map[string]string{
				"AGENTID_BASE_URL": "https://api.agent-id.dev",
				"AGENTID_AGNT_KEY": "agnt_test",
			}), nil)

			exitCode, stdout, stderr := runApp(t, app, tt.args)
			if exitCode != tt.wantExitCode {
				t.Fatalf("exitCode = %d, want %d", exitCode, tt.wantExitCode)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, tt.wantErrSub) {
				t.Fatalf("stderr = %q, want substring %q", stderr, tt.wantErrSub)
			}
		})
	}
}

func newTestApp(stdin io.Reader, getenv func(string) string, httpClient *http.Client) *App {
	return New(stdin, &bytes.Buffer{}, &bytes.Buffer{}, getenv, httpClient)
}

func runApp(t *testing.T, app *App, args []string) (int, string, string) {
	t.Helper()

	stdout := app.stdout.(*bytes.Buffer)
	stderr := app.stderr.(*bytes.Buffer)
	exitCode := app.Run(context.Background(), args)
	return exitCode, stdout.String(), stderr.String()
}

func envMap(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func assertJSONBody(t *testing.T, body io.Reader, want string) {
	t.Helper()

	gotBytes, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	assertPrettyJSON(t, string(gotBytes), want)
}

func assertPrettyJSON(t *testing.T, got string, want string) {
	t.Helper()

	var gotValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("got is not valid JSON: %v\n%s", err, got)
	}

	var wantValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("want is not valid JSON: %v\n%s", err, want)
	}

	gotCanonical, err := json.MarshalIndent(gotValue, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent(got) error = %v", err)
	}
	wantCanonical, err := json.MarshalIndent(wantValue, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent(want) error = %v", err)
	}

	if strings.TrimSpace(string(gotCanonical)) != strings.TrimSpace(string(wantCanonical)) {
		t.Fatalf("json mismatch\nwant:\n%s\n\ngot:\n%s", string(wantCanonical), string(gotCanonical))
	}
}

func writeTempFile(t *testing.T, contents string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "input.json")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
