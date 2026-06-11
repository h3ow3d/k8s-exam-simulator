package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/questions"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/validator"
)

// Client talks to a locally running Ollama instance.
type Client struct {
	BaseURL    string
	Model      string
	httpClient *http.Client
}

// New creates a new Ollama client.
func New(baseURL, model string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Model:   model,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// Ping verifies that Ollama is reachable.
func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/tags", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama not reachable at %s: %w\n  Make sure Ollama is running: https://ollama.com", c.BaseURL, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama returned unexpected status %d at %s", resp.StatusCode, c.BaseURL)
	}
	return nil
}

type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Format string `json:"format,omitempty"`
}

type generateResponse struct {
	Response string `json:"response"`
}

func (c *Client) generate(ctx context.Context, prompt, format string) (string, error) {
	body, err := json.Marshal(generateRequest{
		Model:  c.Model,
		Prompt: prompt,
		Stream: false,
		Format: format,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	var gr generateResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return "", fmt.Errorf("could not decode ollama response: %w", err)
	}
	return gr.Response, nil
}

// GenerateQuestion asks Ollama to generate a unique exam question for the given track.
func (c *Client) GenerateQuestion(ctx context.Context, track string) (questions.Question, error) {
	prompt := buildQuestionPrompt(track)
	raw, err := c.generate(ctx, prompt, "json")
	if err != nil {
		return questions.Question{}, err
	}

	var q questions.Question
	if err := json.Unmarshal([]byte(raw), &q); err != nil {
		return questions.Question{}, fmt.Errorf("could not parse LLM question JSON: %w\nraw output: %s", err, raw)
	}

	// Ensure the question has a stable ID.
	if q.ID == "" {
		q.ID = fmt.Sprintf("llm-%d", time.Now().UnixNano())
	}
	if q.Title == "" {
		return questions.Question{}, fmt.Errorf("LLM returned a question with no title — try again")
	}
	if len(q.Validation.Checks) == 0 {
		return questions.Question{}, fmt.Errorf("LLM returned a question with no validation checks — try again")
	}
	return q, nil
}

// FeedbackOnSubmission asks Ollama for brief natural-language feedback on the
// user's submission result.
func (c *Client) FeedbackOnSubmission(ctx context.Context, q questions.Question, result validator.Result) (string, error) {
	prompt := buildFeedbackPrompt(q, result)
	// Plain text output — no JSON format constraint.
	return c.generate(ctx, prompt, "")
}

// buildQuestionPrompt constructs the system prompt used to generate a question.
func buildQuestionPrompt(track string) string {
	var trackDesc string
	switch track {
	case "cka":
		trackDesc = "Certified Kubernetes Administrator (CKA) — cluster administration, RBAC, networking, storage, scheduling, workload management"
	case "ckad":
		trackDesc = "Certified Kubernetes Application Developer (CKAD) — application design, Deployments, Services, ConfigMaps, resource limits, probes, Jobs"
	case "cks":
		trackDesc = "Certified Kubernetes Security Specialist (CKS) — cluster hardening, NetworkPolicies, RBAC, PodSecurity, ServiceAccounts, audit logs"
	default:
		trackDesc = "Kubernetes administration and development"
	}

	return fmt.Sprintf(`You are a Kubernetes certification exam question generator for the %s track.
%s

Generate ONE unique, realistic exam question. Be creative — vary the resources, names, and requirements each time.

Return ONLY valid JSON with exactly this structure (no markdown, no code fences, no extra fields):
{
  "id": "llm-XXXXXX",
  "title": "Short action-oriented task title (max 60 chars)",
  "description": "Detailed multi-line description.\nInclude exact resource names, image tags, replica counts, labels, or other requirements the student must meet.\nBe specific so the validation checks can verify the result precisely.",
  "validation": {
    "checks": [
      {
        "command": "kubectl get <resource> <name> -o jsonpath='{<jsonpath>}'",
        "expected": "<exact string kubectl returns>"
      }
    ]
  }
}

Constraints:
- Use concrete resource names (e.g. "web-app", "cache", "nginx:1.25") — no placeholders like <name>
- Every validation command must be a kubectl get with -o jsonpath returning a single exact value
- The expected value must match kubectl output exactly (e.g. "3" not "3\n", "ClusterIP" not "clusterip")
- Include 2–3 validation checks that together fully verify task completion
- The task must be solvable with kubectl imperative commands or kubectl apply with a YAML manifest
- Replace XXXXXX in the id with 6 random alphanumeric characters
`, track, trackDesc)
}

// buildFeedbackPrompt constructs the prompt for grading feedback.
func buildFeedbackPrompt(q questions.Question, result validator.Result) string {
	var sb strings.Builder
	sb.WriteString("You are a helpful Kubernetes exam coach. Give brief, actionable feedback.\n\n")
	sb.WriteString(fmt.Sprintf("Task: %s\n", q.Title))
	sb.WriteString("Description: " + q.Description + "\n\n")
	sb.WriteString("Validation results:\n")

	for i, d := range result.Details {
		status := "✅ PASS"
		if !d.Passed {
			status = "❌ FAIL"
		}
		sb.WriteString(fmt.Sprintf("  %s  Check %d: %s\n", status, i+1, d.Command))
		if !d.Passed {
			sb.WriteString(fmt.Sprintf("             Expected : %q\n", d.Expected))
			sb.WriteString(fmt.Sprintf("             Got      : %q\n", d.Got))
			if d.Error != "" {
				sb.WriteString(fmt.Sprintf("             Error    : %s\n", d.Error))
			}
		}
	}

	if result.Passed {
		sb.WriteString("\nAll checks passed. In 1-2 sentences: congratulate the student and share one useful tip or alternative approach for this task.")
	} else {
		sb.WriteString("\nSome checks failed. In 2-3 sentences: explain what went wrong and give a concrete hint to fix it. Be specific about the kubectl command or YAML field to check.")
	}
	return sb.String()
}
