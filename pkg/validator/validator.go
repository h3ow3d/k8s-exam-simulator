package validator

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/h3ow3d/k8s-exam-simulator/pkg/questions"
)

// CheckResult holds the outcome of a single validation check.
type CheckResult struct {
	Command  string `json:"command"`
	Expected string `json:"expected"`
	Got      string `json:"got"`
	Passed   bool   `json:"passed"`
	Error    string `json:"error,omitempty"`
}

// Result is the overall outcome of validating a question.
type Result struct {
	Passed  bool          `json:"passed"`
	Details []CheckResult `json:"details"`
}

// Validate runs all checks for the given question and returns a Result.
// namespace and kubeconfig are injected into every kubectl command so that
// checks always target the exam namespace.
func Validate(q questions.Question, namespace, kubeconfig string) Result {
	result := Result{Passed: true}

	for _, check := range q.Validation.Checks {
		cr := runCheck(check, namespace, kubeconfig)
		if !cr.Passed {
			result.Passed = false
		}
		result.Details = append(result.Details, cr)
	}
	return result
}

func runCheck(check questions.ValidationCheck, namespace, kubeconfig string) CheckResult {
	cr := CheckResult{
		Command:  check.Command,
		Expected: check.Expected,
	}

	// Build the command — inject --namespace and --kubeconfig if not already present.
	cmdStr := injectFlags(check.Command, namespace, kubeconfig)

	cmd := exec.Command("sh", "-c", cmdStr)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		cr.Error = fmt.Sprintf("%v: %s", err, strings.TrimSpace(stderr.String()))
		cr.Got = strings.TrimSpace(stdout.String())
		cr.Passed = false
		return cr
	}

	got := strings.TrimSpace(stdout.String())
	cr.Got = got
	cr.Passed = got == strings.TrimSpace(check.Expected)
	return cr
}

// injectFlags appends --namespace and --kubeconfig to a kubectl command when
// those flags are not already present in the original command string.
func injectFlags(command, namespace, kubeconfig string) string {
	if !strings.HasPrefix(strings.TrimSpace(command), "kubectl") {
		return command
	}
	if !strings.Contains(command, "--namespace") && !strings.Contains(command, "-n ") {
		command += fmt.Sprintf(" --namespace %s", namespace)
	}
	if !strings.Contains(command, "--kubeconfig") {
		command += fmt.Sprintf(" --kubeconfig %s", kubeconfig)
	}
	return command
}
