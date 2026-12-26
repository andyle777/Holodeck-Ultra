/*
 * Copyright (c) 2026, NVIDIA CORPORATION.  All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package cleanup_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	elbv2types "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/holodeck/internal/aws/awsfake"
)

// TestCleanupVPCDeletesLoadBalancerListenersAndTargetGroups: for a VPC
// with a load balancer, the cleaner built over the awsfake clients (as
// newTestCleaner / fakeClients wire them, including WithELBv2Client)
// deletes the load balancer's listeners, its target groups and the load
// balancer itself through the fake ELBv2 client, leaving none of them in
// the fake store. The other run's environment stays intact.
// Mutation: build the cleaner without the fake ELBv2 client -> the real
// ELBv2 client finds nothing in the fake store, no delete is recorded
// and the load balancer, listener and target group stay -> RED.
func TestCleanupVPCDeletesLoadBalancerListenersAndTargetGroups(t *testing.T) {
	// No t.Parallel: newSweepCleaner sets GITHUB_TOKEN with t.Setenv.
	ctx := t.Context()
	f := awsfake.New()
	env, foreign := seedSweep(t, f, nil)
	owned := sweepTags(mainEnvName, "1")

	lbARN := createLoadBalancer(t, f, env, "ci-main-nlb", owned)
	tg, err := f.ELBv2.CreateTargetGroup(ctx, &elasticloadbalancingv2.CreateTargetGroupInput{
		Name: aws.String("ci-main-tg"), VpcId: aws.String(env.vpc), Tags: elbv2Tags(owned),
	})
	require.NoError(t, err)
	tgARN := aws.ToString(tg.TargetGroups[0].TargetGroupArn)
	listener, err := f.ELBv2.CreateListener(ctx, &elasticloadbalancingv2.CreateListenerInput{
		LoadBalancerArn: aws.String(lbARN),
		DefaultActions: []elbv2types.Action{{
			Type: elbv2types.ActionTypeEnumForward, TargetGroupArn: aws.String(tgARN),
		}},
	})
	require.NoError(t, err)
	listenerARN := aws.ToString(listener.Listeners[0].ListenerArn)
	require.Contains(t, f.Store.LoadBalancers, lbARN)
	require.Contains(t, f.Store.TargetGroups, tgARN)
	require.Contains(t, f.Store.Listeners, listenerARN)

	c := newSweepCleaner(t, f, serveGitHub(t, finishedRun()))

	require.NoError(t, c.CleanupVPC(ctx, env.vpc))

	assert.Equal(t, []string{lbARN}, inputIDs(f, "DeleteLoadBalancer",
		func(in *elasticloadbalancingv2.DeleteLoadBalancerInput) *string { return in.LoadBalancerArn }))
	assert.Equal(t, []string{listenerARN}, inputIDs(f, "DeleteListener",
		func(in *elasticloadbalancingv2.DeleteListenerInput) *string { return in.ListenerArn }))
	assert.Equal(t, []string{tgARN}, inputIDs(f, "DeleteTargetGroup",
		func(in *elasticloadbalancingv2.DeleteTargetGroupInput) *string { return in.TargetGroupArn }))
	assert.NotContains(t, f.Store.LoadBalancers, lbARN)
	assert.NotContains(t, f.Store.TargetGroups, tgARN)
	assert.NotContains(t, f.Store.Listeners, listenerARN)
	assert.Empty(t, f.Store.LoadBalancers)
	assert.Empty(t, f.Store.TargetGroups)
	assert.Empty(t, f.Store.Listeners)
	assert.NotContains(t, f.Store.Vpcs, env.vpc)
	requireIntact(t, f, foreign)
}
