# Copyright 2025 Chaos Mesh Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0

@networkchaos @peers-crossover
Feature: NetworkChaos Peers Crossover
  As a Chaos Mesh user
  I want to inject network delay chaos between two partition groups
  So that I can verify that peers within the same source/target group are NOT affected

  This test validates the fix for https://github.com/chaos-mesh/chaos-mesh/issues/1450
  where setting source=[A,B], target=[C,D], direction=both would incorrectly
  also affect the connection between A and B.

  Background:
    Given a Kubernetes namespace for the test
    And 4 running network-peer deployments with partition labels
    And all network peers are reachable with no blocked or slow pairs

  Scenario: Delay between partition-0 and partition-1 does not affect intra-partition peers
    When I apply a NetworkChaos delay "network-chaos-1" from label "partition=0" to label "partition=1" direction "both" mode "all/all" with latency "200ms" jitter "0ms" correlation "25" and no duration
    Then network probing should show 0 blocked pairs and slow pairs [[0,1],[0,3],[1,2],[2,3]] within 15 seconds
    When I delete the NetworkChaos resource "network-chaos-1"
    Then network probing should show 0 blocked pairs and 0 slow pairs within 15 seconds
