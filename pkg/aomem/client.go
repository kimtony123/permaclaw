package aomem

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/kimtony123/goao"
	"github.com/kimtony123/goao/schema"
	"github.com/kimtony123/goao/signer"
)

// AOClienter is the interface for AO client operations.
type AOClienter interface {
	SendMessage(ctx context.Context, target, action, data string) (*MessageResult, error)
	GetSignerAddress() string
	GetCompute(processID, fieldPath string) ([]byte, error)
	GetComputeString(processID, fieldPath string) (string, error)
	SpawnProcess(module string, data []byte, tags []schema.Tag) (string, error)
	GetResult(messageID, processID string) (*schema.ResponseCu, error)
	GetResultWithRetry(messageID, processID string, maxRetries int, retryDelay time.Duration) (*schema.ResponseCu, error)
	WaitForResult(messageID, processID string, timeout, pollInterval time.Duration) (*schema.ResponseCu, error)
	ListResults(opts *schema.ListResultsOptions) ([]*schema.Result, error)
	Assign(processID, messageID string, exclude []string, baseLayer bool) (string, error)
	Monitor(processID string) (string, error)
	DecryptResponse(encryptedData, encryptedKey, nonce string, rsaPrivKey interface{}) ([]byte, error)
	GetMUURL() string
	GetCUURL() string
}

// AOClient handles communication with the AO network.
type AOClient struct {
	client *goao.Client
}

// NewAOClient creates a new AO client with the given signer and node URLs.
func NewAOClient(s signer.Signer, muURL, cuURL string) *AOClient {
	opts := []goao.Option{
		goao.WithSigner(s),
	}
	if muURL != "" {
		opts = append(opts, goao.WithMU(muURL))
	}
	if cuURL != "" {
		opts = append(opts, goao.WithCU(cuURL))
	}
	return &AOClient{
		client: goao.NewClient(opts...),
	}
}

// Ensure AOClient implements AOClienter
var _ AOClienter = (*AOClient)(nil)

// MessageResult holds the response after processing a message.
type MessageResult struct {
	MessageID string `json:"message_id"`
	Output    string `json:"output"`
}

// SendMessage sends a signed message to an AO process and waits for the result.
func (c *AOClient) SendMessage(ctx context.Context, target, action, data string) (*MessageResult, error) {
	tags := []schema.Tag{
		{Name: "Action", Value: action},
	}

	messageID, err := c.client.SendMessage(target, []byte(data), tags, nil)
	if err != nil {
		return nil, fmt.Errorf("send message: %w", err)
	}

	const maxAttempts = 10
	const baseDelay = 1 * time.Second
	for attempt := 0; attempt < maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		result, err := c.client.GetResult(messageID, target)
		if err == nil {
			outputStr := ""
			if result.Output != nil {
				switch v := result.Output.(type) {
				case string:
					outputStr = v
				case []byte:
					outputStr = string(v)
				default:
					b, _ := json.Marshal(v)
					outputStr = string(b)
				}
			}
			return &MessageResult{
				MessageID: messageID,
				Output:    outputStr,
			}, nil
		}

		if attempt < maxAttempts-1 {
			time.Sleep(baseDelay * time.Duration(attempt+1))
			continue
		}
		return nil, fmt.Errorf("fetch result from CU: %w", err)
	}
	return nil, fmt.Errorf("timeout waiting for result")
}

// GetCompute fetches a field from an AO process via HTTP Compute Gateway.
func (c *AOClient) GetCompute(processID, fieldPath string) ([]byte, error) {
	return c.client.GetCompute(processID, fieldPath)
}

// GetComputeString fetches a field and returns it as a string.
func (c *AOClient) GetComputeString(processID, fieldPath string) (string, error) {
	return c.client.GetComputeString(processID, fieldPath)
}

// SpawnProcess spawns a new AO process using goao.
func (c *AOClient) SpawnProcess(module string, data []byte, tags []schema.Tag) (string, error) {
	return c.client.SpawnProcess(module, data, tags)
}

// GetResult fetches the result of a message evaluation from the CU.
func (c *AOClient) GetResult(messageID, processID string) (*schema.ResponseCu, error) {
	return c.client.GetResult(messageID, processID)
}

// GetResultWithRetry fetches a result with automatic retries.
func (c *AOClient) GetResultWithRetry(messageID, processID string, maxRetries int, retryDelay time.Duration) (*schema.ResponseCu, error) {
	return c.client.GetResultWithRetry(messageID, processID, maxRetries, retryDelay)
}

// WaitForResult polls for a result until it's available or timeout is reached.
func (c *AOClient) WaitForResult(messageID, processID string, timeout, pollInterval time.Duration) (*schema.ResponseCu, error) {
	return c.client.WaitForResult(messageID, processID, timeout, pollInterval)
}

// GetSignerAddress returns the address of the configured signer.
func (c *AOClient) GetSignerAddress() string {
	if c.client.Signer != nil {
		return c.client.Signer.Address()
	}
	return ""
}

// GetMUURL returns the configured MU URL.
func (c *AOClient) GetMUURL() string {
	return c.client.MUURL
}

// GetCUURL returns the configured CU URL.
func (c *AOClient) GetCUURL() string {
	return c.client.CUURL
}

// ListResults fetches a batch of results from a process with pagination.
func (c *AOClient) ListResults(opts *schema.ListResultsOptions) ([]*schema.Result, error) {
	return c.client.ListResults(opts)
}

// Assign associates an L1 transaction with an AO process.
func (c *AOClient) Assign(processID, messageID string, exclude []string, baseLayer bool) (string, error) {
	return c.client.Assign(processID, messageID, exclude, baseLayer)
}

// Monitor initiates cron message monitoring for a process.
func (c *AOClient) Monitor(processID string) (string, error) {
	return c.client.Monitor(processID)
}

// DecryptResponse decrypts an encrypted response from an AO process.
func (c *AOClient) DecryptResponse(encryptedData, encryptedKey, nonce string, rsaPrivKey interface{}) ([]byte, error) {
	return c.client.DecryptResponse(encryptedData, encryptedKey, nonce, rsaPrivKey)
}

// URL helpers for query parameter encoding
func buildQueryParams(values map[string]string) string {
	params := url.Values{}
	for k, v := range values {
		params.Set(k, v)
	}
	return params.Encode()
}
