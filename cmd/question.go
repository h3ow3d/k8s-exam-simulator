package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/session"
)

var questionCmd = &cobra.Command{
	Use:   "question",
	Short: "Display the current question",
	Long:  `Print the current exam question and its requirements.`,
	RunE:  runQuestion,
}

func runQuestion(_ *cobra.Command, _ []string) error {
	sess, err := session.Load()
	if err != nil {
		return err
	}

	if sess.CurrentQuestion >= len(sess.Questions) {
		fmt.Println("🎉 You have completed all questions! Run 'submit' to see your final score or 'end' to finish.")
		return nil
	}

	q := sess.Questions[sess.CurrentQuestion]
	total := len(sess.Questions)
	num := sess.CurrentQuestion + 1

	printQuestion(num, total, q.Title, q.Description)
	return nil
}

// printQuestion renders a question in an exam-like format.
func printQuestion(num, total int, title, description string) {
	divider := strings.Repeat("─", 50)

	fmt.Println()
	fmt.Println(divider)
	fmt.Printf("  Task %d of %d: %s\n", num, total, title)
	fmt.Println(divider)
	fmt.Println()
	// Indent each line of the description.
	for _, line := range strings.Split(strings.TrimRight(description, "\n"), "\n") {
		fmt.Printf("  %s\n", line)
	}
	fmt.Println()
	fmt.Println(divider)
	fmt.Println()
	fmt.Println("When ready, run 'k8s-exam-simulator submit' to validate your work.")
}
