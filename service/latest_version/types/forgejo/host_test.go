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

// Package forgejo provides a Forgejo-based lookup type.
package forgejo

import (
	"testing"

	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

func TestLookup_ParseHost(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		want     string
		errRegex string
	}{
		{
			name:     "valid/scheme and host",
			host:     "https://codeberg.org",
			want:     "https://codeberg.org",
			errRegex: `^$`,
		},
		{
			name:     "valid/scheme defaults to https",
			host:     "codeberg.org",
			want:     "https://codeberg.org",
			errRegex: `^$`,
		},
		{
			name:     "valid/http kept",
			host:     "http://forge.example.com",
			want:     "http://forge.example.com",
			errRegex: `^$`,
		},
		{
			name:     "valid/port kept",
			host:     "https://forge.example.com:3000",
			want:     "https://forge.example.com:3000",
			errRegex: `^$`,
		},
		{
			name:     "valid/sub-path kept",
			host:     "https://example.com/git",
			want:     "https://example.com/git",
			errRegex: `^$`,
		},
		{
			name:     "valid/trailing slash trimmed",
			host:     "https://example.com/git/",
			want:     "https://example.com/git",
			errRegex: `^$`,
		},
		{
			name:     "valid/query param dropped",
			host:     "https://example.com/git?a=b#c",
			want:     "https://example.com/git",
			errRegex: `^$`,
		},
		{
			name:     "valid/environment variables expanded",
			host:     "https://${ARGUS_TEST_FORGEJO_HOST}",
			want:     "https://forge.from-env.example.com",
			errRegex: `^$`,
		},
		{
			name:     "invalid/unparseable",
			host:     "https://exa mple.com",
			errRegex: `^invalid host "https://exa mple.com":`,
		},
	}

	t.Setenv("ARGUS_TEST_FORGEJO_HOST", "forge.from-env.example.com")

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			lookup := Lookup{Host: tc.host}

			got, err := lookup.parseHost()
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if err != nil {
				return
			}

			if g, w := got.String(), tc.want; g != w {
				t.Fatalf("URL.String() mismatch\ngot:  %q\nwant: %q", g, w)
			}
		})
	}
}

func TestParseInstanceURL(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		want     string
		errRegex string
	}{
		{
			name:     "scheme and host",
			address:  "https://codeberg.org",
			want:     "https://codeberg.org",
			errRegex: `^$`,
		},
		{
			name:     "scheme defaults to https",
			address:  "codeberg.org",
			want:     "https://codeberg.org",
			errRegex: `^$`,
		},
		{
			name:     "http kept",
			address:  "http://forge.example.com",
			want:     "http://forge.example.com",
			errRegex: `^$`,
		},
		{
			name:     "port and sub-path kept",
			address:  "https://forge.example.com:3000/git",
			want:     "https://forge.example.com:3000/git",
			errRegex: `^$`,
		},
		{
			name:     "trailing slash trimmed, so a request path gains no '//'",
			address:  "https://example.com/git/",
			want:     "https://example.com/git",
			errRegex: `^$`,
		},
		{
			name:     "query and fragment dropped",
			address:  "https://example.com/git?a=b#c",
			want:     "https://example.com/git",
			errRegex: `^$`,
		},
		{
			name:     "an empty address gives a URL with no host",
			address:  "",
			want:     "https:",
			errRegex: `^$`,
		},
		{
			name:     "unparseable",
			address:  "https://exa mple.com",
			errRegex: `^parse "https://exa mple.com":`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseInstanceURL(tc.address)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}
			if err != nil {
				return
			}

			if got.String() != tc.want {
				t.Fatalf("URL.String() mismatch\ngot:  %q\nwant: %q", got.String(), tc.want)
			}
		})
	}
}

func TestURLProblem(t *testing.T) {
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{
			name:    "ok/scheme,host",
			address: "https://codeberg.org",
			want:    "",
		},
		{
			name:    "ok/scheme-less",
			address: "codeberg.org",
			want:    "",
		},
		{
			name:    "ok/http",
			address: "http://forge.example.com",
			want:    "",
		},
		{
			name:    "ok/scheme, host, port and sub-path",
			address: "https://forge.example.com:3000/git",
			want:    "",
		},
		{
			name:    "problem/unsupported scheme",
			address: "ftp://codeberg.org",
			want:    "scheme must be http or https",
		},
		{
			name:    "problem/scheme with no hostname",
			address: "https://",
			want:    "no hostname",
		},
		{
			name:    "problem/empty",
			address: "",
			want:    "no hostname",
		},
		{
			name:    "ok/trailing slash, trimmed rather than rejected",
			address: "https://codeberg.org/",
			want:    "",
		},
		{
			name:    "ok/trailing slash on a sub-path",
			address: "https://example.com/git/",
			want:    "",
		},
		{
			name:    "problem/unparseable",
			address: "https://exa mple.com",
			want:    "not a valid URL",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := urlProblem(tc.address)

			if got != tc.want {
				t.Fatalf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestIsPlaintext(t *testing.T) {
	tests := []struct {
		name    string
		address string
		want    bool
	}{
		{
			name:    "plaintext/explicit http",
			address: "http://forge.example.com",
			want:    true,
		},
		{
			name:    "plaintext/http with a port and sub-path",
			address: "http://forge.example.com:3000/git",
			want:    true,
		},
		{
			name:    "plaintext/uppercase scheme",
			address: "HTTP://forge.example.com",
			want:    true,
		},
		{
			name:    "encrypted/empty",
			address: "",
			want:    false,
		},
		{
			name:    "encrypted/explicit https",
			address: "https://codeberg.org",
			want:    false,
		},
		{
			name:    "encrypted/scheme-less defaults to https",
			address: "codeberg.org",
			want:    false,
		},
		{
			name:    "encrypted/unsupported scheme is rejected elsewhere",
			address: "ftp://codeberg.org",
			want:    false,
		},
		{
			name:    "encrypted/unparseable",
			address: "https://exa mple.com",
			want:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := isPlaintext(tc.address)

			if got != tc.want {
				t.Fatalf("mismatch\ngot:  %t\nwant: %t", got, tc.want)
			}
		})
	}
}

func TestLookup_APIURL(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		url      string
		page     int
		want     string
		errRegex string
	}{
		{
			name:     "valid/scheme, host",
			host:     "https://codeberg.org",
			url:      "owner/repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/no scheme defaults to https",
			host:     "codeberg.org",
			url:      "owner/repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/http scheme kept",
			host:     "http://forge.example.com",
			url:      "owner/repo",
			page:     1,
			want:     "http://forge.example.com/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/port honoured",
			host:     "https://forge.example.com:3000",
			url:      "owner/repo",
			page:     1,
			want:     "https://forge.example.com:3000/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/port with no scheme",
			host:     "forge.example.com:3000",
			url:      "owner/repo",
			page:     1,
			want:     "https://forge.example.com:3000/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/sub-path honoured",
			host:     "https://example.com/git",
			url:      "owner/repo",
			page:     1,
			want:     "https://example.com/git/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/scheme, host, port and sub-path together",
			host:     "http://example.com:8080/forge",
			url:      "owner/repo",
			page:     1,
			want:     "http://example.com:8080/forge/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/a crafted repo cannot climb out of the /repos prefix",
			host:     "https://codeberg.org",
			url:      "../..",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/%2E%2E/%2E%2E/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/an extra path segment is escaped, not appended",
			host:     "https://codeberg.org",
			url:      "owner/repo/extra",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/repo%2Fextra/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/owner dot escaped once",
			host:     "https://codeberg.org",
			url:      "./repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/%2E/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/repo dot escaped once",
			host:     "https://codeberg.org",
			url:      "owner/.",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/%2E/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/owner dot-dot escaped once",
			host:     "https://codeberg.org",
			url:      "../repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/%2E%2E/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/repo dot-dot escaped once",
			host:     "https://codeberg.org",
			url:      "owner/..",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/%2E%2E/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/owner space escaped once",
			host:     "https://codeberg.org",
			url:      "a b/repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/a%20b/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/repo space escaped once",
			host:     "https://codeberg.org",
			url:      "owner/a b",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/a%20b/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "escaping/escaped sub-path kept as is",
			host:     "https://example.com/my%20git%2Fx",
			url:      "owner/repo",
			page:     1,
			want:     "https://example.com/my%20git%2Fx/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/page 0 treated as the first page",
			host:     "https://codeberg.org",
			url:      "owner/repo",
			page:     0,
			want:     "https://codeberg.org/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/page 1 treated as the first page",
			host:     "https://codeberg.org",
			url:      "owner/repo",
			page:     1,
			want:     "https://codeberg.org/api/v1/repos/owner/repo/releases?limit=50",
			errRegex: `^$`,
		},
		{
			name:     "valid/page 2 requested by number",
			host:     "https://codeberg.org",
			url:      "owner/repo",
			page:     2,
			want:     "https://codeberg.org/api/v1/repos/owner/repo/releases?limit=50&page=2",
			errRegex: `^$`,
		},
		{
			name:     "invalid/unparseable",
			host:     "https://exa mple.com",
			url:      "owner/repo",
			page:     1,
			errRegex: `^invalid host "https://exa mple.com":`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			lookup := Lookup{
				Host: tc.host,
				URL:  tc.url,
			}

			got, err := lookup.apiURL(endpointReleases, tc.page)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.errRegex)
			}

			if got != tc.want {
				t.Fatalf("URL mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}

			if lookup.Host != tc.host {
				t.Fatalf("Lookup.Host mismatch\ngot:  %q\nwant: %q", lookup.Host, tc.host)
			}

			if lookup.URL != tc.url {
				t.Fatalf("Lookup.URL mismatch\ngot:  %q\nwant: %q", lookup.URL, tc.url)
			}
		})
	}
}
