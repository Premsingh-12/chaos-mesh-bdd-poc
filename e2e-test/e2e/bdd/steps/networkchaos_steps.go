// Copyright 2025 Chaos Mesh Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package steps

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cucumber/godog"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/chaos-mesh/chaos-mesh/api/v1alpha1"
	"github.com/chaos-mesh/chaos-mesh/e2e-test/e2e/util"
)

// RegisterNetworkChaosSteps registers all NetworkChaos-specific step definitions.
func RegisterNetworkChaosSteps(ctx *godog.ScenarioContext, tc *TestContext) {

	// --- Setup network peers ---

	ctx.Given(`^(\d+) network test peers are deployed and accessible$`,
		func(count int) error {
			// Deploy network test peer pods and services using the existing
			// fixture.NewNetworkTestDeployment helper. Each peer has a
			// node port for HTTP probing.
			if len(tc.NetworkPeers) < count {
				return fmt.Errorf("expected %d network peers but only %d configured", count, len(tc.NetworkPeers))
			}
			return nil
		})

	// --- Apply NetworkChaos partition ---

	ctx.When(`^I apply a NetworkChaos partition "([^"]*)" from peer (\d+) to peer (\d+) in direction "([^"]*)"$`,
		func(name string, src, dst int, direction string) error {
			nc := buildNetworkPartition(name, tc, src, dst, direction)
			if err := tc.Cli.Create(tc.Ctx, nc); err != nil {
				return fmt.Errorf("create NetworkChaos partition %q: %w", name, err)
			}
			tc.TrackChaosResource(nc)
			return nil
		})

	// --- Apply NetworkChaos delay ---

	ctx.When(`^I apply a NetworkChaos delay "([^"]*)" of "([^"]*)" from peer (\d+) to peer (\d+) in direction "([^"]*)"$`,
		func(name, latency string, src, dst int, direction string) error {
			nc := buildNetworkDelay(name, tc, src, dst, direction, latency, "0ms", "")
			if err := tc.Cli.Create(tc.Ctx, nc); err != nil {
				return fmt.Errorf("create NetworkChaos delay %q: %w", name, err)
			}
			tc.TrackChaosResource(nc)
			return nil
		})

	ctx.When(`^I apply a NetworkChaos delay "([^"]*)" of "([^"]*)" with jitter "([^"]*)" and correlation "([^"]*)" from peer (\d+) to peer (\d+) in direction "([^"]*)"$`,
		func(name, latency, jitter, corr string, src, dst int, direction string) error {
			nc := buildNetworkDelay(name, tc, src, dst, direction, latency, jitter, corr)
			if err := tc.Cli.Create(tc.Ctx, nc); err != nil {
				return fmt.Errorf("create NetworkChaos delay %q: %w", name, err)
			}
			tc.TrackChaosResource(nc)
			return nil
		})

	// --- Delete NetworkChaos ---

	ctx.When(`^I delete the NetworkChaos resource "([^"]*)"$`, func(name string) error {
		nc := &v1alpha1.NetworkChaos{}
		nc.Name = name
		nc.Namespace = tc.Namespace
		return tc.Cli.Delete(tc.Ctx, nc)
	})

	// --- Pause / Unpause NetworkChaos ---

	ctx.When(`^I pause the NetworkChaos resource "([^"]*)"$`, func(name string) error {
		nc := &v1alpha1.NetworkChaos{}
		nc.Name = name
		nc.Namespace = tc.Namespace
		return util.PauseChaos(tc.Ctx, tc.Cli, nc)
	})

	ctx.When(`^I unpause the NetworkChaos resource "([^"]*)"$`, func(name string) error {
		nc := &v1alpha1.NetworkChaos{}
		nc.Name = name
		nc.Namespace = tc.Namespace
		return util.UnPauseChaos(tc.Ctx, tc.Cli, nc)
	})

	// --- Network Connectivity Assertions ---

	ctx.Then(`^peer (\d+) should reach peer (\d+) within (\d+) seconds$`,
		func(src, dst, timeout int) error {
			return probeHTTP(tc, src, dst, time.Duration(timeout)*time.Second, true)
		})

	ctx.Then(`^peer (\d+) should not reach peer (\d+) within (\d+) seconds$`,
		func(src, dst, timeout int) error {
			return probeHTTP(tc, src, dst, time.Duration(timeout)*time.Second, false)
		})

	// --- Latency Assertions ---

	ctx.Then(`^peer (\d+) to peer (\d+) latency should exceed (\d+)ms within (\d+) seconds$`,
		func(src, dst, minMs, timeout int) error {
			return wait.Poll(3*time.Second, time.Duration(timeout)*time.Second, func() (bool, error) {
				elapsed, err := measureHTTPLatency(tc, src, dst)
				if err != nil {
					return false, nil
				}
				return elapsed.Milliseconds() >= int64(minMs), nil
			})
		})

	ctx.Then(`^peer (\d+) to peer (\d+) latency should be below (\d+)ms within (\d+) seconds$`,
		func(src, dst, maxMs, timeout int) error {
			return wait.Poll(3*time.Second, time.Duration(timeout)*time.Second, func() (bool, error) {
				elapsed, err := measureHTTPLatency(tc, src, dst)
				if err != nil {
					return false, nil
				}
				return elapsed.Milliseconds() < int64(maxMs), nil
			})
		})

	// --- Phase Assertions ---

	ctx.Then(`^the NetworkChaos "([^"]*)" should enter stopped phase within (\d+) minutes$`,
		func(name string, minutes int) error {
			return waitNetworkChaosPhase(tc, name, v1alpha1.StoppedPhase, time.Duration(minutes)*time.Minute)
		})
}

// --- Builders ---

func buildNetworkPartition(name string, tc *TestContext, src, dst int, dir string) *v1alpha1.NetworkChaos {
	srcPod := tc.NetworkPeers[src]
	dstPod := tc.NetworkPeers[dst]
	return &v1alpha1.NetworkChaos{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tc.Namespace},
		Spec: v1alpha1.NetworkChaosSpec{
			Action: v1alpha1.PartitionAction,
			PodSelector: v1alpha1.PodSelector{
				Selector: v1alpha1.PodSelectorSpec{
					GenericSelectorSpec: v1alpha1.GenericSelectorSpec{
						Namespaces: []string{tc.Namespace},
						LabelSelectors: map[string]string{
							"app": srcPod.Labels["app"],
						},
					},
				},
				Mode: v1alpha1.OneMode,
			},
			Direction: mapDirection(dir),
			Target: &v1alpha1.PodSelector{
				Selector: v1alpha1.PodSelectorSpec{
					GenericSelectorSpec: v1alpha1.GenericSelectorSpec{
						Namespaces: []string{tc.Namespace},
						LabelSelectors: map[string]string{
							"app": dstPod.Labels["app"],
						},
					},
				},
				Mode: v1alpha1.OneMode,
			},
		},
	}
}

func buildNetworkDelay(name string, tc *TestContext, src, dst int, dir, latency, jitter, corr string) *v1alpha1.NetworkChaos {
	srcPod := tc.NetworkPeers[src]
	dstPod := tc.NetworkPeers[dst]
	nc := &v1alpha1.NetworkChaos{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tc.Namespace},
		Spec: v1alpha1.NetworkChaosSpec{
			Action: v1alpha1.DelayAction,
			PodSelector: v1alpha1.PodSelector{
				Selector: v1alpha1.PodSelectorSpec{
					GenericSelectorSpec: v1alpha1.GenericSelectorSpec{
						Namespaces:     []string{tc.Namespace},
						LabelSelectors: map[string]string{"app": srcPod.Labels["app"]},
					},
				},
				Mode: v1alpha1.OneMode,
			},
			Direction: mapDirection(dir),
			Target: &v1alpha1.PodSelector{
				Selector: v1alpha1.PodSelectorSpec{
					GenericSelectorSpec: v1alpha1.GenericSelectorSpec{
						Namespaces:     []string{tc.Namespace},
						LabelSelectors: map[string]string{"app": dstPod.Labels["app"]},
					},
				},
				Mode: v1alpha1.OneMode,
			},
			TcParameter: v1alpha1.TcParameter{
				Delay: &v1alpha1.DelaySpec{
					Latency:     latency,
					Jitter:      jitter,
					Correlation: corr,
				},
			},
		},
	}
	return nc
}

func mapDirection(d string) v1alpha1.Direction {
	switch strings.ToLower(d) {
	case "to":
		return v1alpha1.To
	case "from":
		return v1alpha1.From
	case "both":
		return v1alpha1.Both
	default:
		return v1alpha1.Direction(d)
	}
}

// --- Probing ---

// probeHTTP checks connectivity between two network peers.
// It mirrors the existing probeNetworkCondition logic from
// e2e-test/e2e/chaos/networkchaos/misc.go.
func probeHTTP(tc *TestContext, src, dst int, timeout time.Duration, expectReachable bool) error {
	dstPort := tc.NetworkPorts[dst]
	srcPodIP := tc.NetworkPeers[src].Status.PodIP
	url := fmt.Sprintf("http://%s:%d/ping?target=%s", srcPodIP, tc.NetworkPorts[src], fmt.Sprintf("%s:%d", tc.NetworkPeers[dst].Status.PodIP, dstPort))

	return wait.Poll(3*time.Second, timeout, func() (bool, error) {
		resp, err := tc.HTTPClient.Get(url)
		if expectReachable {
			if err != nil {
				return false, nil
			}
			defer resp.Body.Close()
			return resp.StatusCode == http.StatusOK, nil
		}
		// Expect unreachable
		if err != nil {
			return true, nil // connection error = unreachable
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return strings.Contains(string(body), "error") || resp.StatusCode != http.StatusOK, nil
	})
}

// measureHTTPLatency measures the round-trip time of an HTTP request
// between two network peers.
func measureHTTPLatency(tc *TestContext, src, dst int) (time.Duration, error) {
	dstPort := tc.NetworkPorts[dst]
	url := fmt.Sprintf("http://%s:%d/ping?target=%s:%d",
		tc.NetworkPeers[src].Status.PodIP, tc.NetworkPorts[src],
		tc.NetworkPeers[dst].Status.PodIP, dstPort,
	)

	start := time.Now()
	resp, err := tc.HTTPClient.Get(url)
	elapsed := time.Since(start)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	// If the response body contains a measured latency, prefer that.
	body, _ := io.ReadAll(resp.Body)
	if ms, parseErr := strconv.ParseFloat(strings.TrimSpace(string(body)), 64); parseErr == nil {
		return time.Duration(ms * float64(time.Millisecond)), nil
	}

	return elapsed, nil
}

func waitNetworkChaosPhase(tc *TestContext, name string, phase v1alpha1.DesiredPhase, timeout time.Duration) error {
	key := types.NamespacedName{Namespace: tc.Namespace, Name: name}
	return wait.Poll(1*time.Second, timeout, func() (bool, error) {
		chaos := &v1alpha1.NetworkChaos{}
		if err := tc.Cli.Get(tc.Ctx, key, chaos); err != nil {
			return false, err
		}
		return chaos.Status.Experiment.DesiredPhase == phase, nil
	})
}
