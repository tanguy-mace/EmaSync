package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type SchoolAccount struct {
	LocalPart        string `json:"local_part"`
	Email            string `json:"email"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	FullName         string `json:"full_name"`
	Password         string `json:"password,omitempty"`
	VecuAccessToken  string `json:"vecu_access_token,omitempty"`
	VecuRefreshToken string `json:"vecu_refresh_token,omitempty"`
}

type AppState struct {
	Account *SchoolAccount `json:"account,omitempty"`
	Theme   string         `json:"theme"`
}

type encryptedEnvelope struct {
	Version int    `json:"v"`
	Nonce   string `json:"n"`
	Cipher  string `json:"c"`
}

type Store struct {
	mu    sync.RWMutex
	dir   string
	key   []byte
	state AppState
}

func NewStore() (*Store, error) {
	dir := os.Getenv("EMASYNC_DATA_DIR")
	if dir == "" {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			home, _ := os.UserHomeDir()
			cfgDir = filepath.Join(home, ".config")
		}
		dir = filepath.Join(cfgDir, "emasync")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}

	key, err := loadOrCreateKey(filepath.Join(dir, "key.bin"))
	if err != nil {
		return nil, err
	}

	s := &Store{
		dir: dir,
		key: key,
		state: AppState{
			Theme: "light",
		},
	}
	_ = s.load()
	return s, nil
}

func loadOrCreateKey(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil && len(data) == 32 {
		return data, nil
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, key, 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func (s *Store) statePath() string {
	return filepath.Join(s.dir, "state.enc")
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.statePath())
	if err != nil {
		return err
	}
	var env encryptedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return err
	}
	ct, err := base64.StdEncoding.DecodeString(env.Cipher)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return err
	}
	var st AppState
	if err := json.Unmarshal(plain, &st); err != nil {
		return err
	}
	if st.Theme == "" {
		st.Theme = "light"
	}
	s.state = st
	return nil
}

func (s *Store) saveLocked() error {
	plain, err := json.Marshal(s.state)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	ct := gcm.Seal(nil, nonce, plain, nil)
	env := encryptedEnvelope{
		Version: 1,
		Nonce:   base64.StdEncoding.EncodeToString(nonce),
		Cipher:  base64.StdEncoding.EncodeToString(ct),
	}
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	tmp := s.statePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.statePath())
}

func (s *Store) Snapshot() AppState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := s.state
	if s.state.Account != nil {
		acc := *s.state.Account
		cp.Account = &acc
	}
	return cp
}

func (s *Store) SetAccount(acc *SchoolAccount) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if acc == nil {
		s.state.Account = nil
	} else {
		cp := *acc
		s.state.Account = &cp
	}
	return s.saveLocked()
}

func (s *Store) UpdateVecuTokens(access, refresh string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Account == nil {
		return errors.New("no active account")
	}
	s.state.Account.VecuAccessToken = access
	if refresh != "" {
		s.state.Account.VecuRefreshToken = refresh
	}
	return s.saveLocked()
}

func (s *Store) SetTheme(theme string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if theme != "dark" {
		theme = "light"
	}
	s.state.Theme = theme
	return s.saveLocked()
}
