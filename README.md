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

- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/) (v2)
- A running Kubernetes cluster (local like `kind`/`minikube`, or remote)

> **Alternatively**, you can build and run the simulator locally with Go 1.26+, `kubectl` in `$PATH`, and Ollama running separately. See [Local installation](#local-installation) below.

---

## Quick start (Docker Compose)

Everything — the simulator and the Ollama LLM — runs in the same Docker Compose stack.
The simulator reaches your Kubernetes cluster through the kubeconfig you mount in.

### 1. Clone and start the stack

```bash
git clone https://github.com/h3ow3d/k8s-exam-simulator.git
cd k8s-exam-simulator

# Starts Ollama, pulls the default model (llama3.2 ~2 GB), and builds the
# simulator image. The first run takes a few minutes while the model downloads.
docker compose up --build -d
```

The `model-pull` service runs once and exits after the model is ready.
Ollama model weights are stored in a named Docker volume (`ollama-data`) and
persist across restarts.

### 2. Run exam commands

Each command is issued with `docker compose run --rm simulator`:

```bash
# Start a session — static mode (YAML questions, no LLM required)
docker compose run --rm simulator start --track cka

# Start a session — LLM mode (infinite AI-generated questions)
docker compose run --rm simulator start --track cka --llm

# Read the current question
docker compose run --rm simulator question

# Submit your solution for validation
docker compose run --rm simulator submit

# End the session (deletes the exam namespace from your cluster)
docker compose run --rm simulator end
```

Session state is saved to a named Docker volume (`exam-session`) and persists
across `docker compose run` calls.

### 3. Pointing at a different Kubernetes cluster

By default the simulator mounts `~/.kube/config` into the container.
Override this by setting `KUBECONFIG` in your shell or in a `.env` file:

```bash
# Using an environment variable
KUBECONFIG=/path/to/my/cluster.kubeconfig docker compose run --rm simulator start --track cka --llm

# Or create a .env file (git-ignored)
echo "KUBECONFIG=/path/to/my/cluster.kubeconfig" > .env
docker compose run --rm simulator start --track cka --llm
```

### 4. Changing the Ollama model

The default model is `llama3.2`. To use a different model set `OLLAMA_MODEL`
before starting the stack (it is used by both the `model-pull` and `simulator`
services):

```bash
OLLAMA_MODEL=mistral docker compose up --build -d
```

Or add it to your `.env` file:

```
OLLAMA_MODEL=mistral
```

### Available `start` flags

| Flag | Default | Description |
|------|---------|-------------|
| `--kubeconfig` | `~/.kube/config` | Path to kubeconfig (inside the container) |
| `--track` | `cka` | Exam track: `cka`, `ckad`, or `cks` |
| `--llm` | `false` | Enable infinite LLM-generated questions |
| `--ollama-url` | `http://ollama:11434`* | Ollama server address |
| `--model` | `llama3.2`* | Any model pulled in Ollama (e.g. `mistral`, `gemma3`) |

\* Default is read from the `OLLAMA_URL` / `OLLAMA_MODEL` environment variables
set in `docker-compose.yml`. When running the binary directly (outside Docker)
the fallback is `http://localhost:11434` / `llama3.2`.

---

## Local installation

If you prefer to run the binary directly without Docker:

```bash
git clone https://github.com/h3ow3d/k8s-exam-simulator.git
cd k8s-exam-simulator
go build -o k8s-exam-simulator .
```

You will also need `kubectl` in `$PATH` and, for LLM mode, Ollama running
locally (`ollama serve`).

### Static mode

```bash
./k8s-exam-simulator start --kubeconfig ~/.kube/config --track cka
```

### LLM mode

```bash
# Pull a model first
ollama pull llama3.2

./k8s-exam-simulator start --track cka --llm
```

---

### Workflow

```bash
# 1. Start a session
docker compose run --rm simulator start --track cka --llm

# 2. Read the current question
docker compose run --rm simulator question

# 3. Solve it in your cluster using kubectl
kubectl create deployment web --image=nginx:1.25 --replicas=3 -n <exam-namespace>

# 4. Submit and validate
docker compose run --rm simulator submit

# 5. Repeat from step 2 until done

# 6. End the session (deletes the namespace)
docker compose run --rm simulator end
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

Or with Docker:

```bash
docker compose build
```

## License

MIT
