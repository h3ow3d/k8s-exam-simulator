# k8s-exam-simulator

A terminal-based Kubernetes certification exam simulator for **CKA**, **CKAD**, and **CKS** tracks.

The tool creates an isolated namespace in your cluster, presents practice tasks one at a time, and validates your solutions using real `kubectl` commands.

---

## Features

- 🎓 Three exam tracks: CKA, CKAD, CKS
- 📦 Isolated `exam-<id>` namespace per session
- ✅ Automatic solution validation via `kubectl`
- 💾 Session state persisted to `~/.k8s-exam/session.json`
- 🧹 Automatic namespace cleanup on `end`

---

## Requirements

- Go 1.21+
- A running Kubernetes cluster (local like `kind`/`minikube`, or remote)
- `kubectl` available in `$PATH`

---

## Installation

```bash
# Clone and build
git clone https://github.com/h3ow3d/k8s-exam-simulator.git
cd k8s-exam-simulator
go build -o k8s-exam-simulator .
```

---

## Usage

### Start an exam session

```bash
./k8s-exam-simulator start --kubeconfig ~/.kube/config --track cka
```

Flags:

| Flag            | Default              | Description                                  |
|-----------------|----------------------|----------------------------------------------|
| `--kubeconfig`  | `~/.kube/config`     | Path to your kubeconfig file                 |
| `--track`       | `cka`                | Exam track: `cka`, `ckad`, or `cks`          |

This will:
1. Connect to your cluster using the provided kubeconfig
2. Create a dedicated namespace `exam-<random-id>`
3. Randomly select 4 questions from the chosen track
4. Save session state to `~/.k8s-exam/session.json`

---

### View the current question

```bash
./k8s-exam-simulator question
```

Example output:

```
──────────────────────────────────────────────────
  Task 1 of 4: Create a Deployment
──────────────────────────────────────────────────

  Create a Deployment named "web" in the exam namespace with:
    - Image   : nginx:1.25
    - Replicas: 3

──────────────────────────────────────────────────

When ready, run 'k8s-exam-simulator submit' to validate your work.
```

---

### Submit and validate your solution

```bash
./k8s-exam-simulator submit
```

The validator runs `kubectl` commands against the exam namespace and shows pass/fail for each check:

```
──────────────────────────────────────────────────
  Submission Result:
──────────────────────────────────────────────────

  ✅ PASS  kubectl get deploy web -o jsonpath='{.spec.replicas}'
  ✅ PASS  kubectl get deploy web -o jsonpath='{.spec.template.spec.containers[0].image}'

──────────────────────────────────────────────────
  Score: 2/2 checks passed (100%)
──────────────────────────────────────────────────

🎉 All checks passed! Moving to the next question.
```

If any check fails you will see what was expected vs. what was found, and you can fix your solution and run `submit` again.

---

### End the session

```bash
./k8s-exam-simulator end
```

This deletes the exam namespace from the cluster and removes the local session file.

---

## Question Format

Questions are stored as YAML files under the `questions/` directory:

```
questions/
  cka/
    cka-001.yaml
    cka-002.yaml
    cka-003.yaml
  ckad/
    ckad-001.yaml
    ckad-002.yaml
  cks/
    cks-001.yaml
    cks-002.yaml
```

Example question file (`questions/cka/cka-001.yaml`):

```yaml
id: cka-001
title: Create a Deployment
description: |
  Create a Deployment named "web" in the exam namespace with:
    - Image   : nginx:1.25
    - Replicas: 3

validation:
  checks:
    - command: kubectl get deploy web -o jsonpath='{.spec.replicas}'
      expected: "3"
    - command: kubectl get deploy web -o jsonpath='{.spec.template.spec.containers[0].image}'
      expected: "nginx:1.25"
```

Add your own questions by creating new YAML files in the appropriate track directory.

---

## Project Structure

```
k8s-exam-simulator/
├── cmd/
│   ├── root.go       # Root cobra command
│   ├── start.go      # start command
│   ├── question.go   # question command
│   ├── submit.go     # submit command
│   └── end.go        # end command
├── pkg/
│   ├── kube/         # Kubernetes client wrapper
│   ├── session/      # Session persistence
│   ├── questions/    # YAML question loader
│   └── validator/    # kubectl-based validation engine
├── questions/
│   ├── cka/          # CKA question files
│   ├── ckad/         # CKAD question files
│   └── cks/          # CKS question files
├── main.go
├── go.mod
└── README.md
```

---

## Building

```bash
go build ./...
```

## License

MIT