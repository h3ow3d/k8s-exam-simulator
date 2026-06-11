package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/questions"
)

const sessionDir = ".k8s-exam"
const sessionFile = "session.json"

// Session holds the state of a running exam session.
type Session struct {
	SessionID       string               `json:"session_id"`
	Namespace       string               `json:"namespace"`
	Track           string               `json:"track"`
	Kubeconfig      string               `json:"kubeconfig"`
	Questions       []questions.Question `json:"questions"`
	CurrentQuestion int                  `json:"current_question"`

	// LLM fields — populated when the session was started with --llm.
	LLMMode     bool   `json:"llm_mode,omitempty"`
	OllamaURL   string `json:"ollama_url,omitempty"`
	OllamaModel string `json:"ollama_model,omitempty"`
}

func sessionPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, sessionDir, sessionFile), nil
}

// Save persists the session to disk.
func (s *Session) Save() error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("could not create session directory: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal session: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("could not write session file: %w", err)
	}
	return nil
}

// Load reads the current session from disk.
func Load() (*Session, error) {
	path, err := sessionPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no active session found — run 'k8s-exam-simulator start' first")
		}
		return nil, fmt.Errorf("could not read session file: %w", err)
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("could not parse session file: %w", err)
	}
	return &s, nil
}

// Delete removes the session file from disk.
func Delete() error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("could not delete session file: %w", err)
	}
	return nil
}

// Exists returns true if a session file is present on disk.
func Exists() bool {
	path, err := sessionPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
