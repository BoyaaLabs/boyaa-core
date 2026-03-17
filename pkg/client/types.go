package client

import "fmt"

// JSONRPCRequest represents a JSON-RPC 2.0 request.
type JSONRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response.
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error.
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (e *JSONRPCError) Error() string {
	return fmt.Sprintf("RPC error %d: %s", e.Code, e.Message)
}

// CheckError returns the RPC error if the response contains one.
func (r *JSONRPCResponse) CheckError() error {
	if r.Error != nil {
		return r.Error
	}
	return nil
}

const (
	ParseError             = -32700
	InvalidRequest         = -32600
	MethodNotFound         = -32601
	InvalidParams          = -32602
	InternalError          = -32603
	InvalidTransactionType = -32000
)

func NewJSONRPCRequest(id interface{}, method string, params ...interface{}) *JSONRPCRequest {
	return &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}
}

func NewJSONRPCResponse(id interface{}, result interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
}

func NewJSONRPCErrorResponse(id interface{}, code int, message string, data interface{}) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
}

type BatchRequest struct {
	requests []*JSONRPCRequest
	nextID   int
}

func NewBatchRequest() *BatchRequest {
	return &BatchRequest{
		requests: make([]*JSONRPCRequest, 0),
		nextID:   1,
	}
}

func (b *BatchRequest) Add(method string, params ...interface{}) *BatchRequest {
	b.requests = append(b.requests, NewJSONRPCRequest(b.nextID, method, params...))
	b.nextID++
	return b
}

func (b *BatchRequest) Requests() []*JSONRPCRequest {
	return b.requests
}

func (b *BatchRequest) Len() int {
	return len(b.requests)
}
