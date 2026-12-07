// Copyright [2026] [Argus]
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build unit

// Package base provides the base struct for deployed_version lookups.
package base

import (
	"testing"
	"time"

	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/service/dashboard"
	opt "github.com/release-argus/Argus/service/option"
	opttest "github.com/release-argus/Argus/service/option/test"
	"github.com/release-argus/Argus/service/status"
)

func TestLookup_HandleNewVersion(t *testing.T) {
	dvCfg := plainDefaultsConfig()
	optCfg := opttest.PlainDefaultsConfig()

	type versions struct {
		initialLatestVersion, initialDeployedVersion string
		newVersion, releaseDate                      string
	}

	tests := []struct {
		name          string
		versions      versions
		wantAnnounces int
	}{
		{
			name: "first version found/no deployed version",
			versions: versions{
				initialLatestVersion:   "",
				initialDeployedVersion: "",
				newVersion:             "1.0.0",
				releaseDate:            "2024-01-01",
			},
			wantAnnounces: 1,
		},
		{
			name: "first version found/have newer deployed version",
			versions: versions{
				initialLatestVersion:   "",
				initialDeployedVersion: "1.0.1",
				newVersion:             "1.0.0",
				releaseDate:            "2024-01-01",
			},
			wantAnnounces: 1,
		},
		{
			name: "first version found/have older deployed version",
			versions: versions{
				initialLatestVersion:   "",
				initialDeployedVersion: "0.9.0",
				newVersion:             "1.0.0",
				releaseDate:            "2024-01-01",
			},
			wantAnnounces: 1,
		},
		{
			name: "new version found",
			versions: versions{
				initialLatestVersion:   "1.0.0",
				initialDeployedVersion: "1.0.0",
				newVersion:             "1.1.0",
				releaseDate:            "2024-02-01",
			},
			wantAnnounces: 1,
		},
		{
			name: "same version found - shouldn't occur in practice",
			versions: versions{
				initialLatestVersion:   "1.0.0",
				initialDeployedVersion: "1.0.0",
				newVersion:             "1.0.0",
				releaseDate:            "2024-01-01",
			},
			wantAnnounces: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			logFrom := logx.LogFrom{Primary: "TestLookup_HandleNewVersion", Secondary: tc.name}
			lookup := &Lookup{
				Status: &status.Status{},
			}
			lookup.Status.AnnounceChannel = make(chan []byte, 2)
			lookup.Status.Init(
				0, 0, 0,
				status.ServiceInfo{
					ID: tc.name,
				},
				&dashboard.Options{},
			)
			lookup.Status.SetLatestVersion(tc.versions.initialLatestVersion, "", false)
			lookup.Status.SetDeployedVersion(tc.versions.initialDeployedVersion, "", false)
			lookup.Options = opttest.PlainOptions(optCfg)
			lookup.Defaults = dvCfg.Soft
			lookup.HardDefaults = dvCfg.Hard

			lookup.HandleNewVersion(
				tc.versions.newVersion,
				tc.versions.releaseDate,
				true,
				true,
				logFrom,
			)

			if gotAnnounces := len(lookup.Status.AnnounceChannel); gotAnnounces != tc.wantAnnounces {
				t.Errorf(
					"Status.AnnounceChannel message count mismatch\ngot:  %d\nwant: %d",
					gotAnnounces, tc.wantAnnounces,
				)
			}

			if got := lookup.Status.LatestVersion(); got != tc.versions.initialLatestVersion {
				t.Errorf(
					"Status.LatestVersion() mismatch\ngot:  %q\nwant: %q",
					got, tc.versions.initialLatestVersion,
				)
			}

			if got := lookup.Status.DeployedVersion(); got != tc.versions.newVersion {
				t.Errorf(
					"Status.DeployedVersion() mismatch\ngot:  %q\nwant: %q",
					got, tc.versions.newVersion,
				)
			}
		})
	}
}

// queryCounter is a lookup that counts its queries, and has its service deleted after deleteAfter.
type queryCounter struct {
	lookupImpl
	queries, deleteAfter int
}

func (l *queryCounter) Query(bool, logx.LogFrom) error {
	l.queries++
	if l.queries == l.deleteAfter {
		l.Status.SetDeleting()
	}
	return nil
}

// trackWithin runs Track(l), failing if it doesn't return within 10s.
func trackWithin(t *testing.T, l Interface) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		Track(l)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Track() didn't return within 10s")
	}
}

func TestTrack(t *testing.T) {
	interval := 10 * time.Millisecond
	options, err := opt.Decode(
		"yaml", []byte("interval: "+interval.String()),
		opttest.PlainDefaultsConfig(),
	)
	if err != nil {
		t.Fatalf("opt.Decode() failed: %v", err)
	}
	lookup := &queryCounter{
		lookupImpl:  lookupImpl{Lookup: Lookup{Options: options, Status: &status.Status{}}},
		deleteAfter: 3,
	}

	start := time.Now()
	trackWithin(t, lookup)
	elapsed := time.Since(start)

	if got, want := lookup.queries, 3; got != want {
		t.Errorf("queryCounter.queries mismatch\ngot:  %d\nwant: %d", got, want)
	}
	if want := 3 * interval; elapsed < want {
		t.Errorf("elapsed time mismatch\ngot:  %s\nwant: >= %s", elapsed, want)
	}
}

func TestTrack__deleting(t *testing.T) {
	lookup := &queryCounter{lookupImpl: lookupImpl{Lookup: Lookup{Status: &status.Status{}}}}
	lookup.Status.SetDeleting()

	trackWithin(t, lookup)

	if got, want := lookup.queries, 0; got != want {
		t.Errorf("queryCounter.queries mismatch\ngot:  %d\nwant: %d", got, want)
	}
}
