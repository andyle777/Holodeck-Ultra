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

package utils

import (
	"net/url"
	"os"
	"testing"

	"github.com/NVIDIA/holodeck/pkg/testutil"
)

// TestMain runs this package's tests in a child process that cannot reach
// real AWS credentials: some of these tests construct real AWS clients, and
// they must never reach a real account, whatever credentials the machine has.
func TestMain(m *testing.M) { os.Exit(testutil.RunAWSIsolated(m)) }

// TestAWSIsolation fails unless the AWS isolation from TestMain is in effect.
func TestAWSIsolation(t *testing.T) { testutil.RequireAWSIsolation(t) }

// TestIPLookupHostsExemptionStaysEmpty pins that testutil's NO_PROXY
// exemption no longer covers the hosts GetIPAddress calls: tests inject a
// caller-IP resolver instead of reaching the real IP-echo services
// (NVIDIA/holodeck#958). If a host is ever added back to the exemption,
// this test fails and names it.
func TestIPLookupHostsExemptionStaysEmpty(t *testing.T) {
	exempt := testutil.IPLookupHosts()
	for _, s := range DefaultIPServices() {
		u, err := url.Parse(s.URL)
		if err != nil {
			t.Fatalf("parse %q: %v", s.URL, err)
		}
		for _, h := range exempt {
			if h == u.Hostname() {
				t.Fatalf("testutil.IPLookupHosts() exempts IP lookup host %q", h)
			}
		}
	}
	if len(exempt) != 0 {
		t.Fatalf("testutil.IPLookupHosts() = %v, want no exemptions", exempt)
	}
}
