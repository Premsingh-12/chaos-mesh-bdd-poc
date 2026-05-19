// Copyright 2025 Chaos Mesh Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package steps provides shared Godog step definitions and scenario context
// for Chaos Mesh BDD E2E tests.
package steps

import (
	"context"
	"net/http"
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/chaos-mesh/chaos-mesh/pkg/client/versioned"
)

// TestContext holds per-scenario state shared across step definitions.
// Each Godog scenario gets a fresh TestContext via the BeforeScenario hook.
type TestContext struct {
	// mu guards concurrent access to mutable fields.
	mu sync.Mutex

	// Ctx is the Go context for the current scenario (cancelled in AfterScenario).
	Ctx    context.Context
	Cancel context.CancelFunc

	// Namespace is the dedicated Kubernetes namespace for this scenario.
	Namespace string

	// KubeCli is the typed Kubernetes client (pods, deployments, etc.).
	KubeCli kubernetes.Interface

	// Cli is the controller-runtime dynamic client (for Chaos Mesh CRDs).
	Cli client.Client

	// ClientSet is the Chaos Mesh typed client (for PodChaos, NetworkChaos, etc.).
	ClientSet *versioned.Clientset

	// HTTPClient is used for network probing in NetworkChaos tests.
	HTTPClient http.Client

	// --- Scenario-scoped state ---

	// RecordedPodUIDs stores pod UIDs captured by "I record the current pod UIDs" steps.
	RecordedPodUIDs map[string]string

	// RecordedContainerID stores a container ID captured by "I record the container ID" steps.
	RecordedContainerID string

	// NetworkPeers holds references to the 4 network-peer pods used in NetworkChaos tests.
	NetworkPeers []*corev1.Pod

	// NetworkPorts holds the node ports for each network peer's E2E helper service.
	NetworkPorts []uint16

	// CreatedChaosResources tracks chaos resources created during the scenario
	// so they can be cleaned up in AfterScenario if the test fails mid-way.
	CreatedChaosResources []client.Object
}

// NewTestContext creates a fresh TestContext with initialized maps and slices.
func NewTestContext(
	kubeCli kubernetes.Interface,
	cli client.Client,
	clientSet *versioned.Clientset,
) *TestContext {
	ctx, cancel := context.WithCancel(context.Background())
	return &TestContext{
		Ctx:                   ctx,
		Cancel:                cancel,
		KubeCli:               kubeCli,
		Cli:                   cli,
		ClientSet:             clientSet,
		HTTPClient:            http.Client{},
		RecordedPodUIDs:       make(map[string]string),
		CreatedChaosResources: make([]client.Object, 0),
	}
}

// TrackChaosResource adds a chaos resource to the cleanup list.
func (tc *TestContext) TrackChaosResource(obj client.Object) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.CreatedChaosResources = append(tc.CreatedChaosResources, obj)
}

// Cleanup deletes all tracked chaos resources and cancels the context.
// Called in the AfterScenario hook.
func (tc *TestContext) Cleanup() {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	for _, obj := range tc.CreatedChaosResources {
		_ = tc.Cli.Delete(tc.Ctx, obj)
	}
	tc.CreatedChaosResources = nil

	if tc.Cancel != nil {
		tc.Cancel()
	}
}
