package cmd

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/kube"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/llm"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/questions"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/session"
)

const questionsPerSession = 4

var (
	flagKubeconfig  string
	flagTrack       string
	flagLLM         bool
	flagOllamaURL   string
	flagOllamaModel string
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a new exam session",
	Long: `Start a new exam session.

A Kubernetes namespace is created for the session and questions are
selected from the chosen track.

Without --llm: picks random questions from the local YAML question bank.
With --llm   : generates an infinite stream of unique questions using a
               local Ollama model (requires Ollama running locally).`,
	RunE: runStart,
}

func init() {
	startCmd.Flags().StringVar(&flagKubeconfig, "kubeconfig", defaultKubeconfig(), "path to kubeconfig file")
	startCmd.Flags().StringVar(&flagTrack, "track", "cka", "exam track: cka, ckad, or cks")
	startCmd.Flags().BoolVar(&flagLLM, "llm", false, "generate questions with a local Ollama LLM (infinite questions)")
	startCmd.Flags().StringVar(&flagOllamaURL, "ollama-url", ollamaDefaultURL(), "Ollama base URL")
	startCmd.Flags().StringVar(&flagOllamaModel, "model", ollamaDefaultModel(), "Ollama model name")
}

func defaultKubeconfig() string {
	if kc := os.Getenv("KUBECONFIG"); kc != "" {
		return kc
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".kube", "config")
}

func runStart(cmd *cobra.Command, args []string) error {
	if session.Exists() {
		return fmt.Errorf("a session is already active — run 'end' first or delete ~/.k8s-exam/session.json")
	}

	track := flagTrack
	switch track {
	case "cka", "ckad", "cks":
	default:
		return fmt.Errorf("unknown track %q — must be cka, ckad, or cks", track)
	}

	fmt.Printf("🔧 Loading kubeconfig from %s\n", flagKubeconfig)
	client, err := kube.New(flagKubeconfig)
	if err != nil {
		return fmt.Errorf("kubernetes: %w", err)
	}

	// Generate a unique namespace.
	sessionID := randomID()
	namespace := fmt.Sprintf("exam-%s", sessionID)

	fmt.Printf("📦 Creating namespace %s\n", namespace)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.CreateNamespace(ctx, namespace); err != nil {
		return err
	}

	var selected []questions.Question
	sess := &session.Session{
		SessionID:       sessionID,
		Namespace:       namespace,
		Track:           track,
		Kubeconfig:      flagKubeconfig,
		CurrentQuestion: 0,
	}

	if flagLLM {
		// LLM mode: generate the first question from Ollama, more are generated on demand.
		ollamaClient := llm.New(flagOllamaURL, flagOllamaModel)

		fmt.Printf("🤖 Connecting to Ollama at %s (model: %s)\n", flagOllamaURL, flagOllamaModel)
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer pingCancel()
		if err := ollamaClient.Ping(pingCtx); err != nil {
			return err
		}

		fmt.Printf("✨ Generating first question for track %s...\n", track)
		genCtx, genCancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer genCancel()
		q, err := ollamaClient.GenerateQuestion(genCtx, track)
		if err != nil {
			return fmt.Errorf("could not generate question: %w", err)
		}
		selected = []questions.Question{q}

		sess.LLMMode = true
		sess.OllamaURL = flagOllamaURL
		sess.OllamaModel = flagOllamaModel
	} else {
		// Static YAML mode: pick random questions from the local question bank.
		questionsDir, err := findQuestionsDir()
		if err != nil {
			return err
		}

		fmt.Printf("📚 Loading questions for track %s\n", track)
		qs, err := questions.LoadAll(questionsDir, track)
		if err != nil {
			return err
		}
		selected = questions.Pick(qs, questionsPerSession)
	}

	sess.Questions = selected
	if err := sess.Save(); err != nil {
		return fmt.Errorf("could not save session: %w", err)
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Printf("║  🎓 Exam session started                 ║\n")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Printf("\n  Track     : %s\n", track)
	fmt.Printf("  Namespace : %s\n", namespace)
	if sess.LLMMode {
		fmt.Printf("  Mode      : LLM (infinite questions via %s)\n", flagOllamaModel)
	} else {
		fmt.Printf("  Questions : %d\n", len(selected))
	}
	fmt.Println()
	fmt.Println("Run 'k8s-exam-simulator question' to see your first task.")

	return nil
}

// randomID generates a short random alphanumeric string.
func randomID() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = chars[r.Intn(len(chars))]
	}
	return string(b)
}

// findQuestionsDir looks for the questions directory starting from the
// current working directory and then the executable's location.
func findQuestionsDir() (string, error) {
	// Try current working directory first.
	if cwd, err := os.Getwd(); err == nil {
		candidate := filepath.Join(cwd, "questions")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return cwd, nil
		}
	}
	// Try the directory containing the executable.
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "questions")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return filepath.Dir(exe), nil
		}
	}
	return "", fmt.Errorf("could not locate questions directory — make sure you run the binary from the project root")
}

// ollamaDefaultURL returns the Ollama base URL, preferring the OLLAMA_URL
// environment variable so that Docker Compose can wire services automatically.
func ollamaDefaultURL() string {
	if u := os.Getenv("OLLAMA_URL"); u != "" {
		return u
	}
	return "http://localhost:11434"
}

// ollamaDefaultModel returns the Ollama model name, preferring the
// OLLAMA_MODEL environment variable set in docker-compose.yml.
func ollamaDefaultModel() string {
	if m := os.Getenv("OLLAMA_MODEL"); m != "" {
		return m
	}
	return "llama3.2"
}
