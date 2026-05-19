# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@networkchaos @network-delay
Feature: NetworkChaos Network Delay
  As a Chaos Mesh user
  I want to inject network delay chaos between pod groups
  So that I can verify my application's resilience to increased network latency

  Background:
    Given a Kubernetes namespace for the test
    And 4 running network-peer deployments with partition labels
    And all network peers are reachable with no blocked or slow pairs

  Scenario: Normal delay chaos from peer-0 to all (no target, direction: to)
    When I apply a NetworkChaos delay "network-chaos-1" from label "app=network-peer-0" with no target direction "to" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    Then network probing should show 0 blocked pairs and slow pairs [[0,1],[0,2],[0,3]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Delay chaos from peer-0 to peer-1 (targeted, direction: to)
    When I apply a NetworkChaos delay "network-chaos-1" from label "app=network-peer-0" to label "app=network-peer-1" direction "to" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    Then network probing should show 0 blocked pairs and slow pairs [[0,1]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Delay chaos from peer-0 to even partition (targeted, direction: to)
    When I apply a NetworkChaos delay "network-chaos-2" from label "app=network-peer-0" to label "partition=0" direction "to" mode "one/all" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    Then network probing should show 0 blocked pairs and slow pairs [[0,2]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-2"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Stacked delay chaos (even partition + targeted peer-1)
    When I apply a NetworkChaos delay "network-chaos-2" from label "app=network-peer-0" to label "partition=0" direction "to" mode "one/all" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    And I apply a NetworkChaos delay "network-chaos-1" from label "app=network-peer-0" to label "app=network-peer-1" direction "to" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    Then network probing should show 0 blocked pairs and slow pairs [[0,1],[0,2]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and slow pairs [[0,2]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-2"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Complicate netem chaos with delay, loss, duplicate, and corrupt
    When I apply a NetworkChaos delay "network-chaos-3" from label "app=network-peer-0" with no target direction "to" with latency "200ms" jitter "0ms" correlation "25" and loss "25" duplicate "25" corrupt "25" and duration "9m"
    Then network probing should show 0 blocked pairs and slow pairs [[0,1],[0,2],[0,3]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-3"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Both direction delay chaos from peer-0 to even partition
    When I apply a NetworkChaos delay "network-chaos-4" from label "app=network-peer-0" to label "partition=0" direction "both" mode "one/all" with latency "200ms" jitter "0ms" correlation "25" and duration "9m"
    Then bidirectional network probing should show 0 blocked pairs and slow pairs [[0,2],[2,0]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-4"
    Then bidirectional network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds
