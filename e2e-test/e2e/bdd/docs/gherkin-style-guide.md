# Gherkin Style Guide — Chaos Mesh BDD E2E Tests

This document defines the conventions for writing Gherkin feature files in the
Chaos Mesh BDD E2E test suite. All contributors adding new chaos type scenarios
must follow these guidelines to maintain consistency.

## File Organization

```
e2e-test/e2e/bdd/features/
├── podchaos/
│   ├── pod_kill.feature
│   ├── pod_failure.feature
│   └── container_kill.feature
└── networkchaos/
    ├── network_partition.feature
    ├── network_delay.feature
    └── network_peers_crossover.feature
```

Each chaos **action** gets its own `.feature` file inside a directory named
after the chaos **type** (lowercase, matching the CRD kind).

## Naming Conventions

| Element           | Convention                         | Example                              |
| ----------------- | ---------------------------------- | ------------------------------------ |
| Feature file      | `<action_snake_case>.feature`      | `pod_kill.feature`                   |
| Feature title     | `PodChaos <action>` or `NetworkChaos <action>` | `PodChaos pod-kill`        |
| Scenario title    | Describes **behavior**, not implementation | `pod-kill once then delete` |
| Step parameters   | Quoted strings for names/labels, bare integers for counts | `"app=nginx"`, `5 minutes` |

## Background vs. Per-Scenario Given

Use `Background` for setup that is **identical across all scenarios** in a
feature file:

```gherkin
Background:
  Given a Kubernetes namespace for the test
  And a running nginx deployment "nginx" with 1 replica and label "app=nginx"
```

Use per-scenario `Given` for setup that varies between scenarios (e.g.,
different replica counts, different peer topologies).

## Step Phrasing Conventions

### Given Steps (Setup)

```gherkin
Given a Kubernetes namespace for the test
Given a running nginx pod "name" with label "key=value"
Given a running nginx deployment "name" with N replicas and label "key=value"
Given I record the current pod UIDs for label "key=value"
Given I record the container ID of "container" in pods with label "key=value"
```

### When Steps (Actions)

```gherkin
When I apply a PodChaos resource "name" with action "pod-kill" selecting pods with label "key=value" in mode "one"
When I delete the PodChaos resource "name"
When I pause the PodChaos resource "name"
When I unpause the PodChaos resource "name"
When I apply a NetworkChaos partition "name" from peer 0 to peer 1 in direction "to"
When I apply a NetworkChaos delay "name" of "200ms" from peer 0 to peer 1 in direction "both"
```

### Then Steps (Assertions)

```gherkin
Then at least one pod UID should change within 5 minutes
Then no pod UIDs should change within 1 minute
Then the PodChaos "name" should enter stopped phase within 5 minutes
Then peer 0 should reach peer 1 within 30 seconds
Then peer 0 should not reach peer 1 within 30 seconds
Then peer 0 to peer 1 latency should exceed 180ms within 30 seconds
```

## Chaos Mesh-Specific Details in Scenarios

Feature files **must preserve** Chaos Mesh-specific parameters:

- **Actions**: `pod-kill`, `pod-failure`, `container-kill`, `delay`, `partition`
- **Modes**: `one`, `all`, `fixed`, `fixed-percent`, `random-max-percent`
- **Directions**: `to`, `from`, `both`
- **Peer indexes**: `peer 0`, `peer 1`, etc.
- **Duration/latency values**: `"10s"`, `"200ms"`

Do **not** abstract these into generic wording. The feature file is the
specification of what Chaos Mesh behavior is being validated.

## Scenario Outline for Parametric Coverage

Use `Scenario Outline` when testing the same behavior across multiple modes
or parameters:

```gherkin
Scenario Outline: pod-kill in <mode> mode
  When I apply a PodChaos resource "test-kill" with action "pod-kill" selecting pods with label "app=nginx" in mode "<mode>"
  Then at least one pod UID should change within 5 minutes

  Examples:
    | mode              |
    | one               |
    | all               |
    | fixed-percent     |
    | random-max-percent|
```

## Tags

Use tags for CI filtering and scenario categorization:

```gherkin
@podchaos @pod-kill @slow
Scenario: pod-kill once then delete
```

Standard tags:
- `@podchaos`, `@networkchaos` — chaos type
- `@pod-kill`, `@pod-failure`, `@container-kill`, `@delay`, `@partition` — action
- `@slow` — tests with timeouts > 2 minutes
- `@smoke` — minimal coverage for CI quick-check
