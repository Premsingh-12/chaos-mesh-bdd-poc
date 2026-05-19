# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@podchaos @pod-kill
Feature: PodChaos Pod Kill
  As a Chaos Mesh user
  I want to inject pod-kill chaos into my Kubernetes workloads
  So that I can verify my application's resilience to pod termination

  Background:
    Given a Kubernetes namespace for the test

  Scenario: Pod kill once then delete the chaos resource
    Given a running nginx pod "nginx" with label "app=nginx"
    When I apply a PodChaos resource "nginx-kill" with action "PodKill" selecting pods with label "app=nginx" in mode "one"
    Then the pod "nginx" should be terminated within 5 minutes
    When I delete the PodChaos resource "nginx-kill"
    Then the chaos resource "nginx-kill" should be removed

  Scenario: Pod kill with pause and unpause lifecycle
    Given a running nginx deployment "nginx" with 3 replicas and label "app=nginx"
    And I record the current pod UIDs for label "app=nginx"
    When I apply a PodChaos resource "nginx-kill" with action "PodKill" selecting pods with label "app=nginx" in mode "one"
    Then at least one pod UID should change within 5 minutes
    When I pause the PodChaos resource "nginx-kill"
    Then the PodChaos "nginx-kill" should not enter stopped phase within 5 seconds
    And I record the current pod UIDs for label "app=nginx"
    Then no pod UIDs should change within 1 minute
