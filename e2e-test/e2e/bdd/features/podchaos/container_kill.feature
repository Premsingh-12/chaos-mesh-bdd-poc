# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@podchaos @container-kill
Feature: PodChaos Container Kill
  As a Chaos Mesh user
  I want to inject container-kill chaos into specific containers
  So that I can verify my application's resilience to individual container termination

  Background:
    Given a Kubernetes namespace for the test

  Scenario: Container kill once then delete the chaos resource
    Given a running nginx deployment "nginx" with 1 replica and label "app=nginx"
    When I apply a PodChaos resource "nginx-container-kill" with action "ContainerKill" targeting container "nginx" selecting pods with label "app=nginx" in mode "one"
    Then the container "nginx" in pods with label "app=nginx" should have a terminated last state within 5 minutes
    When I delete the PodChaos resource "nginx-container-kill"
    Then the container "nginx" in pods with label "app=nginx" should be running and ready within 5 minutes

  Scenario: Container kill with pause then unpause lifecycle
    Given a running nginx deployment "nginx" with 1 replica and label "app=nginx"
    And I record the container ID of "nginx" in pods with label "app=nginx"
    When I apply a PodChaos resource "nginx-container-kill" with action "ContainerKill" targeting container "nginx" selecting pods with label "app=nginx" in mode "one"
    Then the container ID of "nginx" should change within 5 minutes
    When I pause the PodChaos resource "nginx-container-kill"
    Then the PodChaos "nginx-container-kill" should not enter stopped phase within 10 seconds
    And I record the container ID of "nginx" in pods with label "app=nginx"
    Then the container ID of "nginx" should not change within 1 minute
    When I unpause the PodChaos resource "nginx-container-kill"
    Then the PodChaos "nginx-container-kill" should enter running phase within 5 minutes
