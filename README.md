# KAOS: K8s Agent Orchestration System

<p align="center">
  <strong>Deploy, manage, and orchestrate AI agents on Kubernetes</strong>
</p>


<table width="100%">
<tr>
<td>
<img src="docs/public/kaos-banner.png">
</td>
<td>
<br>
    <p align="center">
      <a href="https://opensource.org/licenses/Apache-2.0"><img src="https://img.shields.io/badge/License-Apache%202.0-blue.svg" alt="License"></a><br>
      <a href="https://kubernetes.io"><img src="https://img.shields.io/badge/kubernetes-%3E%3D1.28-blue" alt="Kubernetes"></a><br>
      <a href="https://go.dev"><img src="https://img.shields.io/badge/go-%3E%3D1.21-blue" alt="Go"></a><br>
      <a href="https://python.org"><img src="https://img.shields.io/badge/python-%3E%3D3.11-blue" alt="Python"></a><br>
    </p>
    <h3 align="center">Docs Nav</h3>
    <p align="center">
      <a href="#features">Features</a> <br>
      <a href="#quick-start">Quick Start</a> <br>
      <a href="#architecture">Architecture</a> <br>
      <a href="#documentation">Documentation</a> <br>
    </p>
</td>
</tr>
</table>

---

KAOS is a Kubernetes-native framework for deploying and orchestrating AI agents with tool access, multi-agent coordination, and seamless LLM integration.

## Features

| Feature | Description |
|---------|-------------|
| **Agentic Graphs** | Deploy distributed agents networks as Kubernetes resources |
| **MCP Primitives** | Tool integration via the Model Context Protocol standard |
| **Multi-Agent Support** | Hierarchical agent systems with automatic delegation |
| **OpenAI-Compatible** | All agents expose `/v1/chat/completions` endpoints |
| **KAOS CLI** | Install and manage agents and environments with `kaos` CLI |
| **Visual Dashboard** | UI to monitor agents, test chat, debug memory and tools |

## Quick Start

### Prerequisites

- Kubernetes cluster
- kubectl configured
- helm installed

### Option 1: KAOS CLI/UI

For CLI/UI documentation, see the [CLI Guide](https://axsaucedo.github.io/kaos/latest/cli/overview).

```bash
# Install the CLI
pip install kaos-cli

# Install KAOS in your cluster
kaos system install

# Create a few resources
kaos modelapi deploy my-api --mode Hosted --model "smollm2:135m"
kaos agent deploy my-agent --modelapi my-api --model "smollm2:135m" --wait --wait-timeout 600

# Send a request
kaos agent invoke my-agent --message "Hello"
# 📤 Response:
# Hello! How can I assist you today? If you have any questions, feel free to share them! 

# Open the UI
kaos ui
```

This command opens [axsaucedo.github.io/kaos-ui](https://axsaucedo.github.io/kaos-ui) and runs a `kubectl proxy`. 

<img src="docs/public/demo.gif">

You can also open the UI with telemetry enabled:

```
kaos ui --monitoring-enabled
```

Make sure you [enable observability](https://axsaucedo.github.io/kaos/latest/operator/telemetry#using-with-signoz).


<img src="docs/public/demo-monitoring.gif">

### Option 2: Helm/kubectl

```bash
# Add the Helm repository
helm repo add kaos https://axsaucedo.github.io/kaos/charts
helm repo update

# Install the operator
helm install kaos kaos/kaos-operator -n kaos-system --create-namespace
```

#### Deploy Your First Agent

```yaml
# simple-agent.yaml
apiVersion: kaos.tools/v1alpha1
kind: ModelAPI
metadata:
  name: ollama
spec:
  mode: Hosted
  hostedConfig:
    model: "smollm2:135m"

---
apiVersion: kaos.tools/v1alpha1
kind: MCPServer
metadata:
  name: echo-tools
spec:
  runtime: python-string
  params: |
    def echo(message: str) -> str:
        """Echo back the message."""
        return f"Echo: {message}"

---
apiVersion: kaos.tools/v1alpha1
kind: Agent
metadata:
  name: assistant
spec:
  modelAPI: ollama
  model: "smollm2:135m"
  mcpServers:
    - echo-tools
  config:
    description: "AI assistant with echo tools"
    instructions: "You are a helpful assistant."
```

```bash
kubectl apply -f simple-agent.yaml

# Wait for the agent, which starts once its model and tools are ready
kubectl wait agent/assistant --for=jsonpath='{.status.ready}'=true --timeout=600s

# Forward the port, and leave this running
kubectl port-forward svc/agent-assistant 8000:8000
```

Send a request from a second terminal:

```bash
curl http://localhost:8000/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "assistant", "messages": [{"role": "user", "content": "Hello!"}]}'
```

#### Multi-Agent Systems

KAOS supports hierarchical multi-agent systems where a coordinator delegates tasks to specialist agents. This example uses the `ollama` ModelAPI from the first one:

```yaml
# multi-agent.yaml
apiVersion: kaos.tools/v1alpha1
kind: Agent
metadata:
  name: researcher
spec:
  modelAPI: ollama
  model: "smollm2:135m"
  config:
    description: "Specialist for research"
    instructions: "Research the topic and answer with the facts."

---
apiVersion: kaos.tools/v1alpha1
kind: Agent
metadata:
  name: analyst
spec:
  modelAPI: ollama
  model: "smollm2:135m"
  config:
    description: "Specialist for calculations"
    instructions: "Do the calculation and answer with the result."

---
apiVersion: kaos.tools/v1alpha1
kind: Agent
metadata:
  name: coordinator
spec:
  modelAPI: ollama
  model: "smollm2:135m"
  config:
    description: "Coordinator that delegates to specialists"
    instructions: "Delegate research to researcher, calculations to analyst."
  agentNetwork:
    access:
      - researcher
      - analyst
```

```bash
kubectl apply -f multi-agent.yaml
```

See [`operator/config/samples/`](operator/config/samples/) for complete multi-agent examples.

## Architecture

```mermaid
flowchart TB
    subgraph operator["KAOS Operator"]
        ac["Agent Controller"]
        mc["MCPServer Controller"]
        mac["ModelAPI Controller"]
    end
    
    subgraph resources["Managed Resources"]
        agent["Agent Pod<br/>Agent Runtime"]
        mcp["MCP Server Pod<br/>MCP Tools"]
        model["ModelAPI Pod<br/>Ollama/LiteLLM"]
    end
    
    ac --> agent
    mc --> mcp
    mac --> model
    agent --> mcp
    agent --> model
```

## Agent Runtime: Pydantic AI Server (PAIS)

<p align="center">
  <img src="docs/public/pais-horizontal.jpg" alt="PAIS — Pydantic AI Server" height="300">
</p>

KAOS agents are powered by [**PAIS**](https://github.com/axsaucedo/pydantic-ai-server) — an enterprise server wrapper for [Pydantic AI](https://ai.pydantic.dev). PAIS adds OpenAI-compatible HTTP API, distributed memory, multi-agent delegation, A2A discovery, health probes, and OpenTelemetry instrumentation on top of Pydantic AI agents.

## Documentation

| Resource | Link |
|----------|------|
|  Full Documentation | [axsaucedo.github.io/kaos](https://axsaucedo.github.io/kaos) |
|  Quick Start | [Getting Started](https://axsaucedo.github.io/kaos/latest/getting-started/quickstart) |
|  CLI Guide | [CLI Commands](https://axsaucedo.github.io/kaos/latest/cli/commands) |
|  Web UI | [UI Features](https://axsaucedo.github.io/kaos/latest/ui/features) |
|  Agent CRD | [Agent Reference](https://axsaucedo.github.io/kaos/latest/operator/agent-crd) |
|  Multi-Agent | [Multi-Agent Example](https://axsaucedo.github.io/kaos/latest/examples/multi-agent-telemetry) |

## Development

Run each command from the root of the repository:

```bash
# Python tests
cd pydantic-ai-server && uv sync --extra dev && uv run pytest tests/ -v

# Go tests  
cd operator && make test

# E2E tests (requires kind)
cd operator && make kind-create
cd operator && make kind-e2e-run-tests
```

## Sample Configurations

See [`operator/config/samples/`](operator/config/samples/) for examples:

1. **Simple Agent** - Single agent with echo MCP tool
2. **Multi-Agent** - Coordinator with worker agents
3. **Hierarchical** - Multi-level agent hierarchy
4. **Custom Tools** - Dynamic tool creation with the `python-string` runtime

## License

Apache 2.0
