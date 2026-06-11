package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/llm"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/session"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/validator"
)

var submitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Submit and validate the current question",
	Long:  `Run the validation checks for the current question and show the result.`,
	RunE:  runSubmit,
}

func runSubmit(_ *cobra.Command, _ []string) error {
	sess, err := session.Load()
	if err != nil {
		return err
	}

	if sess.CurrentQuestion >= len(sess.Questions) {
		fmt.Println("✅ All questions have already been submitted. Run 'end' to finish the exam.")
		return nil
	}

	q := sess.Questions[sess.CurrentQuestion]
	num := sess.CurrentQuestion + 1
	total := len(sess.Questions)
	if sess.LLMMode {
		total = 0
	}

	fmt.Println()
	if total > 0 {
		fmt.Printf("🔍 Validating Task %d of %d: %s\n", num, total, q.Title)
	} else {
		fmt.Printf("🔍 Validating Task %d: %s\n", num, q.Title)
	}
	fmt.Println()

	result := validator.Validate(q, sess.Namespace, sess.Kubeconfig)

	divider := strings.Repeat("─", 50)
	fmt.Println(divider)
	fmt.Println("  Submission Result:")
	fmt.Println(divider)
	fmt.Println()

	passed := 0
	for _, detail := range result.Details {
		if detail.Passed {
			passed++
			fmt.Printf("  ✅ PASS  %s\n", detail.Command)
		} else {
			fmt.Printf("  ❌ FAIL  %s\n", detail.Command)
			if detail.Error != "" {
				fmt.Printf("           Error    : %s\n", detail.Error)
			} else {
				fmt.Printf("           Expected : %s\n", detail.Expected)
				fmt.Printf("           Got      : %s\n", detail.Got)
			}
		}
	}

	totalChecks := len(result.Details)
	pct := 0
	if totalChecks > 0 {
		pct = (passed * 100) / totalChecks
	}

	fmt.Println()
	fmt.Println(divider)
	fmt.Printf("  Score: %d/%d checks passed (%d%%)\n", passed, totalChecks, pct)
	fmt.Println(divider)
	fmt.Println()

	// LLM feedback — ask Ollama for a short coaching comment.
	if sess.LLMMode {
		ollamaClient := llm.New(sess.OllamaURL, sess.OllamaModel)
		fmt.Println("💬 Getting LLM feedback...")
		fbCtx, fbCancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer fbCancel()
		feedback, err := ollamaClient.FeedbackOnSubmission(fbCtx, q, result)
		if err != nil {
			// Non-fatal: show a warning and continue.
			fmt.Printf("⚠️  Could not get LLM feedback: %v\n\n", err)
		} else {
			fmt.Println(divider)
			fmt.Println("  💡 Coach feedback:")
			fmt.Println(divider)
			for _, line := range strings.Split(strings.TrimSpace(feedback), "\n") {
				fmt.Printf("  %s\n", line)
			}
			fmt.Println()
		}
	}

	if result.Passed {
		fmt.Println("🎉 All checks passed! Moving to the next question.")
		sess.CurrentQuestion++

		if sess.LLMMode {
			// Generate the next question on demand.
			ollamaClient := llm.New(sess.OllamaURL, sess.OllamaModel)
			fmt.Printf("✨ Generating next question for track %s...\n", sess.Track)
			genCtx, genCancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer genCancel()
			nextQ, err := ollamaClient.GenerateQuestion(genCtx, sess.Track)
			if err != nil {
				return fmt.Errorf("could not generate next question: %w", err)
			}
			sess.Questions = append(sess.Questions, nextQ)
		}

		if err := sess.Save(); err != nil {
			return fmt.Errorf("could not save session: %w", err)
		}

		if sess.CurrentQuestion < len(sess.Questions) {
			fmt.Println()
			nextQ := sess.Questions[sess.CurrentQuestion]
			nextTotal := len(sess.Questions)
			if sess.LLMMode {
				nextTotal = 0
			}
			printQuestion(sess.CurrentQuestion+1, nextTotal, nextQ.Title, nextQ.Description)
		} else {
			fmt.Println("🏁 You have completed all questions! Run 'end' to finish the exam.")
		}
	} else {
		fmt.Println("⚠️  Some checks failed. Fix the issues and run 'submit' again.")
	}

	return nil
}

