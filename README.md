# k8s-exam-simulator

A terminal-based Kubernetes certification exam simulator for **CKA**, **CKAD**, and **CKS** tracks.

The tool creates an isolated Kubernetes namespace in your cluster, presents practice tasks one at a time, and validates your solutions using real `kubectl` commands.

Two question modes are available:

| Mode | How it works |
|------|-------------|
| **Static** (default) | Picks random questions from local YAML files — fast, works offline |
| **LLM** (`--llm`) | Generates a unique, never-repeating question from a local [Ollama](https://ollama.com) model each time you pass one — infinite variety |

---

## Features

- 🎓 Three exam tracks: CKA, CKAD, CKS
- 📦 Isolated `exam-<id>` namespace per session
- ✅ Automatic solution validation via `kubectl`
- 🤖 Infinite AI-generated questions via local Ollama (opt-in with `--llm`)
- 💬 LLM coaching feedback after every submission in LLM mode
- 💾 Session state persisted to `~/.k8s-exam/session.json`
- 🧹 Automatic namespace cleanup on `end`

---

## Requirements

- Go 1.21+
- A running Kubernetes cluster (local like `kind`/`minikube`, or remote)
- `kubectl` available in `$PATH`
- **For LLM mode only:** [Ollama](https://ollama.com) running locally

---

## Installation

```bash
git clone https://github.com/h3ow3d/k8s-exam-simulator.git
cd k8s-exam-simulator
go build -o k8s-exam-simulator .
```

---

## Usage

### Static mode (offline, YAML questions)

```bash
./k8s-exam-simulator start --kubeconfig ~/.kube/config --track cka
```

Picks 4 random questions from the local `questions/cka/` directory.

---

### LLM mode (infinite, AI-generated questions)

#### 1. Install and start Ollama

```bash
# Install Ollama — https://ollama.com
curl -fsSL https://ollama.com/install.sh | sh

# Pull a model (llama3.2 is the default, ~2 GB)
ollama pull llama3.2

# Ollama starts automatically; or run it manually:
ollama serve
```

#### 2. Start an exam session with LLM mode

```bash
./k8s-exam-simulator start \
  --kubeconfig ~/.kube/config \
  --track cka \
  --llm
```

Optional flags:

| Flag | Default | Description |
|------|---------|-------------|
| `--kubeconfig` | `~/.kube/config` | Path to kubeconfig |
| `--track` | `cka` | Exam track: `cka`, `ckad`, or `cks` |
| `--llm` | `false` | Enable infinite LLM-generated questions |
| `--ollama-url` | `http://localhost:11434` | Ollama server address |
| `--model` | `llama3.2` | Any model pulled in Ollama (e.g. `mistral`, `gemma3`) |

Example with a different model:

```bash
./k8s-exam-simulator start --track ckad --llm --model mistral
```

In LLM mode:
- Only the first question is generated at startup
- Each time you pass a question, the **next one is generated on demand**
- After every submission, Ollama provides **natural-language coaching feedback**
- There is no question limit — keep practising as long as you like

---

### Workflow

```bash
# 1. Start a session
./k8s-exam-simulator start --track cka --llm

# 2. Read the current question
./k8s-exam-simulator question

# 3. Solve it in your cluster using kubectl
kubectl create deployment web --image=nginx:1.25 --replicas=3 -n <exam-namespace>

# 4. Submit and validate
./k8s-exam-simulator submit

# 5. Repeat from step 2 until done

# 6. End the session (deletes the namespace)
./k8s-exam-simulator end
```

---

### Example output (LLM mode)

```
──────────────────────────────────────────────────
  Task 3: Scale a Deployment and Update its Image
──────────────────────────────────────────────────

  Create a Deployment named "api" with image "nginx:1.24" and 2 replicas.
  Then update it to use image "nginx:1.25" and scale it to 4 replicas.

──────────────────────────────────────────────────
```

```
🔍 Validating Task 3: Scale a Deployment and Update its Image

──────────────────────────────────────────────────
  Submission Result:
──────────────────────────────────────────────────

  ✅ PASS  kubectl get deploy api -o jsonpath='{.spec.replicas}'
  ✅ PASS  kubectl get deploy api -o jsonpath='{.spec.template.spec.containers[0].image}'

──────────────────────────────────────────────────
  Score: 2/2 checks passed (100%)
──────────────────────────────────────────────────

💬 Getting LLM feedback...
──────────────────────────────────────────────────
  💡 Coach feedback:
──────────────────────────────────────────────────
  Great work! Both the replica count and image tag are correct.
  Tip: you can combine updates with kubectl set image and kubectl scale,
  or manage everything declaratively with kubectl apply.

🎉 All checks passed! Moving to the next question.
✨ Generating next question for track cka...
```

---

## Question Format (static mode)

Questions live under `questions/<track>/`:

```
questions/
  cka/   cka-001.yaml  cka-002.yaml  cka-003.yaml
  ckad/  ckad-001.yaml ckad-002.yaml
  cks/   cks-001.yaml  cks-002.yaml
```

Example (`questions/cka/cka-001.yaml`):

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

Add your own questions by dropping new YAML files in the appropriate track directory.

---

## Project Structure

```
k8s-exam-simulator/
├── cmd/
│   ├── root.go       # Root cobra command
│   ├── start.go      # start command (--llm, --ollama-url, --model flags)
│   ├── question.go   # question command
│   ├── submit.go     # submit command (LLM feedback + on-demand question generation)
│   └── end.go        # end command
├── pkg/
│   ├── kube/         # Kubernetes client wrapper (client-go)
│   ├── llm/          # Ollama HTTP client (question generation + coaching feedback)
│   ├── session/      # JSON session persistence (~/.k8s-exam/session.json)
│   ├── questions/    # YAML question loader + random picker
│   └── validator/    # kubectl-based deterministic validation engine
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
