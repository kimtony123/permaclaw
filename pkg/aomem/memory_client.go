package aomem

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kimtony123/goao/signer"
)

// MemoryClienter is the interface for memory client operations.
type MemoryClienter interface {
	StoreMemory(ctx context.Context, content, memType string, importance float64) (string, error)
	ListMemories(ctx context.Context) ([]string, error)
	GetMemory(ctx context.Context, memID string) (*MemoryData, error)
}

// MemoryClient provides operations for a single memory process.
type MemoryClient struct {
	processID string
	client    AOClienter
}

// NewMemoryClient creates a client for a specific memory process.
func NewMemoryClient(processID string, s signer.Signer, muURL, cuURL string) *MemoryClient {
	return &MemoryClient{
		processID: processID,
		client:    NewAOClient(s, muURL, cuURL),
	}
}

// Ensure MemoryClient implements MemoryClienter
var _ MemoryClienter = (*MemoryClient)(nil)

// MemoryData represents a stored memory unit.
type MemoryData struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Type       string  `json:"type"`
	Importance float64 `json:"importance"`
	Timestamp  int64   `json:"timestamp"`
}

// StoreMemory encrypts and stores a memory in the process.
func (c *MemoryClient) StoreMemory(ctx context.Context, content, memType string, importance float64) (string, error) {
	memID := generateID()
	memory := MemoryData{
		ID:         memID,
		Content:    content,
		Type:       memType,
		Importance: importance,
		Timestamp:  time.Now().UnixMilli(),
	}
	plain, err := json.Marshal(memory)
	if err != nil {
		return "", err
	}
	salt := []byte(c.processID + memID)
	masterSecret := []byte(c.client.GetSignerAddress())
	key, err := DeriveKey(masterSecret, salt)
	if err != nil {
		return "", err
	}
	ciphertext, err := Encrypt(plain, key)
	if err != nil {
		return "", err
	}
	_, err = c.client.SendMessage(ctx, c.processID, "Store", string(ciphertext))
	if err != nil {
		return "", err
	}
	return memID, nil
}

// ListMemories returns all memory IDs stored in the process.
func (c *MemoryClient) ListMemories(ctx context.Context) ([]string, error) {
	resp, err := c.client.SendMessage(ctx, c.processID, "List", "")
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal([]byte(resp.Output), &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

// GetMemory retrieves and decrypts a memory by its ID.
func (c *MemoryClient) GetMemory(ctx context.Context, memID string) (*MemoryData, error) {
	resp, err := c.client.SendMessage(ctx, c.processID, "Get", memID)
	if err != nil {
		return nil, err
	}
	salt := []byte(c.processID + memID)
	masterSecret := []byte(c.client.GetSignerAddress())
	key, err := DeriveKey(masterSecret, salt)
	if err != nil {
		return nil, err
	}
	plain, err := Decrypt([]byte(resp.Output), key)
	if err != nil {
		return nil, err
	}
	var mem MemoryData
	if err := json.Unmarshal(plain, &mem); err != nil {
		return nil, err
	}
	return &mem, nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}
