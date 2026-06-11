package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/kube"
	"github.com/h3ow3d/k8s-exam-simulator/pkg/session"
)

var endCmd = &cobra.Command{
	Use:   "end",
	Short: "End the current exam session",
	Long: `End the current exam session.

The exam namespace is deleted from the cluster and the local session
file is removed.`,
	RunE: runEnd,
}

func runEnd(_ *cobra.Command, _ []string) error {
	sess, err := session.Load()
	if err != nil {
		return err
	}

	fmt.Printf("🗑️  Deleting namespace %s\n", sess.Namespace)
	client, err := kube.New(sess.Kubeconfig)
	if err != nil {
		// Non-fatal: still clean up local session.
		fmt.Printf("⚠️  Warning: could not connect to cluster: %v\n", err)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if err := client.DeleteNamespace(ctx, sess.Namespace); err != nil {
			fmt.Printf("⚠️  Warning: could not delete namespace: %v\n", err)
		}
	}

	if err := session.Delete(); err != nil {
		return fmt.Errorf("could not delete session file: %w", err)
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║  🏁 Exam session ended                   ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Printf("\n  Track     : %s\n", sess.Track)
	fmt.Printf("  Questions : %d completed of %d\n", sess.CurrentQuestion, len(sess.Questions))
	fmt.Println()

	return nil
}
