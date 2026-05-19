# Migration Guide — Adding a New Chaos Type to the BDD Layer

This guide walks through the process of migrating an existing Go-based E2E test
for a new chaos type (e.g., IOChaos, TimeChaos, StressChaos) into the Gherkin
BDD framework.

## Prerequisites

- The Godog runner is set up and working (`go test ./e2e-test/e2e/bdd/runner/...`)
- You have read the [Gherkin Style Guide](gherkin-style-guide.md)
- You have a local `kind` cluster with Chaos Mesh installed

## Step 1: Identify Behavioral Scenarios

Read the existing Go test file for your chaos type. For each `It()` or
`Describe()` block, identify:

1. **What behavior is being validated?** (e.g., "IOChaos injects latency on
   filesystem reads")
2. **What is the setup?** (deployment, replica count, pod labels)
3. **What is the chaos configuration?** (action, mode, direction, duration)
4. **What is asserted?** (pod state, network condition, filesystem behavior)
5. **What is the recovery expectation?** (pod restarts, latency drops, IO
   returns to normal)

Map each `It()` block to a Gherkin `Scenario`.

## Step 2: Create the Feature File

Create a new directory and feature file:

```
e2e-test/e2e/bdd/features/<chaostype>/
└── <action>.feature
```

Write the feature file following the style guide:

```gherkin
Feature: IOChaos io-latency
  IOChaos injects configurable latency into filesystem operations.
  Latency must be measurable and must clear after chaos is deleted.

  Background:
    Given a Kubernetes namespace for the test
    And a running fio deployment "fio-test" with 1 replica and label "app=fio"

  Scenario: io-latency adds 100ms to read operations
    When I apply an IOChaos resource "io-delay" with action "latency" ...
    Then within 30s filesystem read latency exceeds 80ms
    When the IOChaos resource is deleted
    Then within 30s filesystem read latency is below 10ms
```

## Step 3: Write Step Definitions

Create a new step definitions file:

```
e2e-test/e2e/bdd/steps/<chaostype>_steps.go
```

Follow this pattern:

```go
package steps

func RegisterIOChaosSteps(ctx *godog.ScenarioContext, tc *TestContext) {
    ctx.When(`^I apply an IOChaos resource "([^"]*)" ...`, func(name string, ...) error {
        ioChaos := &v1alpha1.IOChaos{
            // Build the CRD object from step parameters
        }
        return tc.Cli.Create(tc.Ctx, ioChaos)
    })

    ctx.Then(`^filesystem read latency exceeds (\d+)ms$`, func(ms int) error {
        // Probe logic — reuse existing E2E helpers where possible
        return wait.Poll(...)
    })
}
```

**Key principles:**

1. **Reuse existing helpers** from `e2e-test/e2e/util/` and `e2e-test/pkg/fixture/`
2. **Use polling** (`wait.Poll`) for all assertions — never `time.Sleep`
3. **Track chaos resources** via `tc.TrackChaosResource()` for cleanup
4. **Map Gherkin string parameters** to Chaos Mesh Go constants

## Step 4: Register with the Runner

Add registration to `suite_test.go`:

```go
steps.RegisterIOChaosSteps(s, tc)
```

## Step 5: Run and Verify

```bash
# Run only your new feature file
go test ./e2e-test/e2e/bdd/runner/... -v \
  -godog.paths ../features/iochaos/

# Run the full suite
go test ./e2e-test/e2e/bdd/runner/... -v
```

## Step 6: CI Integration

No changes needed — the existing CI workflow picks up all feature files
automatically.

## Checklist

- [ ] Feature file follows the [Gherkin Style Guide](gherkin-style-guide.md)
- [ ] All Chaos Mesh-specific parameters are visible in the feature file
- [ ] Step definitions reuse existing E2E helpers
- [ ] Assertions use `wait.Poll`, not `time.Sleep`
- [ ] Chaos resources are tracked for cleanup
- [ ] Feature runs green on a fresh `kind` cluster
- [ ] PR description explains the behavioral mapping from Go tests to Gherkin
