package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/agent-id/agentid-cli/internal/version"
)

type Client struct {
	baseURL    string
	agntKey    string
	httpClient *http.Client
}

func New(baseURL string, agntKey string, timeout time.Duration, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	} else if httpClient.Timeout == 0 {
		httpClient.Timeout = timeout
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		agntKey:    agntKey,
		httpClient: httpClient,
	}
}

func (c *Client) WhoAmI(ctx context.Context) (AgentResponse, error) {
	var response AgentResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/agents/me", nil, nil, &response)
	return response, err
}

func (c *Client) ListInbox(ctx context.Context, limit int, cursor string, direction string) (EmailInboxListResponse, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if direction != "" {
		query.Set("direction", direction)
	}

	var response EmailInboxListResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/email/inbox", query, nil, &response)
	return response, err
}

func (c *Client) GetEmailMessage(ctx context.Context, messageID string) (EmailMessageResponse, error) {
	var response EmailMessageResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/email/messages/"+url.PathEscape(messageID), nil, nil, &response)
	return response, err
}

func (c *Client) SendEmail(ctx context.Context, request SendEmailRequest) (EmailSendResponse, error) {
	var response EmailSendResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/email/send", nil, request, &response)
	return response, err
}

func (c *Client) ReplyEmail(ctx context.Context, messageID string, request ReplyEmailRequest) (EmailSendResponse, error) {
	var response EmailSendResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/email/reply/"+url.PathEscape(messageID), nil, request, &response)
	return response, err
}

func (c *Client) GetPhoneNumber(ctx context.Context) (*PhoneNumberResponse, error) {
	var response *PhoneNumberResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/sms/number", nil, nil, &response)
	return response, err
}

func (c *Client) ListSMS(ctx context.Context, limit int, offset int, direction string) ([]SmsMessageResponse, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if offset > 0 {
		query.Set("offset", fmt.Sprintf("%d", offset))
	}
	if direction != "" {
		query.Set("direction", direction)
	}

	var response []SmsMessageResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/sms/messages", query, nil, &response)
	return response, err
}

func (c *Client) WaitForCode(ctx context.Context, request WaitForCodeRequest) (VerificationCodeResponse, error) {
	var response VerificationCodeResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/sms/wait-for-code", nil, request, &response)
	return response, err
}

func (c *Client) WalletBalance(ctx context.Context) (WalletBalanceResponse, error) {
	var response WalletBalanceResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/wallet/balance", nil, nil, &response)
	return response, err
}

func (c *Client) WalletAddress(ctx context.Context) (WalletAddressResponse, error) {
	var response WalletAddressResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/wallet/address", nil, nil, &response)
	return response, err
}

func (c *Client) WalletPolicy(ctx context.Context) (SpendPolicyResponse, error) {
	var response SpendPolicyResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/wallet/policy", nil, nil, &response)
	return response, err
}

func (c *Client) WalletIntents(ctx context.Context, limit int, cursor string) (TransferIntentListResponse, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}

	var response TransferIntentListResponse
	err := c.doJSON(ctx, http.MethodGet, "/v1/wallet/intents", query, nil, &response)
	return response, err
}

func (c *Client) WalletSend(ctx context.Context, request TransferIntentCreateRequest) (TransferIntentOut, error) {
	var response TransferIntentOut
	err := c.doJSON(ctx, http.MethodPost, "/v1/wallet/send", nil, request, &response)
	return response, err
}

func (c *Client) doJSON(ctx context.Context, method string, path string, query url.Values, requestBody any, responseBody any) error {
	endpoint := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var body io.Reader
	if requestBody != nil {
		payload, err := json.Marshal(requestBody)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.agntKey)
	req.Header.Set("User-Agent", version.UserAgent())
	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return classifyRequestError(err, method+" "+path)
	}
	defer res.Body.Close()

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return classifyResponseError(res.StatusCode, payload, method+" "+path)
	}

	if responseBody == nil || len(payload) == 0 {
		return nil
	}

	return json.Unmarshal(payload, responseBody)
}
