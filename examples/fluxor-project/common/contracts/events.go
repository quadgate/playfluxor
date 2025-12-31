package contracts

// Contracts are shared message types for EventBus payloads.
// Keep these stable to avoid coupling services too tightly.

type LogEvent struct {
	Service string `json:"service"`
	Message string `json:"message"`
}

// EventBus addresses shared by services.
const (
	AddressLogs              = "logs"
	AddressPaymentsAuthorize = "payments.authorize"
	AddressFloxProcess       = "flox.process"
)

// PaymentAuthorizeRequest is sent by api-gateway to payment-service.
type PaymentAuthorizeRequest struct {
	PaymentID string `json:"paymentId"`
	UserID    string `json:"userId"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

// PaymentAuthorizeReply is returned by payment-service.
type PaymentAuthorizeReply struct {
	OK     bool   `json:"ok"`
	AuthID string `json:"authId,omitempty"`
	Error  string `json:"error,omitempty"`
}

// FloxProcessRequest is sent to flox-service for processing.
type FloxProcessRequest struct {
	RequestID string                 `json:"requestId"`
	Data      map[string]interface{} `json:"data"`
}

// FloxProcessReply is returned by flox-service.
type FloxProcessReply struct {
	OK        bool   `json:"ok"`
	RequestID string `json:"requestId,omitempty"`
	Result    string `json:"result,omitempty"`
	Error     string `json:"error,omitempty"`
}
