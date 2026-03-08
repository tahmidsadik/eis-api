package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"eisapi/internal/config"

	"github.com/zalando/go-keyring"
)

const keyringService = "eisapi"

// TokenStore is the interface for persisting tokens
type TokenStore interface {
	Save(contextName string, tokens *TokenPair) error
	Load(contextName string) (*TokenPair, error)
	Clear(contextName string) error
}

// NewTokenStore returns a KeyringStore if the system keyring is available,
// otherwise falls back to FileStore.
func NewTokenStore() TokenStore {
	// Probe the keyring with a test write/read/delete
	testKey := "eisapi-probe"
	if err := keyring.Set(keyringService, testKey, "test"); err == nil {
		keyring.Delete(keyringService, testKey)
		return &KeyringStore{}
	}
	return &FileStore{dir: filepath.Join(config.Dir(), "tokens")}
}

// KeyringStore uses the system keyring (macOS Keychain, Linux secret-service)
type KeyringStore struct{}

func (s *KeyringStore) Save(contextName string, tokens *TokenPair) error {
	data, err := json.Marshal(tokens)
	if err != nil {
		return fmt.Errorf("marshaling tokens: %w", err)
	}
	return keyring.Set(keyringService, contextName, string(data))
}

func (s *KeyringStore) Load(contextName string) (*TokenPair, error) {
	data, err := keyring.Get(keyringService, contextName)
	if err != nil {
		if err == keyring.ErrNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("loading tokens from keyring: %w", err)
	}

	var tokens TokenPair
	if err := json.Unmarshal([]byte(data), &tokens); err != nil {
		return nil, fmt.Errorf("parsing stored tokens: %w", err)
	}
	return &tokens, nil
}

func (s *KeyringStore) Clear(contextName string) error {
	err := keyring.Delete(keyringService, contextName)
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}

// FileStore writes tokens to ~/.eisapi/tokens/{context}.json
type FileStore struct {
	dir string
}

func (s *FileStore) Save(contextName string, tokens *TokenPair) error {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return fmt.Errorf("creating token directory: %w", err)
	}

	data, err := json.Marshal(tokens)
	if err != nil {
		return fmt.Errorf("marshaling tokens: %w", err)
	}

	path := filepath.Join(s.dir, contextName+".json")
	return os.WriteFile(path, data, 0600)
}

func (s *FileStore) Load(contextName string) (*TokenPair, error) {
	path := filepath.Join(s.dir, contextName+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading token file: %w", err)
	}

	var tokens TokenPair
	if err := json.Unmarshal(data, &tokens); err != nil {
		return nil, fmt.Errorf("parsing token file: %w", err)
	}
	return &tokens, nil
}

func (s *FileStore) Clear(contextName string) error {
	path := filepath.Join(s.dir, contextName+".json")
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
