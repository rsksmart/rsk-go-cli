package bridge

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:4444")
	assert.NotNil(t, client)
	assert.Equal(t, "http://localhost:4444", client.rpcURL)
}

func TestJSONRPCRequest(t *testing.T) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      1,
	}

	assert.Equal(t, "2.0", req.JSONRPC)
	assert.Equal(t, "eth_blockNumber", req.Method)
	assert.Equal(t, 1, req.ID)
}

func TestVotingContractCreation(t *testing.T) {
	vc := NewVotingContract("http://localhost:4444", "0x1234567890")
	assert.NotNil(t, vc)
	assert.Equal(t, "0x1234567890", vc.contractAddress)
	assert.NotNil(t, vc.client)
}
