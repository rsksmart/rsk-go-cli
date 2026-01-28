// Package bridge provides Rootstock blockchain integration
package bridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client handles JSON-RPC communication with Rootstock nodes
type Client struct {
	rpcURL string
	client *http.Client
}

// NewClient creates a new RPC client
func NewClient(rpcURL string) *Client {
	return &Client{
		rpcURL: rpcURL,
		client: &http.Client{},
	}
}

// JSONRPCRequest represents a JSON-RPC request
type JSONRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC response
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
	ID      int             `json:"id"`
}

// JSONRPCError represents a JSON-RPC error
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Call makes a JSON-RPC call
func (c *Client) Call(method string, params []interface{}) (json.RawMessage, error) {
	request := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(c.rpcURL, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("RPC request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response JSONRPCResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s", response.Error.Code, response.Error.Message)
	}

	return response.Result, nil
}

// GetBlockNumber retrieves the current block number
func (c *Client) GetBlockNumber() (uint64, error) {
	result, err := c.Call("eth_blockNumber", []interface{}{})
	if err != nil {
		return 0, err
	}

	var blockNumHex string
	if err := json.Unmarshal(result, &blockNumHex); err != nil {
		return 0, err
	}

	var blockNum uint64
	_, err = fmt.Sscanf(blockNumHex, "0x%x", &blockNum)
	return blockNum, err
}

// SendTransaction sends a raw signed transaction
func (c *Client) SendTransaction(signedTxHex string) (string, error) {
	result, err := c.Call("eth_sendRawTransaction", []interface{}{signedTxHex})
	if err != nil {
		return "", err
	}

	var txHash string
	if err := json.Unmarshal(result, &txHash); err != nil {
		return "", err
	}

	return txHash, nil
}

// GetTransactionReceipt retrieves a transaction receipt
func (c *Client) GetTransactionReceipt(txHash string) (map[string]interface{}, error) {
	result, err := c.Call("eth_getTransactionReceipt", []interface{}{txHash})
	if err != nil {
		return nil, err
	}

	var receipt map[string]interface{}
	if err := json.Unmarshal(result, &receipt); err != nil {
		return nil, err
	}

	return receipt, nil
}
