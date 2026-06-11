package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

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
	total := len(sess.Questions)
	num := sess.CurrentQuestion + 1

	fmt.Println()
	fmt.Printf("🔍 Validating Task %d of %d: %s\n", num, total, q.Title)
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

	total_checks := len(result.Details)
	pct := 0
	if total_checks > 0 {
		pct = (passed * 100) / total_checks
	}

	fmt.Println()
	fmt.Println(divider)
	fmt.Printf("  Score: %d/%d checks passed (%d%%)\n", passed, total_checks, pct)
	fmt.Println(divider)
	fmt.Println()

	if result.Passed {
		fmt.Println("🎉 All checks passed! Moving to the next question.")
		sess.CurrentQuestion++
		if err := sess.Save(); err != nil {
			return fmt.Errorf("could not save session: %w", err)
		}
		if sess.CurrentQuestion < len(sess.Questions) {
			fmt.Println()
			nextQ := sess.Questions[sess.CurrentQuestion]
			printQuestion(sess.CurrentQuestion+1, len(sess.Questions), nextQ.Title, nextQ.Description)
		} else {
			fmt.Println("🏁 You have completed all questions! Run 'end' to finish the exam.")
		}
	} else {
		fmt.Println("⚠️  Some checks failed. Fix the issues and run 'submit' again.")
	}

	return nil
}
