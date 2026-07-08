# agent-patterns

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

## License

MIT — see [LICENSE](LICENSE).
