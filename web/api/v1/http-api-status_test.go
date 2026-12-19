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

package v1

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/release-argus/Argus/config"
	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/util"
)

func TestHTTP_HTTPWebSocketToken(t *testing.T) {
	file := t.Name() + ".yml"
	api := testAPI(t, file)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ws-token", nil)
	w := httptest.NewRecorder()
	api.httpWebSocketToken(w, req)
	resp := w.Result()
	t.Cleanup(func() { _ = resp.Body.Close() })

	// No token needed without Basic Auth.
	if got, want := resp.StatusCode, http.StatusNoContent; got != want {
		t.Errorf("status code mismatch\ngot:  %d - %q\nwant: %d", got, w.Body.String(), want)
	}
}

func TestAPI_HTTPTableDefaults(t *testing.T) {
	cfg := config.Config{}
	cfg.Settings.HardDefaults.Web.Dashboard.Table.HiddenColumns = []string{"name"}
	cfg.Settings.Web.Dashboard.Table.ColumnOrder = []string{"id", "icon"}
	api, _ := NewAPI(&cfg)
	api.SetupRoutesAPI()

	w := httptest.NewRecorder()
	api.BaseRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ui/table-defaults", nil))
	if got, want := w.Code, http.StatusOK; got != want {
		t.Fatalf("status mismatch: got %d, want %d: %s", got, want, w.Body.String())
	}
	if got, want := w.Body.String(), `{"column_order":["id","icon"],"hidden_columns":["name"]}`; strings.TrimSpace(got) != want {
		t.Errorf("response mismatch: got %s, want %s", got, want)
	}
}

func TestAPI_HTTPTableDefaults__empty(t *testing.T) {
	for _, tc := range []struct {
		name  string
		table config.WebTableSettings
		want  string
	}{
		{name: "unset", want: `{}`},
		{name: "explicit empty", table: config.WebTableSettings{
			ColumnOrder: []string{}, HiddenColumns: []string{},
		}, want: `{"column_order":[],"hidden_columns":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Config{}
			cfg.Settings.Web.Dashboard.Table = tc.table
			api, _ := NewAPI(&cfg)
			api.SetupRoutesAPI()
			w := httptest.NewRecorder()
			api.BaseRouter.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ui/table-defaults", nil))
			if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != tc.want {
				t.Fatalf("got status %d, body %s; want 200, %s", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}

func TestAPI_HTTPTableDefaults__auth(t *testing.T) {
	api, deps, _ := testAuthServer(t, t.Name()+".yml")
	api.Config.Settings.Web.Dashboard.Table.ColumnOrder = []string{"state", "id"}
	createAuthUser(t, deps, "no-grants", "user-password")
	cookie := loginCookie(t, api, "no-grants", "user-password")

	for _, tc := range []struct {
		name   string
		path   string
		cookie *http.Cookie
		want   int
	}{
		{name: "unauthenticated", path: "/api/v1/ui/table-defaults", want: http.StatusUnauthorized},
		{name: "no config permission", path: "/api/v1/config", cookie: cookie, want: http.StatusForbidden},
		{name: "defaults available without config permission", path: "/api/v1/ui/table-defaults", cookie: cookie, want: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := serveAuth(api, authedRequest(http.MethodGet, tc.path, "", tc.cookie))
			if got := w.Code; got != tc.want {
				t.Fatalf("status mismatch: got %d, want %d: %s", got, tc.want, w.Body.String())
			}
			if tc.want == http.StatusOK && strings.TrimSpace(w.Body.String()) != `{"column_order":["state","id"]}` {
				t.Errorf("unexpected response: %s", w.Body.String())
			}
		})
	}
}

func TestHTTP_HTTPWebSocketToken__authGated(t *testing.T) {
	cfg := config.Config{}
	cfg.Settings.Web.BasicAuth = &config.WebSettingsBasicAuth{
		Username: "test", Password: "123",
	}
	cfg.Settings.Web.BasicAuth.CheckValues()
	api, _ := NewAPI(&cfg)
	// Routed through SetupRoutesAPI so "/api/v1/ws-token" sits behind the basic-auth middleware.
	api.SetupRoutesAPI()
	ts := httptest.NewServer(api.BaseRouter)
	t.Cleanup(ts.Close)

	tokenURL := ts.URL + "/api/v1/ws-token"

	tests := []struct {
		name             string
		authHeader       string // Raw "Authorization" header value ("" to omit it).
		wantUnauthorized bool
	}{
		{
			name:             "rejects request without basic auth",
			authHeader:       "",
			wantUnauthorized: true,
		},
		{
			name:             "rejects request with invalid basic auth",
			authHeader:       "Basic dGVzdDp3cm9uZw==", // "test:wrong".
			wantUnauthorized: true,
		},
		{
			name:             "issues a token with valid basic auth",
			authHeader:       "Basic dGVzdDoxMjM=", // "test:123".
			wantUnauthorized: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req, err := http.NewRequest(http.MethodGet, tokenURL, nil)
			if err != nil {
				t.Fatalf("http.NewRequest() failed: %v", err)
			}
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Client.Do() failed: %v", err)
			}
			t.Cleanup(func() { _ = resp.Body.Close() })
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("io.ReadAll() failed: %v", err)
			}

			wantStatusCode := http.StatusOK
			if tc.wantUnauthorized {
				wantStatusCode = http.StatusUnauthorized
			}

			if got, want := resp.StatusCode, wantStatusCode; got != want {
				t.Fatalf("status code mismatch\ngot:  %d - %q\nwant: %d", got, data, want)
			}
			// Rejected requests carry no token body to validate.
			if tc.wantUnauthorized {
				return
			}

			bodyRegex := fmt.Sprintf(`{"token":"[a-z0-9]{%d}"}`+"\n$", webSocketTokenLength)
			if got := string(data); !util.RegexCheck(bodyRegex, got) {
				t.Errorf("body mismatch\ngot:  %q\nwant: %q", got, bodyRegex)
			}
			var tokenResp struct {
				Token string `json:"token"`
			}
			if err := decode.Unmarshal("json", data, &tokenResp); err != nil {
				t.Fatalf("decode.Unmarshal() failed: %v", err)
			}
			if !api.wsTokens.Validate(tokenResp.Token) {
				t.Errorf(
					"webSocketTokenStore.Validate(%q) mismatch\ngot:  false\nwant: true",
					tokenResp.Token,
				)
			}
		})
	}
}

func TestHTTP_HTTPRuntimeInfo(t *testing.T) {
	file := t.Name() + ".yml"
	api := testAPI(t, file)
	bodyRegex := test.TrimJSON(`
		{
			"start_time":"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}[^"]*",
			"cwd":"[^"]+",
			"goroutines":[0-9]+,
			"GOMAXPROCS":[0-9]+
		}`,
	) + "\n$"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/status/runtime", nil)
	w := httptest.NewRecorder()
	api.httpRuntimeInfo(w, req)
	resp := w.Result()
	t.Cleanup(func() { _ = resp.Body.Close() })

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("io.ReadAll() failed: %v", err)
	}
	if got := string(data); !util.RegexCheck(bodyRegex, got) {
		t.Errorf("body mismatch\ngot:  %q\nwant: %q", got, bodyRegex)
	}
}
