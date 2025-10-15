package lsp

type Message struct {
}

type Request struct {
	RPC string `json:"jsonrpc"`

	ID     int    `json:"id"` // WARN: docs say it may also be a string
	Method string `json:"method"`
	// Params
}

type Response struct {
	RPC string `json:"jsonrpc"`

	ID *int `json:"id,omitempty"`
	// Result
	// Error
}

type Notification struct {
	RPC string `json:"jsonrpc"`

	method string
	// Params
}
