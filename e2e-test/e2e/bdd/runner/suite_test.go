// Copyright 2025 Chaos Mesh Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

// Package runner_test contains the Godog test suite entry point.
// It registers all step definitions and runs feature files via `go test`.
//
// Usage:
//   go test ./e2e-test/e2e/bdd/runner/... -v -tags e2e
//
// This follows the pattern established by Kubernetes PR #79914 and
// the Elastic e2e-testing framework.
package runner_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"

	// Chaos Mesh BDD steps
	"github.com/chaos-mesh/chaos-mesh/e2e-test/e2e/bdd/steps"

	// Kubernetes client setup — reuses existing E2E infrastructure
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/chaos-mesh/chaos-mesh/pkg/client/versioned"
)

var opts = godog.Options{
	Output: colors.Colored(os.Stdout),
	Format: "pretty",
	Paths:  []string{"../features"},
}

func init() {
	// Allow overriding via command-line flags.
	godog.BindCommandLineFlags("godog.", &opts)
}

// TestBDDFeatures is the main entry point for the Godog BDD test suite.
// It initializes Kubernetes clients, registers step definitions, and
// runs all feature files found under ../features/.
func TestBDDFeatures(t *testing.T) {
	opts.TestingT = t

	// Build Kubernetes clients from the default kubeconfig.
	kubeCli, cli, clientSet, err := buildClients()
	if err != nil {
		t.Fatalf("Failed to build Kubernetes clients: %v", err)
	}

	suite := godog.TestSuite{
		ScenarioInitializer: func(s *godog.ScenarioContext) {
			// Create a fresh test context for each scenario.
			tc := steps.NewTestContext(kubeCli, cli, clientSet)

			// Before each scenario: create a dedicated namespace.
			s.Before(func(ctx interface{}, sc *godog.Scenario) (interface{}, error) {
				ns := fmt.Sprintf("chaos-bdd-%s", sanitize(sc.Name))
				tc.Namespace = ns
				// Namespace creation is handled by the "Given a Kubernetes namespace"
				// step or can be done here for implicit setup.
				return ctx, nil
			})

			// After each scenario: clean up all tracked chaos resources and the namespace.
			s.After(func(ctx interface{}, sc *godog.Scenario, err error) (interface{}, error) {
				tc.Cleanup()
				return ctx, nil
			})

			// Register all step definitions.
			steps.RegisterCommonSteps(s, tc)
			steps.RegisterPodChaosSteps(s, tc)
			steps.RegisterNetworkChaosSteps(s, tc)
		},
		Options: &opts,
	}

	if suite.Run() != 0 {
		t.Fatal("BDD feature tests failed")
	}
}

// buildClients creates the Kubernetes clients needed for E2E testing.
// It reuses the same kubeconfig resolution as the existing E2E suite.
func buildClients() (kubernetes.Interface, client.Client, *versioned.Clientset, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		home, _ := os.UserHomeDir()
		kubeconfig = home + "/.kube/config"
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("build kubeconfig: %w", err)
	}

	kubeCli, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create kubernetes client: %w", err)
	}

	cli, err := client.New(config, client.Options{})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create controller-runtime client: %w", err)
	}

	clientSet, err := versioned.NewForConfig(config)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create chaos mesh client: %w", err)
	}

	return kubeCli, cli, clientSet, nil
}

// sanitize converts a scenario name to a valid Kubernetes namespace suffix.
func sanitize(name string) string {
	result := make([]byte, 0, len(name))
	for _, c := range []byte(name) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			result = append(result, c)
		} else if c >= 'A' && c <= 'Z' {
			result = append(result, c+32) // lowercase
		} else if c == ' ' || c == '_' {
			result = append(result, '-')
		}
	}
	if len(result) > 50 {
		result = result[:50]
	}
	return string(result)
}
