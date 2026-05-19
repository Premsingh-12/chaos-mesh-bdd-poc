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
	"time"

	"github.com/cucumber/godog"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/chaos-mesh/chaos-mesh/api/v1alpha1"
	"github.com/chaos-mesh/chaos-mesh/e2e-test/e2e/config"
	"github.com/chaos-mesh/chaos-mesh/e2e-test/e2e/util"
)

// RegisterPodChaosSteps registers all PodChaos-specific step definitions.
func RegisterPodChaosSteps(ctx *godog.ScenarioContext, tc *TestContext) {

	ctx.When(`^I apply a PodChaos resource "([^"]*)" with action "([^"]*)" selecting pods with label "([^"]*)" in mode "([^"]*)"$`,
		func(name, action, labelStr, mode string) error {
			key, val := parseLabelSelector(labelStr)
			pc := buildPodChaos(name, tc.Namespace, action, key, val, mode, "", nil)
			if err := tc.Cli.Create(tc.Ctx, pc); err != nil {
				return fmt.Errorf("create PodChaos %q: %w", name, err)
			}
			tc.TrackChaosResource(pc)
			return nil
		})

	ctx.When(`^I apply a PodChaos resource "([^"]*)" with action "([^"]*)" and duration "([^"]*)" selecting pods with label "([^"]*)" in mode "([^"]*)"$`,
		func(name, action, duration, labelStr, mode string) error {
			key, val := parseLabelSelector(labelStr)
			pc := buildPodChaos(name, tc.Namespace, action, key, val, mode, duration, nil)
			if err := tc.Cli.Create(tc.Ctx, pc); err != nil {
				return fmt.Errorf("create PodChaos %q: %w", name, err)
			}
			tc.TrackChaosResource(pc)
			return nil
		})

	ctx.When(`^I apply a PodChaos resource "([^"]*)" with action "([^"]*)" targeting container "([^"]*)" selecting pods with label "([^"]*)" in mode "([^"]*)"$`,
		func(name, action, container, labelStr, mode string) error {
			key, val := parseLabelSelector(labelStr)
			pc := buildPodChaos(name, tc.Namespace, action, key, val, mode, "", []string{container})
			if err := tc.Cli.Create(tc.Ctx, pc); err != nil {
				return fmt.Errorf("create PodChaos %q: %w", name, err)
			}
			tc.TrackChaosResource(pc)
			return nil
		})

	ctx.When(`^I delete the PodChaos resource "([^"]*)"$`, func(name string) error {
		pc := &v1alpha1.PodChaos{}
		pc.Name = name
		pc.Namespace = tc.Namespace
		return tc.Cli.Delete(tc.Ctx, pc)
	})

	ctx.When(`^I pause the PodChaos resource "([^"]*)"$`, func(name string) error {
		pc := &v1alpha1.PodChaos{}
		pc.Name = name
		pc.Namespace = tc.Namespace
		return util.PauseChaos(tc.Ctx, tc.Cli, pc)
	})

	ctx.When(`^I unpause the PodChaos resource "([^"]*)"$`, func(name string) error {
		pc := &v1alpha1.PodChaos{}
		pc.Name = name
		pc.Namespace = tc.Namespace
		return util.UnPauseChaos(tc.Ctx, tc.Cli, pc)
	})

	ctx.Then(`^the pod "([^"]*)" should be terminated within (\d+) minutes$`,
		func(name string, minutes int) error {
			return wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				_, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).Get(context.TODO(), name, metav1.GetOptions{})
				if err != nil {
					return true, nil
				}
				return false, nil
			})
		})

	ctx.Then(`^the PodChaos "([^"]*)" should enter stopped phase within (\d+) minutes$`,
		func(name string, minutes int) error {
			return waitForPhase(tc, name, v1alpha1.StoppedPhase, time.Duration(minutes)*time.Minute)
		})

	ctx.Then(`^the PodChaos "([^"]*)" should not enter stopped phase within (\d+) seconds$`,
		func(name string, seconds int) error {
			err := waitForPhase(tc, name, v1alpha1.StoppedPhase, time.Duration(seconds)*time.Second)
			if err == wait.ErrWaitTimeout {
				return nil
			}
			if err == nil {
				return fmt.Errorf("PodChaos %q unexpectedly entered stopped phase", name)
			}
			return err
		})

	ctx.Then(`^the PodChaos "([^"]*)" should enter running phase within (\d+) minutes$`,
		func(name string, minutes int) error {
			return waitForPhase(tc, name, v1alpha1.RunningPhase, time.Duration(minutes)*time.Minute)
		})

	ctx.Then(`^at least one pod with label "([^"]*)" should have its container image replaced with the pause image within (\d+) minutes$`,
		func(labelStr string, minutes int) error {
			key, val := parseLabelSelector(labelStr)
			return wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: labels.SelectorFromSet(map[string]string{key: val}).String()}
				pods, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if err != nil || len(pods.Items) == 0 {
					return false, nil
				}
				for _, c := range pods.Items[0].Spec.Containers {
					if c.Image == config.TestConfig.PauseImage {
						return true, nil
					}
				}
				return false, nil
			})
		})

	ctx.Then(`^the pod with label "([^"]*)" should recover its original container image within (\d+) (?:minutes|seconds)$`,
		func(labelStr string, timeout int) error {
			key, val := parseLabelSelector(labelStr)
			return wait.Poll(5*time.Second, time.Duration(timeout)*time.Second, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: labels.SelectorFromSet(map[string]string{key: val}).String()}
				pods, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if err != nil || len(pods.Items) == 0 {
					return false, nil
				}
				for _, c := range pods.Items[0].Spec.Containers {
					if c.Image == config.TestConfig.PauseImage {
						return false, nil
					}
				}
				return true, nil
			})
		})

	ctx.Then(`^the container "([^"]*)" in pods with label "([^"]*)" should have a terminated last state within (\d+) minutes$`,
		func(cn, labelStr string, minutes int) error {
			key, val := parseLabelSelector(labelStr)
			return wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: labels.SelectorFromSet(map[string]string{key: val}).String()}
				pods, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if err != nil || len(pods.Items) != 1 {
					return false, nil
				}
				for _, cs := range pods.Items[0].Status.ContainerStatuses {
					if cs.Name == cn && cs.LastTerminationState.Terminated != nil {
						return true, nil
					}
				}
				return false, nil
			})
		})

	ctx.Then(`^the container "([^"]*)" in pods with label "([^"]*)" should be running and ready within (\d+) minutes$`,
		func(cn, labelStr string, minutes int) error {
			key, val := parseLabelSelector(labelStr)
			return wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: labels.SelectorFromSet(map[string]string{key: val}).String()}
				pods, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if err != nil || len(pods.Items) != 1 {
					return false, nil
				}
				for _, cs := range pods.Items[0].Status.ContainerStatuses {
					if cs.Name == cn && cs.Ready && cs.State.Running != nil {
						return true, nil
					}
				}
				return false, nil
			})
		})

	ctx.Then(`^the container ID of "([^"]*)" should change within (\d+) minutes$`,
		func(cn string, minutes int) error {
			return wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: "app=nginx"}
				pods, err := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if err != nil || len(pods.Items) == 0 {
					return false, nil
				}
				for _, cs := range pods.Items[0].Status.ContainerStatuses {
					if cs.Name == cn {
						return cs.ContainerID != tc.RecordedContainerID, nil
					}
				}
				return false, nil
			})
		})

	ctx.Then(`^the container ID of "([^"]*)" should not change within (\d+) minute$`,
		func(cn string, minutes int) error {
			err := wait.Poll(5*time.Second, time.Duration(minutes)*time.Minute, func() (bool, error) {
				lo := metav1.ListOptions{LabelSelector: "app=nginx"}
				pods, listErr := tc.KubeCli.CoreV1().Pods(tc.Namespace).List(context.TODO(), lo)
				if listErr != nil || len(pods.Items) == 0 {
					return false, nil
				}
				for _, cs := range pods.Items[0].Status.ContainerStatuses {
					if cs.Name == cn {
						return cs.ContainerID != tc.RecordedContainerID, nil
					}
				}
				return false, nil
			})
			if err == wait.ErrWaitTimeout {
				return nil
			}
			if err == nil {
				return fmt.Errorf("container ID changed unexpectedly")
			}
			return err
		})
}

func buildPodChaos(name, ns, action, lk, lv, mode, dur string, cns []string) *v1alpha1.PodChaos {
	pc := &v1alpha1.PodChaos{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		Spec: v1alpha1.PodChaosSpec{
			Action: mapAction(action),
			ContainerSelector: v1alpha1.ContainerSelector{
				PodSelector: v1alpha1.PodSelector{
					Selector: v1alpha1.PodSelectorSpec{
						GenericSelectorSpec: v1alpha1.GenericSelectorSpec{
							Namespaces:     []string{ns},
							LabelSelectors: map[string]string{lk: lv},
						},
					},
					Mode: mapMode(mode),
				},
				ContainerNames: cns,
			},
		},
	}
	if dur != "" {
		pc.Spec.Duration = &dur
	}
	return pc
}

func mapAction(a string) v1alpha1.PodChaosAction {
	switch a {
	case "PodKill", "pod-kill":
		return v1alpha1.PodKillAction
	case "PodFailure", "pod-failure":
		return v1alpha1.PodFailureAction
	case "ContainerKill", "container-kill":
		return v1alpha1.ContainerKillAction
	default:
		return v1alpha1.PodChaosAction(a)
	}
}

func mapMode(m string) v1alpha1.SelectorMode {
	switch m {
	case "one":
		return v1alpha1.OneMode
	case "all":
		return v1alpha1.AllMode
	default:
		return v1alpha1.SelectorMode(m)
	}
}

func waitForPhase(tc *TestContext, name string, phase v1alpha1.DesiredPhase, timeout time.Duration) error {
	key := types.NamespacedName{Namespace: tc.Namespace, Name: name}
	return wait.Poll(1*time.Second, timeout, func() (bool, error) {
		chaos := &v1alpha1.PodChaos{}
		if err := tc.Cli.Get(tc.Ctx, key, chaos); err != nil {
			return false, err
		}
		return chaos.Status.Experiment.DesiredPhase == phase, nil
	})
}
