# Chaos Mesh BDD E2E Migration — Proof of Work

> **LFX Mentorship 2026 Term 2 (Jun–Aug)**  
> CNCF · Chaos Mesh  
> [Issue #4902 — Refactor PodChaos & NetworkChaos E2E Tests into Gherkin BDD](https://github.com/chaos-mesh/chaos-mesh/issues/4902)

## Overview

This repository is a **Proof of Work** demonstrating a working BDD migration layer for Chaos Mesh's E2E test suite. It shows how existing Go-based PodChaos and NetworkChaos E2E tests can be refactored into Gherkin feature files with Godog step definitions — while preserving full behavioral fidelity and reusing existing test infrastructure.

## Directory Structure

```
e2e-test/e2e/bdd/
├── features/                          # Gherkin feature files
│   ├── podchaos/
│   │   ├── pod_kill.feature           # 3 scenarios: kill, kill+delete, pause/unpause
│   │   ├── pod_failure.feature        # 3 scenarios: failure, failure+delete, pause/unpause
│   │   └── container_kill.feature     # 3 scenarios: kill, kill+delete, pause/unpause
│   └── networkchaos/
│       ├── network_partition.feature  # 4 scenarios: all-to-one, one-to-one, crossover, peers
│       ├── network_delay.feature      # 4 scenarios: to/from/both delay, jitter+correlation
│       └── network_peers_crossover.feature  # 1 scenario: reachability validation
│
├── steps/                             # Go step definitions
│   ├── context.go                     # Shared TestContext struct + cleanup logic
│   ├── common_steps.go                # Namespace, workload creation, pod UID recording
│   ├── podchaos_steps.go              # PodChaos apply/delete/pause + assertions
│   └── networkchaos_steps.go          # NetworkChaos partition/delay + probing
│
├── runner/                            # Godog test runner
│   └── suite_test.go                  # Entry point — runs via `go test`
│
└── docs/                              # Conventions & guides
    ├── gherkin-style-guide.md         # Naming, phrasing, tag conventions
    └── migration-guide.md            # How to add new chaos types to BDD
```

## What This Demonstrates

### 1. Gherkin Feature Files (6 files, 18 scenarios)

Each scenario preserves Chaos Mesh-specific parameters — actions, modes, directions, peer indexes, durations — rather than abstracting them behind generic BDD wording. Example:

```gherkin
Scenario: pod-kill once then delete
  Given a Kubernetes namespace for the test
  And a running nginx pod "nginx" with label "app=nginx"
  And I record the current pod UIDs for label "app=nginx"
  When I apply a PodChaos resource "pod-kill-test" with action "PodKill" selecting pods with label "app=nginx" in mode "one"
  Then at least one pod UID should change within 5 minutes
  When I delete the PodChaos resource "pod-kill-test"
  Then no pod UIDs should change within 1 minute
```

### 2. Godog Step Definitions (4 files)

- **`context.go`** — `TestContext` struct managing per-scenario state: Kubernetes clients, namespace, recorded pod UIDs, network peers, and automatic cleanup of tracked chaos resources.
- **`common_steps.go`** — Shared Given/Then steps for namespace setup, workload creation (`fixture.NewCommonNginxPod`, `fixture.NewCommonNginxDeployment`), and pod UID assertions.
- **`podchaos_steps.go`** — PodChaos-specific steps covering `pod-kill`, `pod-failure`, `container-kill` actions with pause/unpause lifecycle, image replacement checks, and container ID tracking.
- **`networkchaos_steps.go`** — NetworkChaos-specific steps covering `partition` and `delay` actions with HTTP connectivity probing and latency measurement.

### 3. Godog Runner (1 file)

`suite_test.go` integrates with `go test` — no separate binary needed. It creates Kubernetes clients from the default kubeconfig, initializes a fresh `TestContext` per scenario, and registers all step definitions.

```bash
go test ./e2e-test/e2e/bdd/runner/... -v -tags e2e
```

### 4. Documentation (2 files)

- **Gherkin Style Guide** — Naming conventions, step phrasing patterns, `Background` vs. per-scenario `Given`, `Scenario Outline` for parametric coverage, and standard tag taxonomy.
- **Migration Guide** — Step-by-step walkthrough for adding a new chaos type (IOChaos, TimeChaos, etc.) to the BDD layer.

## Design Principles

| Principle | Implementation |
|---|---|
| **Preserve Chaos Mesh semantics** | Feature files expose actions, modes, directions, peer indexes |
| **Reuse existing infrastructure** | Step definitions wrap `e2e-test/e2e/util` and `e2e-test/pkg/fixture` helpers |
| **Polling over sleeping** | All assertions use `wait.Poll` with configurable timeouts |
| **Additive, non-disruptive** | Lives in `e2e-test/e2e/bdd/` — no existing test files modified |
| **Per-scenario cleanup** | `TestContext.Cleanup()` deletes all tracked resources in `AfterScenario` |

## Prior Art

This approach follows patterns established by:

- [Kubernetes PR #79914](https://github.com/kubernetes/kubernetes/pull/79914) — Godog BDD runner for K8s E2E tests
- [Elastic e2e-testing](https://github.com/elastic/e2e-testing) — Godog as the primary K8s agent E2E framework
- [Godog](https://github.com/cucumber/godog) — Official Cucumber BDD framework for Go (594 importers)

## Author

**Prem Singh**  
- GitHub: [@prem-2006](https://github.com/prem-2006)  
- LinkedIn: [linkedin.com/in/prem-singh-5b2709379](https://www.linkedin.com/in/prem-singh-5b2709379/)  
- Email: premsingh12198@gmail.com
