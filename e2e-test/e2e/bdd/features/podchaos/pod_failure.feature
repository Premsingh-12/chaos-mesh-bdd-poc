# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@podchaos @pod-failure
Feature: PodChaos Pod Failure
  As a Chaos Mesh user
  I want to inject pod-failure chaos into my Kubernetes workloads
  So that I can verify my application's resilience to pod failures

  Background:
    Given a Kubernetes namespace for the test

  Scenario: Pod failure once then delete the chaos resource
    Given a running timer deployment "timer-pod-failure1" with label "app=timer-pod-failure1"
    When I apply a PodChaos resource "timer-failure1" with action "PodFailure" selecting pods with label "app=timer-pod-failure1" in mode "one"
    Then at least one pod with label "app=timer-pod-failure1" should have its container image replaced with the pause image within 5 minutes
    When I delete the PodChaos resource "timer-failure1"
    Then the pod with label "app=timer-pod-failure1" should recover its original container image within 2 minutes

  Scenario: Pod failure with pause then unpause lifecycle
    Given a running timer deployment "timer-pod-failure2" with label "app=timer-pod-failure2"
    When I apply a PodChaos resource "timer-failure2" with action "PodFailure" and duration "9m" selecting pods with label "app=timer-pod-failure2" in mode "one"
    Then at least one pod with label "app=timer-pod-failure2" should have its container image replaced with the pause image within 5 minutes
    When I pause the PodChaos resource "timer-failure2"
    Then the PodChaos "timer-failure2" should enter stopped phase within 5 minutes
    And the pod with label "app=timer-pod-failure2" should recover its original container image within 30 seconds
    When I unpause the PodChaos resource "timer-failure2"
    Then the PodChaos "timer-failure2" should enter running phase within 5 minutes
    And at least one pod with label "app=timer-pod-failure2" should have its container image replaced with the pause image within 5 minutes
