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

package file

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	logtest "github.com/release-argus/Argus/internal/test/log"
	"github.com/release-argus/Argus/service/deployed_version/types/base"
	opt "github.com/release-argus/Argus/service/option"
	opttest "github.com/release-argus/Argus/service/option/test"
	statustest "github.com/release-argus/Argus/service/status/test"
)

// allowedDir is the package's only file_read_paths entry.
var allowedDir string

func TestMain(m *testing.M) {
	logtest.InitLog()

	dir, err := os.MkdirTemp("", "argus-dv-file-")
	if err != nil {
		fmt.Println("os.MkdirTemp() failed:", err)
		os.Exit(1)
	}
	allowedDir = dir
	if err := fileaccess.SetAllowedPaths([]string{allowedDir}); err != nil {
		fmt.Println("fileaccess.SetAllowedPaths() failed:", err)
		os.Exit(1)
	}

	exitCode := m.Run()

	_ = os.RemoveAll(allowedDir)
	if len(logx.ExitCodeChannel()) > 0 {
		fmt.Println("exit code channel not empty")
		exitCode = 1
	}

	os.Exit(exitCode)
}

func testLookup(t *testing.T, content string) *Lookup {
	t.Helper()

	dvCfg := plainDefaultsConfig()
	optCfg := opttest.PlainDefaultsConfig()
	options, err := opt.Decode("yaml", []byte("semantic_versioning: true"), optCfg)
	if err != nil {
		t.Fatalf("opt.Decode() failed: %v", err)
	}
	svcStatus, _ := statustest.New("yaml", nil)
	svcStatus.ServiceInfo.ID = "file-testLookup"

	dir, err := os.MkdirTemp(allowedDir, "")
	if err != nil {
		t.Fatalf("os.MkdirTemp() failed: %v", err)
	}
	path := filepath.Join(dir, "VERSION")
	test.WriteFile(t, path, content)

	lookup, err := Decode(
		"yaml", []byte("path: "+path),
		options,
		svcStatus,
		dvCfg,
	)
	if err != nil {
		t.Fatalf("Decode() failed: %v", err)
	}

	return lookup
}

// plainDefaultsConfig returns plain defaults and hardDefaults.
func plainDefaultsConfig() base.DefaultsConfig {
	hardDefaults := &base.Defaults{Options: &opt.Defaults{}}
	hardDefaults.Default()
	hardDefaults.Options.Default()

	return base.DefaultsConfig{
		Soft: &base.Defaults{Options: &opt.Defaults{}},
		Hard: hardDefaults,
	}
}
