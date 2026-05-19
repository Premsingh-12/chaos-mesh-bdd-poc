# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@networkchaos @network-partition
Feature: NetworkChaos Network Partition
  As a Chaos Mesh user
  I want to inject network partition chaos between pod groups
  So that I can verify my application's resilience to network segmentation

  Background:
    Given a Kubernetes namespace for the test
    And 4 running network-peer deployments with partition labels
    And all network peers are reachable with no blocked or slow pairs

  Scenario: Forbid host network injection
    Given a running network-peer deployment "network-peer-4" with hostNetwork enabled and partition label "0"
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-4" to label "app=network-peer-1" direction "to" mode "one/one" with duration "9m"
    Then the chaos record for "network-peer-4" should not reach injected phase within 1 minute
    And the NetworkChaos "network-chaos-1" desired phase should be "Running"

  Scenario: Partition from peer-0 to peer-1 (direction: to)
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-0" to label "app=network-peer-1" direction "to" mode "one/one" with duration "9m"
    Then network probing should show blocked pairs [[0,1]] and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Partition between peer-0 and peer-1 (direction: both)
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-0" to label "app=network-peer-1" direction "both" mode "one/one" with duration "9m"
    Then network probing should show blocked pairs [[0,1],[1,0]] and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Partition from peer-1 to peer-0 (direction: from)
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-0" to label "app=network-peer-1" direction "from" mode "one/one" with duration "9m"
    Then network probing should show blocked pairs [[1,0]] and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Partition by partition label (direction: both, target partition "1")
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-0" to label "partition=1" direction "both" mode "one/all" with duration "9m"
    Then network probing should show blocked pairs [[0,1],[1,0],[0,3],[3,0]] and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Multiple overlapping network partitions on peer-0
    When I apply a NetworkChaos partition "network-chaos-1" from label "app=network-peer-0" to label "partition=1" direction "both" mode "one/all" with duration "9m"
    And I apply a NetworkChaos partition "network-chaos-2" from label "app=network-peer-0" to label "partition=0" direction "to" mode "one/all" with duration "9m"
    Then network probing should show blocked pairs [[0,1],[1,0],[0,2],[0,3],[3,0]] and 0 slow pairs within 30 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    And I delete the NetworkChaos resource "network-chaos-2"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Partition from peer-0 to all (no target specified, direction: to)
    When I apply a NetworkChaos partition "network-chaos-without-target" from label "app=network-peer-0" with no target direction "to" mode "one/all" with duration "9m"
    Then network probing should show blocked pairs [[0,1],[0,2],[0,3]] and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-without-target"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds

  Scenario: Partition from all to peer-0 (no target specified, direction: from)
    When I apply a NetworkChaos partition "network-chaos-without-target" from label "app=network-peer-0" with no target direction "from" mode "one/all" with duration "9m"
    Then bidirectional network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-without-target"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds
