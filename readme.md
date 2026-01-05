# Agent & Tool Discovery Flow - Microservices.

This document explains, end-to-end, how a **single user prompt** flows through the system using **agent discovery (A2A)** and **tool discovery (MCP)**. It is intended to live as a `README.md` or architectural reference for the project.

---

## Prompt

> **“Refund the last order for user 123 and notify them by email.”**

---

## High-level picture

```
User Prompt
   ↓
Entry Agent (Planner)
   ↓
Agent Discovery (A2A)
   ↓
Payment Agent (Workflow Owner)
   ↓
Tool Discovery (MCP)
   ↓
Refund Tool
   ↓
Email Tool
```

---

## Step 0: System setup (before prompt)

### Registered Agents

| Agent | Capabilities |
|------|--------------|
| planner-agent | intent.parse, task.plan |
| payment-agent | payment.refund |
| notification-agent | notify.email |

### Registered Tools

| Tool | Functions |
|------|-----------|
| payment-gateway-tool | refund_payment |
| email-tool | send_email |

All agents and tools are registered in **etcd** via the shared discovery layer.

---

## Step 1: Prompt enters the system

The prompt arrives at an **Entry Agent** (HTTP, Chat UI, Telegram, etc.).

```
"Refund the last order for user 123 and notify them by email"
```

The Entry Agent **does not execute business logic**. It only plans and delegates.

---

## Step 2: Intent parsing (local reasoning)

The Entry Agent derives the intent and subtasks:

```json
{
  "intent": "order.refund_and_notify",
  "subtasks": [
    "payment.refund",
    "notify.email"
  ]
}
```

No discovery happens yet — this is pure reasoning.

---

## Step 3: Agent Discovery (A2A)

### 3.1 Discover refund agent

```go
agents := agentDiscovery.FindByCapability(ctx, "payment.refund")
```

Result:

```json
[
  {
    "id": "payment-agent",
    "endpoint": "grpc://payment-agent:9000"
  }
]
```

---

### 3.2 A2A Task Request

```json
{
  "type": "TASK_REQUEST",
  "payload": {
    "capability": "payment.refund",
    "input": {
      "user_id": "123",
      "order": "last"
    },
    "mode": "HANDOFF"
  }
}
```

**Key idea:** Ownership of the refund logic moves to **payment-agent**.

---

## Step 4: Payment Agent becomes workflow owner

The **payment-agent**:

1. Accepts the task
2. Starts a **Temporal workflow**
3. Owns retries, compensation, and state

```
RefundWorkflow started
Owner = payment-agent
```

---

## Step 5: Tool Discovery (inside payment-agent)

The payment agent now needs to **execute a refund**, not reason.

### 5.1 Tool discovery

```go
tools := toolDiscovery.FindByFunction(ctx, "refund_payment")
```

Result:

```json
[
  {
    "id": "payment-gateway-tool",
    "protocol": "mcp",
    "endpoint": "http://tool-payment:3333"
  }
]
```

---

### 5.2 MCP call

```json
{
  "tool": "payment-gateway-tool",
  "function": "refund_payment",
  "args": {
    "order_id": "ORD-456"
  }
}
```

- Tool executes
- No business logic
- No workflows

---

## Step 6: Partial result

```json
{
  "refund_id": "RF-999",
  "status": "SUCCESS"
}
```

The Temporal workflow continues.

---

## Step 7: Agent Discovery again (notification)

The payment agent **does not send emails**.

### 7.1 Discover notification agent

```go
agents := agentDiscovery.FindByCapability(ctx, "notify.email")
```

Result:

```json
[
  {
    "id": "notification-agent",
    "endpoint": "grpc://notification-agent:9000"
  }
]
```

---

### 7.2 A2A Task Request (ASYNC)

```json
{
  "type": "TASK_REQUEST",
  "payload": {
    "capability": "notify.email",
    "input": {
      "user_id": "123",
      "template": "refund_success",
      "refund_id": "RF-999"
    },
    "mode": "ASYNC"
  }
}
```

**No handoff** — the payment agent remains workflow owner.

---

## Step 8: Notification Agent → Tool Discovery

### 8.1 Tool discovery

```go
tools := toolDiscovery.FindByFunction(ctx, "send_email")
```

---

### 8.2 MCP call

```json
{
  "tool": "email-tool",
  "function": "send_email",
  "args": {
    "to": "user123@email.com",
    "subject": "Your refund is processed"
  }
}
```

---

## Step 9: Completion

Notification agent responds:

```json
{
  "type": "TASK_RESULT",
  "payload": {
    "status": "SUCCESS"
  }
}
```

The payment agent:
- Marks the workflow complete
- Responds to the Entry Agent

---

## Step 10: Final response to user

```
✅ Refund processed successfully.
📧 Email notification sent.
```

---

## Key Mental Model (critical)

### Agents

- Reason
- Own workflows
- Discover other agents
- Discover tools
- Delegate work

### Tools

- Execute functions
- Stateless
- MCP-only
- Never reason
- Never call agents

