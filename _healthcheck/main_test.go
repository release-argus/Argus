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

package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"

	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

func TestRun(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	t.Cleanup(server.Close)
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	t.Cleanup(tlsServer.Close)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() failed: %v", err)
	}
	closedAddr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("Listener.Close() failed: %v", err)
	}

	tests := []struct {
		name     string
		args     []string
		errRegex string
	}{
		{
			name:     "missing arguments",
			args:     []string{},
			errRegex: `^expected URL as command-line argument$`,
		},
		{
			name: "unreachable URL",
			args: []string{"http://" + closedAddr},
			errRegex: test.TrimYAML(`
				^error:
					Get "http://` + regexp.QuoteMeta(closedAddr) + `":
						dial tcp ` + regexp.QuoteMeta(closedAddr) + `:
							connect:
								connection refused$`,
			),
		},
		{
			name:     "valid URL",
			args:     []string{server.URL},
			errRegex: `^$`,
		},
		{
			name:     "valid URL/self-signed certificate",
			args:     []string{tlsServer.URL},
			errRegex: `^$`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := run(tc.args)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Errorf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
		})
	}
}

func TestMain__exit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	t.Cleanup(server.Close)

	tests := []struct {
		name       string
		args       []string
		wantExit   bool
		wantCode   int
		wantStderr string
	}{
		{
			name:       "missing arguments",
			args:       []string{},
			wantExit:   true,
			wantCode:   1,
			wantStderr: "expected URL as command-line argument",
		},
		{
			name:       "valid URL",
			args:       []string{server.URL},
			wantExit:   false,
			wantStderr: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: swaps os.Args, exit and stderr.

			argsHad, exitHad, stderrHad := os.Args, exit, stderr
			t.Cleanup(func() { os.Args, exit, stderr = argsHad, exitHad, stderrHad })

			os.Args = append([]string{"healthcheck"}, tc.args...)
			var exited bool
			var code int
			exit = func(c int) {
				exited = true
				code = c
			}
			var buf bytes.Buffer
			stderr = &buf

			main()

			if exited != tc.wantExit {
				t.Fatalf("exited mismatch\ngot:  %t\nwant: %t", exited, tc.wantExit)
			}
			if exited && code != tc.wantCode {
				t.Errorf("exit code mismatch\ngot:  %d\nwant: %d", code, tc.wantCode)
			}
			if got := buf.String(); got != tc.wantStderr {
				t.Errorf("stderr mismatch\ngot:  %q\nwant: %q", got, tc.wantStderr)
			}
		})
	}
}
