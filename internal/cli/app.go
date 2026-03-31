package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/agent-id/agentid-cli/internal/client"
	"github.com/agent-id/agentid-cli/internal/config"
	"github.com/agent-id/agentid-cli/internal/output"
	"github.com/agent-id/agentid-cli/internal/version"
)

const (
	ExitSuccess    = 0
	ExitUnexpected = 1
	ExitUsage      = 2
	ExitConfig     = 3
	ExitAuth       = 4
	ExitValidation = 5
	ExitTimeout    = 6
	ExitNetwork    = 7
	ExitAPI        = 8
)

type App struct {
	stdin      io.Reader
	stdout     io.Writer
	stderr     io.Writer
	getenv     func(string) string
	httpClient *http.Client
}

type structuredError struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Category   string `json:"category"`
	Detail     any    `json:"detail,omitempty"`
	Message    string `json:"message"`
	Operation  string `json:"operation,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
}

type usageError struct {
	Message string
}

func (e usageError) Error() string {
	return e.Message
}

func New(stdin io.Reader, stdout io.Writer, stderr io.Writer, getenv func(string) string, httpClient *http.Client) *App {
	if getenv == nil {
		getenv = os.Getenv
	}

	return &App{
		stdin:      stdin,
		stdout:     stdout,
		stderr:     stderr,
		getenv:     getenv,
		httpClient: httpClient,
	}
}

func (a *App) Run(ctx context.Context, args []string) int {
	opts, rest, err := parseGlobalFlags(args)
	if err != nil {
		a.writeLocalError(opts.JSON, client.ErrorCategoryConfig, err.Error(), nil, "", 0)
		a.printRootHelp()
		return ExitUsage
	}

	if len(rest) == 0 {
		a.printRootHelp()
		return ExitUsage
	}

	switch rest[0] {
	case "help":
		a.printRootHelp()
		return ExitSuccess
	case "version":
		_ = output.WriteLine(a.stdout, version.String())
		return ExitSuccess
	}

	cfg, err := config.Resolve(opts, a.getenv)
	if err != nil {
		a.writeLocalError(opts.JSON, client.ErrorCategoryConfig, err.Error(), nil, "", 0)
		return ExitConfig
	}

	api := client.New(cfg.BaseURL, cfg.AGNTKey, cfg.Timeout, a.httpClient)

	if err := a.dispatch(ctx, api, cfg.JSON, rest); err != nil {
		return a.writeError(cfg.JSON, err)
	}

	return ExitSuccess
}

func parseGlobalFlags(args []string) (config.GlobalOptions, []string, error) {
	fs := flag.NewFlagSet("agentid", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var opts config.GlobalOptions
	fs.BoolVar(&opts.JSON, "json", false, "write machine-readable JSON")
	fs.StringVar(&opts.BaseURL, "base-url", "", "override AgentID API base URL")
	fs.StringVar(&opts.AGNTKey, "agnt-key", "", "override AGNT key")
	fs.StringVar(&opts.Timeout, "timeout", "", "override request timeout")

	if err := fs.Parse(args); err != nil {
		return opts, nil, err
	}

	return opts, fs.Args(), nil
}

func (a *App) dispatch(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	switch args[0] {
	case "agent":
		return a.runAgent(ctx, api, jsonMode, args[1:])
	case "email":
		return a.runEmail(ctx, api, jsonMode, args[1:])
	case "sms":
		return a.runSMS(ctx, api, jsonMode, args[1:])
	case "wallet":
		return a.runWallet(ctx, api, jsonMode, args[1:])
	default:
		return usageError{Message: fmt.Sprintf("unknown command %q", args[0])}
	}
}

func (a *App) runAgent(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) != 1 || args[0] != "whoami" {
		return usageError{Message: "usage: agentid agent whoami"}
	}

	response, err := api.WhoAmI(ctx)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "Agent %s", response.ID)
	_ = output.WriteLine(a.stdout, "active: %t", response.IsActive)
	if response.Label != nil && *response.Label != "" {
		_ = output.WriteLine(a.stdout, "label: %s", *response.Label)
	}
	if response.EmailInbox != nil {
		_ = output.WriteLine(a.stdout, "email inbox: %s", response.EmailInbox.Address)
	}
	if response.PhoneNumber != nil {
		_ = output.WriteLine(a.stdout, "phone number: %s", response.PhoneNumber.Number)
	}
	if response.Wallet != nil {
		_ = output.WriteLine(a.stdout, "wallet: %s (%s)", response.Wallet.Address, response.Wallet.Chain)
	}

	return nil
}

func (a *App) runEmail(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) == 0 {
		return usageError{Message: "usage: agentid email <inbox|message|send> ..."}
	}

	switch args[0] {
	case "inbox":
		return a.runEmailInbox(ctx, api, jsonMode, args[1:])
	case "message":
		return a.runEmailMessage(ctx, api, jsonMode, args[1:])
	case "reply":
		return a.runEmailReply(ctx, api, jsonMode, args[1:])
	case "send":
		return a.runEmailSend(ctx, api, jsonMode, args[1:])
	default:
		return usageError{Message: fmt.Sprintf("unknown email command %q", args[0])}
	}
}

func (a *App) runEmailInbox(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) == 0 || args[0] != "list" {
		return usageError{Message: "usage: agentid email inbox list [--limit N] [--cursor CURSOR] [--direction DIR]"}
	}

	fs := flag.NewFlagSet("email inbox list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("limit", 20, "")
	cursor := fs.String("cursor", "", "")
	direction := fs.String("direction", "", "")
	if err := fs.Parse(args[1:]); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.ListInbox(ctx, *limit, *cursor, *direction)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "messages: %d", len(response.Items))
	for _, item := range response.Items {
		subject := valueOr(item.Subject, "(no subject)")
		from := valueOr(item.From, "(unknown sender)")
		_ = output.WriteLine(a.stdout, "- %s [%s] from=%s subject=%s", item.ID, item.Status, from, subject)
	}
	if response.NextCursor != nil && *response.NextCursor != "" {
		_ = output.WriteLine(a.stdout, "next_cursor: %s", *response.NextCursor)
	}

	return nil
}

func (a *App) runEmailMessage(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) != 2 || args[0] != "get" {
		return usageError{Message: "usage: agentid email message get <message-id>"}
	}

	response, err := api.GetEmailMessage(ctx, args[1])
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "id: %s", response.ID)
	_ = output.WriteLine(a.stdout, "status: %s", response.Status)
	_ = output.WriteLine(a.stdout, "direction: %s", response.Direction)
	_ = output.WriteLine(a.stdout, "from: %s", valueOr(response.From, ""))
	_ = output.WriteLine(a.stdout, "to: %s", strings.Join(response.To, ", "))
	_ = output.WriteLine(a.stdout, "subject: %s", valueOr(response.Subject, ""))
	if response.Text != nil && *response.Text != "" {
		_ = output.WriteLine(a.stdout, "")
		_ = output.WriteLine(a.stdout, "%s", *response.Text)
	}

	return nil
}

func (a *App) runEmailSend(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	fs := flag.NewFlagSet("email send", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "", "")
	if err := fs.Parse(args); err != nil {
		return usageError{Message: err.Error()}
	}

	var request client.SendEmailRequest
	if err := readInputJSON(*input, a.stdin, &request); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.SendEmail(ctx, request)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "status: %s", response.Status)
	_ = output.WriteLine(a.stdout, "message_id: %s", response.Data.ID)
	_ = output.WriteLine(a.stdout, "subject: %s", valueOr(response.Data.Subject, request.Subject))
	return nil
}

func (a *App) runEmailReply(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) == 0 {
		return usageError{Message: "usage: agentid email reply <message-id> --input <path|->"}
	}

	messageID := args[0]
	fs := flag.NewFlagSet("email reply", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "", "")
	if err := fs.Parse(args[1:]); err != nil {
		return usageError{Message: err.Error()}
	}
	if fs.NArg() != 0 {
		return usageError{Message: "usage: agentid email reply <message-id> --input <path|->"}
	}

	var request client.ReplyEmailRequest
	if err := readInputJSON(*input, a.stdin, &request); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.ReplyEmail(ctx, messageID, request)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "status: %s", response.Status)
	_ = output.WriteLine(a.stdout, "message_id: %s", response.Data.ID)
	_ = output.WriteLine(a.stdout, "reply_to_message: %s", messageID)
	return nil
}

func (a *App) runSMS(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) == 0 {
		return usageError{Message: "usage: agentid sms <number|messages|wait-for-code> ..."}
	}

	switch args[0] {
	case "number":
		if len(args) != 1 {
			return usageError{Message: "usage: agentid sms number"}
		}
		response, err := api.GetPhoneNumber(ctx)
		if err != nil {
			return err
		}
		if jsonMode {
			return output.WriteJSON(a.stdout, response)
		}
		if response == nil {
			return output.WriteLine(a.stdout, "No phone number is assigned.")
		}
		_ = output.WriteLine(a.stdout, "number: %s", response.Number)
		_ = output.WriteLine(a.stdout, "provider: %s", response.Provider)
		if response.CountryISO2 != nil && *response.CountryISO2 != "" {
			_ = output.WriteLine(a.stdout, "country: %s", *response.CountryISO2)
		}
		return nil
	case "messages":
		return a.runSMSMessages(ctx, api, jsonMode, args[1:])
	case "wait-for-code":
		return a.runSMSWaitForCode(ctx, api, jsonMode, args[1:])
	default:
		return usageError{Message: fmt.Sprintf("unknown sms command %q", args[0])}
	}
}

func (a *App) runSMSMessages(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	fs := flag.NewFlagSet("sms messages", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("limit", 20, "")
	offset := fs.Int("offset", 0, "")
	direction := fs.String("direction", "", "")
	if err := fs.Parse(args); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.ListSMS(ctx, *limit, *offset, *direction)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "messages: %d", len(response))
	for _, item := range response {
		_ = output.WriteLine(a.stdout, "- %s [%s] %s -> %s", item.MessageID, item.Direction, item.FromNumber, item.ToNumber)
	}
	return nil
}

func (a *App) runSMSWaitForCode(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	fs := flag.NewFlagSet("sms wait-for-code", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "", "")
	if err := fs.Parse(args); err != nil {
		return usageError{Message: err.Error()}
	}

	var request client.WaitForCodeRequest
	if err := readInputJSON(*input, a.stdin, &request); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.WaitForCode(ctx, request)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "code: %s", valueOr(response.Code, ""))
	_ = output.WriteLine(a.stdout, "from: %s", response.FromNumber)
	_ = output.WriteLine(a.stdout, "received_at: %s", response.ReceivedAt)
	return nil
}

func (a *App) runWallet(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) == 0 {
		return usageError{Message: "usage: agentid wallet <balance|send> ..."}
	}

	switch args[0] {
	case "address":
		if len(args) != 1 {
			return usageError{Message: "usage: agentid wallet address"}
		}
		response, err := api.WalletAddress(ctx)
		if err != nil {
			return err
		}
		if jsonMode {
			return output.WriteJSON(a.stdout, response)
		}
		_ = output.WriteLine(a.stdout, "address: %s", response.Address)
		_ = output.WriteLine(a.stdout, "chain: %s", response.Chain)
		return nil
	case "balance":
		if len(args) != 1 {
			return usageError{Message: "usage: agentid wallet balance"}
		}
		response, err := api.WalletBalance(ctx)
		if err != nil {
			return err
		}
		if jsonMode {
			return output.WriteJSON(a.stdout, response)
		}
		_ = output.WriteLine(a.stdout, "wallet: %s", response.Address)
		_ = output.WriteLine(a.stdout, "chain: %s", response.Chain)
		for _, asset := range response.Assets {
			_ = output.WriteLine(a.stdout, "- %s %s (%s atomic)", asset.FormattedAmount, asset.Symbol, asset.AmountAtomic)
		}
		return nil
	case "policy":
		if len(args) != 1 {
			return usageError{Message: "usage: agentid wallet policy"}
		}
		response, err := api.WalletPolicy(ctx)
		if err != nil {
			return err
		}
		if jsonMode {
			return output.WriteJSON(a.stdout, response)
		}
		_ = output.WriteLine(a.stdout, "asset: %s", response.Asset)
		_ = output.WriteLine(a.stdout, "chain: %s", response.Chain)
		_ = output.WriteLine(a.stdout, "decimals: %d", response.Decimals)
		if response.MaxPerTxAtomic != nil {
			_ = output.WriteLine(a.stdout, "max_per_tx_atomic: %s", *response.MaxPerTxAtomic)
		}
		if response.MaxDailyAtomic != nil {
			_ = output.WriteLine(a.stdout, "max_daily_atomic: %s", *response.MaxDailyAtomic)
		}
		if len(response.AllowlistedAddresses) > 0 {
			_ = output.WriteLine(a.stdout, "allowlisted_addresses: %s", strings.Join(response.AllowlistedAddresses, ", "))
		}
		return nil
	case "intents":
		return a.runWalletIntents(ctx, api, jsonMode, args[1:])
	case "send":
		return a.runWalletSend(ctx, api, jsonMode, args[1:])
	default:
		return usageError{Message: fmt.Sprintf("unknown wallet command %q", args[0])}
	}
}

func (a *App) runWalletSend(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	fs := flag.NewFlagSet("wallet send", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "", "")
	if err := fs.Parse(args); err != nil {
		return usageError{Message: err.Error()}
	}

	var request client.TransferIntentCreateRequest
	if err := readInputJSON(*input, a.stdin, &request); err != nil {
		return usageError{Message: err.Error()}
	}

	response, err := api.WalletSend(ctx, request)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "intent_id: %s", response.ID)
	_ = output.WriteLine(a.stdout, "status: %s", response.Status)
	_ = output.WriteLine(a.stdout, "recipient: %s", response.RecipientAddress)
	_ = output.WriteLine(a.stdout, "amount_atomic: %s %s", response.AmountAtomic, response.Asset)
	return nil
}

func (a *App) runWalletIntents(ctx context.Context, api *client.Client, jsonMode bool, args []string) error {
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}

	fs := flag.NewFlagSet("wallet intents", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("limit", 20, "")
	cursor := fs.String("cursor", "", "")
	if err := fs.Parse(args); err != nil {
		return usageError{Message: err.Error()}
	}
	if fs.NArg() != 0 {
		return usageError{Message: "usage: agentid wallet intents [list] [--limit N] [--cursor CURSOR]"}
	}

	response, err := api.WalletIntents(ctx, *limit, *cursor)
	if err != nil {
		return err
	}

	if jsonMode {
		return output.WriteJSON(a.stdout, response)
	}

	_ = output.WriteLine(a.stdout, "intents: %d", len(response.Items))
	for _, item := range response.Items {
		_ = output.WriteLine(a.stdout, "- %s [%s] %s %s -> %s", item.ID, item.Status, item.AmountAtomic, item.Asset, item.RecipientAddress)
	}
	if response.NextCursor != nil && *response.NextCursor != "" {
		_ = output.WriteLine(a.stdout, "next_cursor: %s", *response.NextCursor)
	}
	return nil
}

func readInputJSON(path string, stdin io.Reader, destination any) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("missing --input; use --input - to read JSON from stdin")
	}

	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}

	if len(strings.TrimSpace(string(raw))) == 0 {
		return errors.New("input JSON is empty")
	}

	if err := json.Unmarshal(raw, destination); err != nil {
		return fmt.Errorf("invalid JSON input: %w", err)
	}

	return nil
}

func (a *App) writeError(jsonMode bool, err error) int {
	var usage usageError
	if errors.As(err, &usage) {
		a.writeLocalError(jsonMode, client.ErrorCategoryConfig, usage.Message, nil, "", 0)
		return ExitUsage
	}

	var apiErr *client.Error
	if errors.As(err, &apiErr) {
		a.writeLocalError(jsonMode, apiErr.Category, apiErr.Message, apiErr.Detail, apiErr.Operation, apiErr.StatusCode)
		switch apiErr.Category {
		case client.ErrorCategoryAuth:
			return ExitAuth
		case client.ErrorCategoryAPIValidation:
			return ExitValidation
		case client.ErrorCategoryTimeout:
			return ExitTimeout
		case client.ErrorCategoryNetwork:
			return ExitNetwork
		default:
			return ExitAPI
		}
	}

	a.writeLocalError(jsonMode, client.ErrorCategoryAPI, err.Error(), nil, "", 0)
	return ExitUnexpected
}

func (a *App) writeLocalError(jsonMode bool, category string, message string, detail any, operation string, statusCode int) {
	payload := structuredError{
		Error: errorPayload{
			Category:   category,
			Detail:     detail,
			Message:    message,
			Operation:  operation,
			StatusCode: statusCode,
		},
	}

	if jsonMode {
		_ = output.WriteJSON(a.stderr, payload)
		return
	}

	_ = output.WriteLine(a.stderr, "Error [%s]: %s", category, message)
	if detailText := detailAsText(detail); detailText != "" {
		_ = output.WriteLine(a.stderr, "detail: %s", detailText)
	}
}

func (a *App) printRootHelp() {
	lines := []string{
		"Usage:",
		"  agentid [--json] [--base-url URL] [--agnt-key KEY] [--timeout DURATION] <command>",
		"",
		"Commands:",
		"  agent whoami",
		"  email inbox list",
		"  email message get <message-id>",
		"  email reply <message-id> --input <path|->",
		"  email send --input <path|->",
		"  sms number",
		"  sms messages [--limit N] [--offset N]",
		"  sms wait-for-code --input <path|->",
		"  wallet address",
		"  wallet balance",
		"  wallet policy",
		"  wallet intents [list] [--limit N] [--cursor CURSOR]",
		"  wallet send --input <path|->",
		"  version",
	}
	for _, line := range lines {
		_ = output.WriteLine(a.stderr, "%s", line)
	}
}

func detailAsText(detail any) string {
	switch typed := detail.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		body, err := json.Marshal(typed)
		if err != nil {
			return ""
		}
		return string(body)
	}
}

func valueOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}
