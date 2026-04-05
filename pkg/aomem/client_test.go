package aomem

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kimtony123/goao/schema"
	"github.com/kimtony123/goao/signer"
)

func TestSendMessage(t *testing.T) {
	mu := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/submit" {
			w.WriteHeader(404)
			return
		}
		resp := map[string]string{"id": "mock-id"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer mu.Close()

	cu := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := MessageResult{MessageID: "mock-id", Output: `{"result": "ok"}`}
		json.NewEncoder(w).Encode(result)
	}))
	defer cu.Close()

	mockSigner := &mockSigner{address: "test-address"}
	client := NewAOClient(mockSigner, mu.URL, cu.URL)

	ctx := context.Background()
	result, err := client.SendMessage(ctx, "target-process", "TestAction", "test data")
	if err != nil {
		t.Fatalf("SendMessage failed: %v", err)
	}
	if result.MessageID == "" {
		t.Error("expected non-empty message ID")
	}
	if result.Output != `{"result": "ok"}` {
		t.Errorf("expected output '{\"result\": \"ok\"}', got %q", result.Output)
	}
}

type mockSigner struct {
	address string
}

func (m *mockSigner) Sign(data []byte) ([]byte, error) {
	return []byte("signature"), nil
}

func (m *mockSigner) PublicKey() []byte {
	return []byte("public-key")
}

func (m *mockSigner) Address() string {
	return m.address
}

func (m *mockSigner) Algorithm() string {
	return "rsa-pss-sha256"
}

func (m *mockSigner) Type() int {
	return 1
}

var _ signer.Signer = (*mockSigner)(nil)

type mockAOClient struct {
	sendMessageFunc func(ctx context.Context, target, action, data string) (*MessageResult, error)
}

func (m *mockAOClient) SendMessage(ctx context.Context, target, action, data string) (*MessageResult, error) {
	if m.sendMessageFunc != nil {
		return m.sendMessageFunc(ctx, target, action, data)
	}
	return nil, nil
}

func (m *mockAOClient) GetSignerAddress() string {
	return "test-address"
}

func (m *mockAOClient) GetCompute(processID, fieldPath string) ([]byte, error) {
	return nil, nil
}

func (m *mockAOClient) GetComputeString(processID, fieldPath string) (string, error) {
	return "", nil
}

func (m *mockAOClient) SpawnProcess(module string, data []byte, tags []schema.Tag) (string, error) {
	return "", nil
}

func (m *mockAOClient) GetResult(messageID, processID string) (*schema.ResponseCu, error) {
	return nil, nil
}

func (m *mockAOClient) GetResultWithRetry(messageID, processID string, maxRetries int, retryDelay time.Duration) (*schema.ResponseCu, error) {
	return nil, nil
}

func (m *mockAOClient) WaitForResult(messageID, processID string, timeout, pollInterval time.Duration) (*schema.ResponseCu, error) {
	return nil, nil
}

func (m *mockAOClient) ListResults(opts *schema.ListResultsOptions) ([]*schema.Result, error) {
	return nil, nil
}

func (m *mockAOClient) Assign(processID, messageID string, exclude []string, baseLayer bool) (string, error) {
	return "", nil
}

func (m *mockAOClient) Monitor(processID string) (string, error) {
	return "", nil
}

func (m *mockAOClient) DecryptResponse(encryptedData, encryptedKey, nonce string, rsaPrivKey interface{}) ([]byte, error) {
	return nil, nil
}

func (m *mockAOClient) GetMUURL() string {
	return ""
}

func (m *mockAOClient) GetCUURL() string {
	return ""
}

var _ AOClienter = (*mockAOClient)(nil)
