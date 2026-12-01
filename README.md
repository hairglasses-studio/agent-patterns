# agent-patterns

[![ci](https://github.com/hairglasses-studio/agent-patterns/actions/workflows/ci.yml/badge.svg)](https://github.com/hairglasses-studio/agent-patterns/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/hairglasses-studio/agent-patterns.svg)](https://pkg.go.dev/github.com/hairglasses-studio/agent-patterns) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Composable Go primitives for coordinating multiple LLM agent sessions:
role-based orchestration (architect/coordinator/specialist), a durable
message queue for inter-agent communication, and hot/warm/cold shared
memory for state that needs to survive across sessions.

This is a library of patterns, not a framework — each type is
independent, has no dependency on the others beyond the shared
`Envelope`/`SharedMemory` types, and can be adopted piecemeal.

## Patterns

- **Architect / Worker** (`ArchitectPattern`) — one session plans a set
  of steps with dependencies; worker sessions execute them. Tracks
  phase (`plan` → `execute` → `done`) and dependency-aware task
  readiness.
- **Central Coordinator** (`CentralCoordinator`) — wraps a plan with
  retry policy and abort-threshold logic, so a swarm of workers can
  fail individual tasks without derailing the whole run. Informed by
  ["Scaling Agent Systems"](https://arxiv.org/abs/2512.08296): centralized
  coordination measurably limits error amplification versus independent
  agents.
- **Skill Router / Specialist** (`SkillRouter`, `SpecialistPattern`) —
  routes tasks to the best-matching session by declared skill tags and
  current capacity.
- **Review Chain** (`ReviewChainPattern`) — sequential author →
  reviewer → reviewer pipeline, where each session reviews the prior
  session's output.
- **Multi-Agent Reflexion** (`MultiReflexion`) — parallel
  multi-perspective critique of the same artifact with judge
  aggregation (majority vote). Includes a ready-made
  **Three-Perspective (AX/UX/DX)** preset (`DefaultPerspectives`)
  reviewing from Agent/User/Developer-experience angles, based on
  ["Confucius"](https://arxiv.org/abs/2512.10398).
- **Message Queue** (`MessageQueue`) — durable, SQLite-backed queue for
  routing typed `Envelope` messages (task assignments, review
  requests/responses, memory updates) between sessions, with
  acknowledgement tracking so nothing is lost across restarts.
- **Tiered Memory** (`TieredMemory`, `SharedMemory`) — a three-tier
  hot (in-memory) / warm (SQLite) / cold (pluggable remote store)
  key-value hierarchy with promote/demote between tiers and hit-rate
  stats, plus watch/notify on the hot tier so sessions can react to
  changes made by others.

## Install

```sh
go get github.com/hairglasses-studio/agent-patterns
```

The package name is `agentpatterns`; import it with an explicit alias
since it differs from the module's final path segment:

```go
import agentpatterns "github.com/hairglasses-studio/agent-patterns"
```

## Example

[`examples/pipeline`](examples/pipeline/main.go) wires the patterns
together end to end: an architect plans two steps, a skill router
assigns each to the matching specialist, a central coordinator tracks
progress, and everything is routed through the durable message queue.

```sh
go run ./examples/pipeline
```

```
assigned "Design the API schema" -> specialist-backend
assigned "Build the login form" -> specialist-frontend
specialist-frontend executing "Build the login form"
specialist-backend executing "Design the API schema"

architect phase: done (complete=true)
coordinator status: completed=2 failed=0 pending=0 aborted=false
```

## Design notes

- Every exported type is safe for concurrent use (guarded by
  `sync.Mutex`/`sync.RWMutex`, or lock-free atomics where noted).
- The only third-party dependency is
  [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), a
  pure-Go SQLite driver — no cgo, no system SQLite required.
- `TieredMemory`'s cold tier is a plain `Get/Put/Delete` interface, so
  you can back it with whatever remote store fits your deployment
  (Redis, S3, a database table, etc.) without this package needing to
  know about it.

## Status

No tagged releases yet. The API may change before v1.0.

## Related

Part of a set of small Go packages for running fleets of coding agents:

- [mcp-gateway](https://github.com/hairglasses-studio/mcp-gateway): JSON-RPC reverse proxy for MCP servers
- [hook-runner](https://github.com/hairglasses-studio/hook-runner): governed hook execution for agent tool use
- [durable-recovery](https://github.com/hairglasses-studio/durable-recovery): crash recovery and resume for agent sessions
- [leasequeue](https://github.com/hairglasses-studio/leasequeue): crash-safe work leases with fencing tokens
- [worktree-isolate](https://github.com/hairglasses-studio/worktree-isolate): git worktrees for parallel agents
- [agentloop](https://github.com/hairglasses-studio/agentloop): guarded control loop with budget enforcement
- [agent-consensus](https://github.com/hairglasses-studio/agent-consensus): quorum before an agent acts
- [provider-quota](https://github.com/hairglasses-studio/provider-quota): LLM rate-limit headroom signal
- [provider-shim](https://github.com/hairglasses-studio/provider-shim): one interface over the Claude, Codex and Gemini CLIs
- [browserctl](https://github.com/hairglasses-studio/browserctl): Chrome DevTools Protocol reliability facade
- [syspressure](https://github.com/hairglasses-studio/syspressure): system pressure classifier

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues as described in [SECURITY.md](SECURITY.md).

## License

MIT — see [LICENSE](LICENSE).
