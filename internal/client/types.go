package client

type AgentResponse struct {
	AGNTKeyHash *string         `json:"agnt_key_hash"`
	CreatedAt   *string         `json:"created_at"`
	EmailInbox  *EmailInboxOut  `json:"email_inbox"`
	ID          string          `json:"id"`
	IsActive    bool            `json:"is_active"`
	Label       *string         `json:"label"`
	PhoneNumber *PhoneNumberOut `json:"phone_number"`
	Wallet      *WalletOut      `json:"wallet"`
}

type EmailInboxOut struct {
	Address   string `json:"address"`
	CreatedAt string `json:"created_at"`
	ID        string `json:"id"`
}

type PhoneNumberOut struct {
	CountryISO2 *string `json:"country_iso2"`
	CreatedAt   string  `json:"created_at"`
	ID          string  `json:"id"`
	Number      string  `json:"number"`
}

type WalletOut struct {
	Address     string          `json:"address"`
	Chain       string          `json:"chain"`
	CreatedAt   string          `json:"created_at"`
	Custody     string          `json:"custody"`
	Delegated   bool            `json:"delegated"`
	ID          string          `json:"id"`
	Provider    string          `json:"provider"`
	SpendPolicy *SpendPolicyOut `json:"spend_policy"`
	Status      string          `json:"status"`
}

type SpendPolicyOut struct {
	AllowlistedAddresses []string `json:"allowlisted_addresses"`
	Asset                string   `json:"asset"`
	Chain                string   `json:"chain"`
	Decimals             int      `json:"decimals"`
	ID                   string   `json:"id"`
	MaxDailyAtomic       *string  `json:"max_daily_atomic"`
	MaxPerTxAtomic       *string  `json:"max_per_tx_atomic"`
	TokenAddress         *string  `json:"token_address"`
}

type EmailInboxListResponse struct {
	Items      []EmailMessageResponse `json:"items"`
	NextCursor *string                `json:"next_cursor"`
}

type EmailMessageResponse struct {
	Attachments       []map[string]any `json:"attachments"`
	BCC               []string         `json:"bcc"`
	CC                []string         `json:"cc"`
	CreatedAt         string           `json:"created_at"`
	Direction         string           `json:"direction"`
	From              *string          `json:"from"`
	Headers           map[string]any   `json:"headers"`
	HTML              *string          `json:"html"`
	ID                string           `json:"id"`
	InternetMessageID *string          `json:"internet_message_id"`
	ParsedData        map[string]any   `json:"parsed_data"`
	ProviderMessageID *string          `json:"provider_message_id"`
	ReceivedAt        *string          `json:"received_at"`
	ReplyTo           []string         `json:"reply_to"`
	SentAt            *string          `json:"sent_at"`
	Status            string           `json:"status"`
	Subject           *string          `json:"subject"`
	Text              *string          `json:"text"`
	To                []string         `json:"to"`
}

type SendEmailRequest struct {
	BCC      []string          `json:"bcc,omitempty"`
	BodyText string            `json:"body_text"`
	Category string            `json:"category,omitempty"`
	CC       []string          `json:"cc,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	ReplyTo  []string          `json:"reply_to,omitempty"`
	Subject  string            `json:"subject"`
	To       []string          `json:"to"`
}

type EmailSendResponse struct {
	Data   EmailMessageResponse `json:"data"`
	Status string               `json:"status"`
}

type ReplyEmailRequest struct {
	BodyText string `json:"body_text"`
}

type PhoneNumberResponse struct {
	CountryISO2 *string `json:"country_iso2"`
	Number      string  `json:"number"`
	Provider    string  `json:"provider"`
}

type SmsMessageResponse struct {
	CreatedAt  string         `json:"created_at"`
	Direction  string         `json:"direction"`
	FromNumber string         `json:"from_number"`
	MessageID  string         `json:"message_id"`
	RawPayload map[string]any `json:"raw_payload"`
	ToNumber   string         `json:"to_number"`
}

type WaitForCodeRequest struct {
	RequestID   *string `json:"request_id,omitempty"`
	ServiceName string  `json:"service_name,omitempty"`
	Timeout     int     `json:"timeout,omitempty"`
}

type VerificationCodeResponse struct {
	Code       *string `json:"code"`
	FromNumber string  `json:"from_number"`
	RawMessage string  `json:"raw_message"`
	ReceivedAt string  `json:"received_at"`
	RequestID  *string `json:"request_id"`
}

type WalletBalanceResponse struct {
	Address  string               `json:"address"`
	Assets   []WalletAssetBalance `json:"assets"`
	Chain    string               `json:"chain"`
	WalletID string               `json:"wallet_id"`
}

type WalletAddressResponse struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
}

type SpendPolicyResponse struct {
	AllowlistedAddresses []string `json:"allowlisted_addresses"`
	Asset                string   `json:"asset"`
	Chain                string   `json:"chain"`
	Decimals             int      `json:"decimals"`
	MaxDailyAtomic       *string  `json:"max_daily_atomic"`
	MaxPerTxAtomic       *string  `json:"max_per_tx_atomic"`
	TokenAddress         *string  `json:"token_address"`
}

type WalletAssetBalance struct {
	AmountAtomic    string  `json:"amount_atomic"`
	Asset           string  `json:"asset"`
	Chain           string  `json:"chain"`
	Decimals        int     `json:"decimals"`
	FormattedAmount string  `json:"formatted_amount"`
	Symbol          string  `json:"symbol"`
	TokenAddress    *string `json:"token_address"`
}

type TransferIntentCreateRequest struct {
	AmountAtomic   string  `json:"amount_atomic"`
	Asset          string  `json:"asset,omitempty"`
	Chain          string  `json:"chain,omitempty"`
	IdempotencyKey *string `json:"idempotency_key,omitempty"`
	To             string  `json:"to"`
}

type TransferIntentOut struct {
	AmountAtomic     string  `json:"amount_atomic"`
	Asset            string  `json:"asset"`
	Chain            string  `json:"chain"`
	ConfirmedAt      *string `json:"confirmed_at"`
	CreatedAt        string  `json:"created_at"`
	FailureReason    *string `json:"failure_reason"`
	ID               string  `json:"id"`
	RecipientAddress string  `json:"recipient_address"`
	Status           string  `json:"status"`
	TokenAddress     *string `json:"token_address"`
	TxHash           *string `json:"tx_hash"`
	UpdatedAt        string  `json:"updated_at"`
}

type TransferIntentListResponse struct {
	Items      []TransferIntentOut `json:"items"`
	NextCursor *string             `json:"next_cursor"`
}
