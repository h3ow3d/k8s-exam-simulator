package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "k8s-exam-simulator",
	Short: "A terminal-based Kubernetes certification exam simulator",
	Long: `k8s-exam-simulator simulates CKA, CKAD, and CKS exams in your terminal.

It creates an isolated Kubernetes namespace, presents you with tasks,
and validates your solutions using kubectl commands.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(questionCmd)
	rootCmd.AddCommand(submitCmd)
	rootCmd.AddCommand(endCmd)
}
