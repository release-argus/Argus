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

//go:build unit || integration

package web

import (
	"fmt"
	"os"
	"testing"

	dbtype "github.com/release-argus/Argus/db/types"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	logtest "github.com/release-argus/Argus/internal/test/log"
	"github.com/release-argus/Argus/service/dashboard"
	opt "github.com/release-argus/Argus/service/option"
	opttest "github.com/release-argus/Argus/service/option/test"
	"github.com/release-argus/Argus/service/status"
)

func TestMain(m *testing.M) {
	logtest.InitLog()

	exitCode := m.Run()

	if len(logx.ExitCodeChannel()) > 0 {
		fmt.Println("exit code channel not empty")
		exitCode = 1
	}

	os.Exit(exitCode)
}

func testLookup(t *testing.T) *Lookup {
	t.Helper()

	optCfg := opttest.PlainDefaultsConfig()
	options, err := opt.Decode("yaml", []byte("semantic_versioning: true"), optCfg)
	if err != nil {
		t.Fatalf("opt.Decode() failed: %v", err)
	}
	announceChannel := make(chan []byte, 24)
	saveChannel := make(chan bool, 5)
	databaseChannel := make(chan dbtype.Message, 5)
	svcDashboard := &dashboard.Options{
		WebURL: "https://example.com",
	}
	svcStatus := status.New(
		announceChannel, databaseChannel, saveChannel,
		"",
		"", "",
		"", "",
		"",
		svcDashboard,
	)
	svcStatus.Init(
		0, 0, 0,
		status.ServiceInfo{
			ID: "web-testLookup",
		},
		svcDashboard,
	)

	lookup, err := Decode(
		"yaml", []byte(test.TrimYAML(`
			method: GET
			url:    `+test.LookupJSON.URLInvalid+`
			json:   version
		`)),
		options,
		svcStatus,
	)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}
	lookup.SetTypeDefaults(plainTypeDefaults())
	lookup.AllowInvalidCerts = new(true)

	return lookup
}

// plainTypeDefaults returns plain URL-specific defaults and hardDefaults for testing.
func plainTypeDefaults() (defaults, hardDefaults *Defaults) {
	hardDefaults = &Defaults{}
	hardDefaults.Default()

	return &Defaults{}, hardDefaults
}
