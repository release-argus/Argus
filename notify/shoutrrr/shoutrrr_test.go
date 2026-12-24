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

package shoutrrr

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	goshoutrrr "github.com/nicholas-fedor/shoutrrr"
	"github.com/nicholas-fedor/shoutrrr/pkg/router"
	"github.com/nicholas-fedor/shoutrrr/pkg/types"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/internal/test"
	"github.com/release-argus/Argus/service/status"
	serviceinfo "github.com/release-argus/Argus/service/status/info"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

func TestShoutrrr_BuildURL(t *testing.T) {
	tests := []struct {
		name              string
		sType             string
		urlFields, params map[string]string
		want              string
	}{
		{
			name:  "bark/base",
			sType: "bark",
			want:  "bark://:KEY@HOST:8080",
			urlFields: map[string]string{
				"devicekey": "KEY",
				"host":      "HOST",
				"port":      "8080",
			},
		},
		{
			name:  "bark/base + path",
			sType: "bark",
			want:  "bark://:KEY@HOST:8080/shazam",
			urlFields: map[string]string{
				"devicekey": "KEY",
				"host":      "HOST",
				"port":      "8080",
				"path":      "shazam",
			},
		},
		{
			name:  "discord/base",
			sType: "discord",
			want:  "discord://TOKEN@WEBHOOKID",
			urlFields: map[string]string{
				"token":     "TOKEN",
				"webhookid": "WEBHOOKID",
			},
		},
		{
			name:  "discord/base + thread_id",
			sType: "discord",
			want:  "discord://TOKEN@WEBHOOKID?thread_id=1234567890",
			urlFields: map[string]string{
				"token":     "TOKEN",
				"webhookid": "WEBHOOKID",
			},
			params: map[string]string{
				"thread_id": "1234567890",
			},
		},
		{
			name:  "generic/base",
			sType: "generic",
			want:  "generic://HOST",
			urlFields: map[string]string{
				"host": "HOST",
			},
		},
		{
			name:  "generic/base + headers",
			sType: "generic",
			want:  "generic://HOST?@contentType=val2&@fooBar=val1",
			urlFields: map[string]string{
				"host":    "HOST",
				"headers": `{"fooBar":"val1","contentType":"val2"}`,
			},
		},
		{
			name:  "generic/base + json_payload_vars",
			sType: "generic",
			want:  "generic://HOST?$key1=val1",
			urlFields: map[string]string{
				"host":              "HOST",
				"json_payload_vars": `{"key1":"val1"}`,
			},
		},
		{
			name:  "generic/base + query_vars",
			sType: "generic",
			want:  "generic://HOST?foo=bar",
			urlFields: map[string]string{
				"host":       "HOST",
				"query_vars": `{"foo":"bar"}`,
			},
		},
		{
			name:  "generic/base + headers + json_payload_vars + query_vars",
			sType: "generic",
			want:  "generic://HOST?@contentType=val2&@fooBar=val1&$key1=val1&foo=bar",
			urlFields: map[string]string{
				"host":              "HOST",
				"headers":           `{"fooBar":"val1","contentType":"val2"}`,
				"json_payload_vars": `{"key1":"val1"}`,
				"query_vars":        `{"foo":"bar"}`,
			},
		},
		{
			name:  "generic/base + login",
			sType: "generic",
			want:  "generic://USER:PASS@HOST",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "USER",
				"password": "PASS",
			},
		},
		{
			name:  "generic/password only",
			sType: "generic",
			want:  "generic://:PASS@HOST",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASS",
			},
		},
		{
			name:  "generic/login escaped",
			sType: "generic",
			want:  "generic://us%40er:p%40ss%2Fw0rd@HOST",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "us@er",
				"password": "p@ss/w0rd",
			},
		},
		{
			name:  "gotify/base",
			sType: "gotify",
			want:  "gotify://HOST/TOKEN",
			urlFields: map[string]string{
				"host": "HOST", "token": "TOKEN",
			},
		},
		{
			name:  "gotify/base + port",
			sType: "gotify",
			want:  "gotify://HOST:8443/TOKEN",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
				"port":  "8443",
			},
		},
		{
			name:  "gotify/base + port + path",
			sType: "gotify",
			want:  "gotify://HOST:8443/PATH/TOKEN",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
				"path":  "PATH",
				"port":  "8443",
			},
		},
		{
			name:  "googlechat/base",
			sType: "googlechat",
			want:  "googlechat://RAW",
			urlFields: map[string]string{
				"raw": "RAW",
			},
		},
		{
			name:  "homeassistant/base",
			sType: "homeassistant",
			want:  "homeassistant://TOKEN@HOST/",
			urlFields: map[string]string{
				"host": "HOST", "token": "TOKEN",
			},
		},
		{
			name:  "homeassistant/base + port",
			sType: "homeassistant",
			want:  "homeassistant://TOKEN@HOST:8123/",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
				"port":  "8123",
			},
		},
		{
			name:  "homeassistant/base + port + path",
			sType: "homeassistant",
			want:  "homeassistant://TOKEN@HOST:8123/PATH/",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
				"path":  "PATH",
				"port":  "8123",
			},
		},
		{
			name:  "homeassistant/base + params resolved when the URL is parsed",
			sType: "homeassistant",
			want: "homeassistant://TOKEN@HOST/" +
				"?disabletls=yes&service=notify.mobile_app_phone&skiptlsverify=yes",
			urlFields: map[string]string{
				"host": "HOST", "token": "TOKEN",
			},
			params: map[string]string{
				"disabletls":    "yes",
				"service":       "notify.mobile_app_phone",
				"skiptlsverify": "yes",
			},
		},
		{
			name:  "homeassistant/base + send-time params stay out of the URL",
			sType: "homeassistant",
			want:  "homeassistant://TOKEN@HOST/",
			urlFields: map[string]string{
				"host": "HOST", "token": "TOKEN",
			},
			params: map[string]string{
				"nid":     "argus",
				"targets": "device1,device2",
				"title":   "Argus",
			},
		},
		{
			name:  "ifttt/base",
			sType: "ifttt",
			want:  "ifttt://WEBHOOKID/?events=EVENT1,EVENT2",
			urlFields: map[string]string{
				"webhookid": "WEBHOOKID",
			},
			params: map[string]string{
				"events": "EVENT1,EVENT2",
			},
		},
		{
			name:  "join/base",
			sType: "join",
			want:  "join://shoutrrr:APIKEY@join/?devices=DEVICE1,DEVICE2",
			urlFields: map[string]string{
				"apikey": "APIKEY",
			},
			params: map[string]string{
				"devices": "DEVICE1,DEVICE2",
			},
		},
		{
			name:  "mattermost/base",
			sType: "mattermost",
			want:  "mattermost://HOST/TOKEN",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
			},
		},
		{
			name:  "mattermost/base + username",
			sType: "mattermost",
			want:  "mattermost://USERNAME@HOST/TOKEN",
			urlFields: map[string]string{
				"host":     "HOST",
				"token":    "TOKEN",
				"username": "USERNAME",
			},
		},
		{
			name:  "mattermost/base + username + port",
			sType: "mattermost",
			want:  "mattermost://USERNAME@HOST:8443/TOKEN",
			urlFields: map[string]string{
				"host":     "HOST",
				"token":    "TOKEN",
				"username": "USERNAME",
				"port":     "8443",
			},
		},
		{
			name:  "matrix/base",
			sType: "matrix",
			want:  "matrix://:PASSWORD@HOST/",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
			},
		},
		{
			name:  "matrix/base + user",
			sType: "matrix",
			want:  "matrix://USER:PASSWORD@HOST/",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
				"user":     "USER",
			},
		},
		{
			name:  "matrix/base + user + port",
			sType: "matrix",
			want:  "matrix://USER:PASSWORD@HOST:8443/",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
				"user":     "USER",
				"port":     "8443",
			},
		},
		{
			name:  "matrix/base + user + port + rooms",
			sType: "matrix",
			want:  "matrix://USER:PASSWORD@HOST:8443/?rooms=ROOMS",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
				"user":     "USER",
				"port":     "8443",
			},
			params: map[string]string{
				"rooms": "ROOMS",
			},
		},
		{
			name:  "matrix/base + user + port + disabletls",
			sType: "matrix",
			want:  "matrix://USER:PASSWORD@HOST:8443/?disabletls=yes",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
				"user":     "USER",
				"port":     "8443",
			},
			params: map[string]string{
				"disabletls": "yes",
			},
		},
		{
			name:  "matrix/base + user + port + rooms + disabletls",
			sType: "matrix",
			want:  "matrix://USER:PASSWORD@HOST:8443/?disabletls=yes&rooms=ROOMS",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "PASSWORD",
				"user":     "USER",
				"port":     "8443",
			},
			params: map[string]string{
				"rooms":      "ROOMS",
				"disabletls": "yes",
			},
		},
		{
			name:  "matrix/login escaped",
			sType: "matrix",
			want:  "matrix://%40argus%3Aexample.com:p%40ss%2Fword%231@HOST/",
			urlFields: map[string]string{
				"host":     "HOST",
				"user":     "@argus:example.com",
				"password": "p@ss/word#1",
			},
		},
		{
			name:  "matrix/password only escaped",
			sType: "matrix",
			want:  "matrix://:t%40k%2Fen%3A1@HOST/",
			urlFields: map[string]string{
				"host":     "HOST",
				"password": "t@k/en:1",
			},
		},
		{
			name:  "ntfy/base",
			sType: "ntfy",
			want:  "ntfy:///TOPIC",
			urlFields: map[string]string{
				"topic": "TOPIC",
			},
		},
		{
			name:  "ntfy/base + username",
			sType: "ntfy",
			want:  "ntfy://USER@/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"username": "USER",
			},
		},
		{
			name:  "ntfy/base + username + password",
			sType: "ntfy",
			want:  "ntfy://USER:PASS@/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"username": "USER",
				"password": "PASS",
			},
		},
		{
			name:  "ntfy/base + username + password + host",
			sType: "ntfy",
			want:  "ntfy://USER:PASS@HOST/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"username": "USER",
				"password": "PASS",
				"host":     "HOST",
			},
		},
		{
			name:  "ntfy/base + username + password + host + port",
			sType: "ntfy",
			want:  "ntfy://USER:PASS@HOST:8443/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"username": "USER",
				"password": "PASS",
				"host":     "HOST",
				"port":     "8443",
			},
		},
		{
			name:  "ntfy/password only",
			sType: "ntfy",
			want:  "ntfy://:tk_TOKEN@HOST/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"password": "tk_TOKEN",
				"host":     "HOST",
			},
		},
		{
			name:  "ntfy/login escaped",
			sType: "ntfy",
			want:  "ntfy://us%40er:p%40ss%2Fword%231@HOST/TOPIC",
			urlFields: map[string]string{
				"topic":    "TOPIC",
				"username": "us@er",
				"password": "p@ss/word#1",
				"host":     "HOST",
			},
		},
		{
			name:  "opsgenie/base",
			sType: "opsgenie",
			want:  "opsgenie://DEFAULT_HOST/APIKEY",
			urlFields: map[string]string{
				"host":   "DEFAULT_HOST",
				"apikey": "APIKEY",
			},
		},
		{
			name:  "opsgenie/base + port",
			sType: "opsgenie",
			want:  "opsgenie://DEFAULT_HOST:8443/APIKEY",
			urlFields: map[string]string{
				"host":   "DEFAULT_HOST",
				"apikey": "APIKEY",
				"port":   "8443",
			},
		},
		{
			name:  "notifiarr/base",
			sType: "notifiarr",
			want:  "notifiarr://APIKEY",
			urlFields: map[string]string{
				"apikey": "APIKEY",
			},
		},
		{
			name:  "notifiarr/base + channel",
			sType: "notifiarr",
			want:  "notifiarr://APIKEY?channel=CHANNEL",
			urlFields: map[string]string{
				"apikey": "APIKEY",
			},
			params: map[string]string{
				"channel": "CHANNEL",
			},
		},
		{
			name:  "pushbullet/base",
			sType: "pushbullet",
			want:  "pushbullet://TOKEN/TARGETS",
			urlFields: map[string]string{
				"token":   "TOKEN",
				"targets": "TARGETS",
			},
		},
		{
			name:  "pushover/base",
			sType: "pushover",
			want:  "pushover://shoutrrr:TOKEN@USER/",
			urlFields: map[string]string{
				"token": "TOKEN",
				"user":  "USER",
			},
		},
		{
			name:  "pushover/base + devices",
			sType: "pushover",
			want:  "pushover://shoutrrr:TOKEN@USER/?devices=DEVICES",
			urlFields: map[string]string{
				"token": "TOKEN",
				"user":  "USER",
			},
			params: map[string]string{
				"devices": "DEVICES",
			},
		},
		{
			name:  "rocketchat/base",
			sType: "rocketchat",
			want:  "rocketchat://HOST/TOKENA/TOKENB/CHANNEL",
			urlFields: map[string]string{
				"host":    "HOST",
				"tokena":  "TOKENA",
				"tokenb":  "TOKENB",
				"channel": "CHANNEL",
			},
		},
		{
			name:  "rocketchat/base + port",
			sType: "rocketchat",
			want:  "rocketchat://HOST:8443/TOKENA/TOKENB/CHANNEL",
			urlFields: map[string]string{
				"host":    "HOST",
				"tokena":  "TOKENA",
				"tokenb":  "TOKENB",
				"channel": "CHANNEL",
				"port":    "8443",
			},
		},
		{
			name:  "rocketchat/base without channel",
			sType: "rocketchat",
			want:  "rocketchat://HOST/TOKENA/TOKENB",
			urlFields: map[string]string{
				"host":   "HOST",
				"tokena": "TOKENA",
				"tokenb": "TOKENB",
			},
		},
		{
			name:  "slack/base",
			sType: "slack",
			want:  "slack://TOKEN@CHANNEL",
			urlFields: map[string]string{
				"token":   "TOKEN",
				"channel": "CHANNEL",
			},
		},
		{
			name:  "slack/base + thread_ts",
			sType: "slack",
			want:  "slack://TOKEN@CHANNEL?thread_ts=1609459200.000001",
			urlFields: map[string]string{
				"token":   "TOKEN",
				"channel": "CHANNEL",
			},
			params: map[string]string{
				"thread_ts": "1609459200.000001",
			},
		},
		{
			name:  "smtp/base",
			sType: "smtp",
			want:  "smtp://HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS1%2CTO_ADDRESS2",
			urlFields: map[string]string{
				"host": "HOST",
			},
			params: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS1,TO_ADDRESS2",
			},
		},
		{
			name:  "smtp/base + login",
			sType: "smtp",
			want:  "smtp://USERNAME:PASSWORD@HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS1%2CTO_ADDRESS2",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			params: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS1,TO_ADDRESS2",
			},
		},
		{
			name:  "smtp/base + login + port",
			sType: "smtp",
			want:  "smtp://USERNAME:PASSWORD@HOST:587/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS1%2CTO_ADDRESS2",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "USERNAME",
				"password": "PASSWORD",
				"port":     "587",
			},
			params: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS1,TO_ADDRESS2",
			},
		},
		{
			name:  "smtp/login escaped",
			sType: "smtp",
			want:  "smtp://argus%40example.com:p%40ss%2Fword%231@HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS1%2CTO_ADDRESS2",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "argus@example.com",
				"password": "p@ss/word#1",
			},
			params: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS1,TO_ADDRESS2",
			},
		},
		{
			name:  "teams/base",
			sType: "teams",
			want:  "teams://?host=https%3A%2F%2Fprod-00.westus.logic.azure.com%3A443%2Fworkflows%2Fabc",
			params: map[string]string{
				"host": "https://prod-00.westus.logic.azure.com:443/workflows/abc",
			},
		},
		{
			name:  "teams/base + color",
			sType: "teams",
			want:  "teams://?host=https%3A%2F%2Fprod-00.westus.logic.azure.com%3A443%2Fworkflows%2Fabc&color=blue",
			params: map[string]string{
				"host":  "https://prod-00.westus.logic.azure.com:443/workflows/abc",
				"color": "blue",
			},
		},
		{
			name:  "teams/base + color + title",
			sType: "teams",
			want:  "teams://?host=https%3A%2F%2Fprod-00.westus.logic.azure.com%3A443%2Fworkflows%2Fabc&color=blue&title=My+Title",
			params: map[string]string{
				"host":  "https://prod-00.westus.logic.azure.com:443/workflows/abc",
				"color": "blue",
				"title": "My Title",
			},
		},
		{
			name:  "telegram/base",
			sType: "telegram",
			want:  "telegram://TOKEN@telegram?chats=CHATS",
			urlFields: map[string]string{
				"token": "TOKEN",
			},
			params: map[string]string{
				"chats": "CHATS",
			},
		},
		{
			name:  "zulip/base",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
		},
		{
			name:  "zulip/base + topic",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?topic=TOPIC",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"topic": "TOPIC",
			},
		},
		{
			name:  "zulip/base + stream",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?stream=STREAM",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"stream": "STREAM",
			},
		},
		{
			name:  "zulip/base + stream + topic",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?stream=STREAM&topic=TOPIC",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"stream": "STREAM",
				"topic":  "TOPIC",
			},
		},
		{
			name:  "zulip/base + direct message",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?to=user%40example.com&type=direct",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"type": "direct",
				"to":   "user@example.com",
			},
		},
		{
			name:  "zulip/base + title",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?title=My+Title",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"title": "My Title",
			},
		},
		{
			name:  "zulip/base + stream + topic + title + read_by_sender",
			sType: "zulip",
			want:  "zulip://BOTMAIL:BOTKEY@HOST?read_by_sender=true&stream=STREAM&title=Alert&topic=TOPIC",
			urlFields: map[string]string{
				"host":    "HOST",
				"botmail": "BOTMAIL",
				"botkey":  "BOTKEY",
			},
			params: map[string]string{
				"stream":         "STREAM",
				"topic":          "TOPIC",
				"title":          "Alert",
				"read_by_sender": "true",
			},
		},
		{
			name:  "shoutrrr/base",
			sType: "shoutrrr",
			want:  "RAW",
			urlFields: map[string]string{
				"raw": "RAW",
			},
		},
		{
			name:  "lark/base",
			sType: "lark",
			want:  "lark://HOST/TOKEN",
			urlFields: map[string]string{
				"host":  "HOST",
				"token": "TOKEN",
			},
		},
		{
			name:  "mqtt/base",
			sType: "mqtt",
			want:  "mqtt://HOST/TOPIC",
			urlFields: map[string]string{
				"host":  "HOST",
				"topic": "TOPIC",
			},
		},
		{
			name:  "mqtt/username only",
			sType: "mqtt",
			want:  "mqtt://USER@HOST/TOPIC",
			urlFields: map[string]string{
				"host":     "HOST",
				"topic":    "TOPIC",
				"username": "USER",
			},
		},
		{
			name:  "mqtt/base + login + port + disabletls",
			sType: "mqtt",
			want:  "mqtt://USER:PASS@HOST:8883/TOPIC?disabletls=no",
			urlFields: map[string]string{
				"host":     "HOST",
				"port":     "8883",
				"username": "USER",
				"password": "PASS",
				"topic":    "TOPIC",
			},
			params: map[string]string{
				"disabletls": "no",
			},
		},
		{
			name:  "mqtt/login escaped",
			sType: "mqtt",
			want:  "mqtt://us%40er:p%40ss%2Fword%231@HOST/TOPIC",
			urlFields: map[string]string{
				"host":     "HOST",
				"username": "us@er",
				"password": "p@ss/word#1",
				"topic":    "TOPIC",
			},
		},
		{
			name:  "pagerduty/base",
			sType: "pagerduty",
			want:  "pagerduty:///KEY",
			urlFields: map[string]string{
				"integrationkey": "KEY",
			},
		},
		{
			name:  "pagerduty/base + host + port",
			sType: "pagerduty",
			want:  "pagerduty://HOST:8443/KEY",
			urlFields: map[string]string{
				"host":           "HOST",
				"port":           "8443",
				"integrationkey": "KEY",
			},
		},
		{
			name:  "signal/base",
			sType: "signal",
			want:  "signal://HOST/SOURCE/RECIPIENT",
			urlFields: map[string]string{
				"host":       "HOST",
				"source":     "SOURCE",
				"recipients": "RECIPIENT",
			},
		},
		{
			name:  "signal/base + login + port + recipients",
			sType: "signal",
			want:  "signal://USER:PASS@HOST:8080/SOURCE/RECIPIENT1/RECIPIENT2",
			urlFields: map[string]string{
				"host":       "HOST",
				"port":       "8080",
				"user":       "USER",
				"password":   "PASS",
				"source":     "SOURCE",
				"recipients": "RECIPIENT1,RECIPIENT2",
			},
		},
		{
			name:  "signal/password only, escaped",
			sType: "signal",
			want:  "signal://:p%40ss%3Aw%3Frd@HOST/SOURCE/RECIPIENT",
			urlFields: map[string]string{
				"host":       "HOST",
				"password":   "p@ss:w?rd",
				"source":     "SOURCE",
				"recipients": "RECIPIENT",
			},
		},
		{
			name:  "signalgrid/base",
			sType: "signalgrid",
			want:  "signalgrid://CLIENTKEY@CHANNEL",
			urlFields: map[string]string{
				"clientkey": "CLIENTKEY",
				"channel":   "CHANNEL",
			},
		},
		{
			name:  "twilio/base + tonumbers",
			sType: "twilio",
			want:  "twilio://SID:TOKEN@FROM/TO1/TO2",
			urlFields: map[string]string{
				"accountsid": "SID",
				"authtoken":  "TOKEN",
				"fromnumber": "FROM",
				"tonumbers":  "TO1,TO2",
			},
		},
		{
			name:  "twilio/authtoken escaped",
			sType: "twilio",
			want:  "twilio://SID:p%40ss%2Fword%231@FROM/TO",
			urlFields: map[string]string{
				"accountsid": "SID",
				"authtoken":  "p@ss/word#1",
				"fromnumber": "FROM",
				"tonumbers":  "TO",
			},
		},
		{
			name:  "wecom/base",
			sType: "wecom",
			want:  "wecom://KEY",
			urlFields: map[string]string{
				"key": "KEY",
			},
		},
		{
			name:  "xmpp/base + to",
			sType: "xmpp",
			want:  "xmpp://USER:PASS@HOST/?to=user%40example.com",
			urlFields: map[string]string{
				"host":     "HOST",
				"user":     "USER",
				"password": "PASS",
			},
			params: map[string]string{
				"to": "user@example.com",
			},
		},
		{
			name:  "xmpp/base + port + rooms + to",
			sType: "xmpp",
			want:  "xmpp://USER:PASS@HOST:5222/?rooms=room%40conf.example.com&to=user%40example.com",
			urlFields: map[string]string{
				"host":     "HOST",
				"port":     "5222",
				"user":     "USER",
				"password": "PASS",
			},
			params: map[string]string{
				"rooms": "room@conf.example.com",
				"to":    "user@example.com",
			},
		},
		{
			name:  "xmpp/full JID + password escaped",
			sType: "xmpp",
			want:  "xmpp://argus%40example.com:p%40ss%2Fw%25rd@HOST/?to=user%40example.com",
			urlFields: map[string]string{
				"host":     "HOST",
				"user":     "argus@example.com",
				"password": "p@ss/w%rd",
			},
			params: map[string]string{
				"to": "user@example.com",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.Type = tc.sType
			shoutrrr.URLFields = tc.urlFields
			shoutrrr.Params = tc.params

			got := shoutrrr.BuildURL()

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestShoutrrr_CensoredURL(t *testing.T) {
	tests := []struct {
		name                                      string
		sType                                     string
		urlFields, params                         map[string]string
		mainURLFields, mainParams                 map[string]string
		defaultsURLFields, defaultsParams         map[string]string
		hardDefaultsURLFields, hardDefaultsParams map[string]string
		want                                      string
	}{
		{
			name:  "smtp/password censored",
			sType: "smtp",
			want:  "smtp://USERNAME:<secret>@HOST:587/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS",
			urlFields: map[string]string{
				"host":     "HOST",
				"port":     "587",
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			params: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS",
			},
		},
		{
			name:  "smtp/password from Main censored",
			sType: "smtp",
			want:  "smtp://USERNAME:<secret>@HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS",
			urlFields: map[string]string{
				"host": "HOST",
			},
			mainURLFields: map[string]string{
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			mainParams: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS",
			},
		},
		{
			name:  "smtp/values only in Defaults, empty on the Shoutrrr and in HardDefaults",
			sType: "smtp",
			want:  "smtp://USERNAME:<secret>@HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS",
			urlFields: map[string]string{
				"host":     "",
				"username": "",
				"password": "",
			},
			params: map[string]string{
				"fromaddress": "",
				"toaddresses": "",
			},
			defaultsURLFields: map[string]string{
				"host":     "HOST",
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			defaultsParams: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS",
			},
			hardDefaultsURLFields: map[string]string{
				"host":     "",
				"username": "",
				"password": "",
			},
			hardDefaultsParams: map[string]string{
				"fromaddress": "",
				"toaddresses": "",
			},
		},
		{
			name:  "smtp/keys only in Defaults",
			sType: "smtp",
			want:  "smtp://USERNAME:<secret>@HOST/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS",
			urlFields: map[string]string{
				"host": "HOST",
			},
			defaultsURLFields: map[string]string{
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			defaultsParams: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS",
			},
		},
		{
			name:  "smtp/keys only in HardDefaults",
			sType: "smtp",
			want:  "smtp://USERNAME:<secret>@HOST:587/?fromaddress=FROMADDRESS&toaddresses=TO_ADDRESS",
			urlFields: map[string]string{
				"host": "HOST",
			},
			hardDefaultsURLFields: map[string]string{
				"port":     "587",
				"username": "USERNAME",
				"password": "PASSWORD",
			},
			hardDefaultsParams: map[string]string{
				"fromaddress": "FROMADDRESS",
				"toaddresses": "TO_ADDRESS",
			},
		},
		{
			name:  "gotify/token censored",
			sType: "gotify",
			want:  "gotify://HOST:8443/<secret>",
			urlFields: map[string]string{
				"host":  "HOST",
				"port":  "8443",
				"token": "TOKEN",
			},
		},
		{
			name:  "generic/headers map censored by value",
			sType: "generic",
			want:  "generic://HOST?@Authorization=<secret>",
			urlFields: map[string]string{
				"host":    "HOST",
				"headers": `{"Authorization":"Bearer HEADER_SECRET"}`,
			},
		},
		{
			name:  "pushover/devices param censored",
			sType: "pushover",
			want:  "pushover://shoutrrr:<secret>@<secret>/?devices=<secret>",
			urlFields: map[string]string{
				"token": "TOKEN",
				"user":  "USER",
			},
			params: map[string]string{
				"devices": "DEVICE",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.Type = tc.sType
			shoutrrr.URLFields = tc.urlFields
			shoutrrr.Params = tc.params
			shoutrrr.Main.URLFields = tc.mainURLFields
			shoutrrr.Main.Params = tc.mainParams
			shoutrrr.Defaults.URLFields = tc.defaultsURLFields
			shoutrrr.Defaults.Params = tc.defaultsParams
			shoutrrr.HardDefaults.URLFields = tc.hardDefaultsURLFields
			shoutrrr.HardDefaults.Params = tc.hardDefaultsParams

			got := shoutrrr.censoredURL()

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestShoutrrr_Send__LogsCensorSecrets(t *testing.T) {
	tests := []struct {
		name              string
		sType             string
		urlFields, params map[string]string
		secrets           []string
		wantLogged        []string
	}{
		{
			name:  "smtp password",
			sType: "smtp",
			urlFields: map[string]string{
				"host":     "127.0.0.1",
				"port":     "1", // Nothing listens on port 1, so the send fails.
				"username": "USERNAME",
				"password": "S3CRET_PASSWORD",
			},
			params: map[string]string{
				"fromaddress": "from@example.com",
				"toaddresses": "to@example.com",
			},
			secrets: []string{"S3CRET_PASSWORD"},
			wantLogged: []string{
				`Sending "message" to "smtp://USERNAME:` + util.SecretValue + `@127.0.0.1:1/`,
				`failed 1 times to send a smtp message for "TestShoutrrr_Send__LogsCensorSecrets/smtp_password" to "smtp://USERNAME:` + util.SecretValue + `@127.0.0.1:1/`,
			},
		},
		{
			name:  "gotify token and extras",
			sType: "gotify",
			urlFields: map[string]string{
				"host":  "127.0.0.1",
				"port":  "1", // Nothing listens on port 1, so the send fails.
				"token": "AS3CRET_TOKEN12",
			},
			params: map[string]string{
				"extras": `{"custom::key":"S3CRET_EXTRA"}`,
			},
			secrets: []string{"AS3CRET_TOKEN12", "S3CRET_EXTRA"},
			wantLogged: []string{
				`Sending "message" to "gotify://127.0.0.1:1/` + util.SecretValue + `" with params=`,
				`"extras":"{\"custom::key\":\"` + util.SecretValue + `\"}"`,
				`to "gotify://127.0.0.1:1/` + util.SecretValue + `"`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: captures stdout.

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.Type = tc.sType
			shoutrrr.URLFields = tc.urlFields
			shoutrrr.Params = tc.params
			svcStatus := newTestStatus(t.Name(), 1)
			shoutrrr.Init(svcStatus, &Defaults{}, &Defaults{}, &Defaults{})
			t.Cleanup(shoutrrr.deleteMetrics)
			shoutrrr.Options["max_tries"] = "1"
			releaseStdout := test.CaptureLog(t, logx.Default())

			err := shoutrrr.Send("", "message", svcStatus.ServiceInfo, false, false)
			stdout := releaseStdout()

			if err == nil {
				t.Fatal("Send() succeeded, want an error")
			}
			for _, secret := range tc.secrets {
				if strings.Contains(stdout, secret) {
					t.Errorf("stdout mismatch\ngot:  %q\nwant: NOT %q", stdout, secret)
				}
			}
			for _, want := range tc.wantLogged {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout mismatch\ngot:  %q\nwant: %q", stdout, want)
				}
			}
		})
	}
}

func TestShoutrrr_BuildParams(t *testing.T) {
	svcInfo := serviceinfo.ServiceInfo{
		ID:              "service_id",
		Name:            "service_name",
		URL:             "service_url",
		Icon:            "https://example.com/icon.png",
		IconLinkTo:      "https://example.com/icon_link_to",
		WebURL:          "service_web_url",
		ApprovedVersion: "1.2.3a",
		DeployedVersion: "1.2.3b",
		LatestVersion:   "1.2.3c",
	}
	tests := []struct {
		name                                                 string
		rootValue, mainValue, defaultValue, hardDefaultValue *string
		env                                                  map[string]string
		want                                                 string
	}{
		{
			name:             "root overrides all",
			want:             "this",
			rootValue:        new("this"),
			mainValue:        new("not_this"),
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name:             "main overrides default and hardDefault",
			want:             "this",
			rootValue:        nil,
			mainValue:        new("this"),
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name:             "default overrides hardDefault",
			want:             "this",
			rootValue:        nil,
			mainValue:        nil,
			defaultValue:     new("this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name:             "hardDefaultValue is last resort",
			want:             "this",
			rootValue:        nil,
			mainValue:        nil,
			defaultValue:     nil,
			hardDefaultValue: new("this"),
		},
		{
			name:             "django templating",
			want:             "this",
			rootValue:        new("{% if 'a' == 'a' %}this{% endif %}"),
			mainValue:        nil,
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name:             "django vars",
			want:             fmt.Sprintf("foo%s-%s", svcInfo.ID, svcInfo.LatestVersion),
			rootValue:        new("foo{{ service_id }}-{{ version }}"),
			mainValue:        nil,
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name: "all django vars",
			want: fmt.Sprintf(
				"foo-%s-%s-%s--%s-%s-%s--%s-%s-%s-%s",
				svcInfo.ID, svcInfo.Name, svcInfo.URL,
				svcInfo.Icon, svcInfo.IconLinkTo, svcInfo.WebURL,
				svcInfo.LatestVersion, svcInfo.ApprovedVersion, svcInfo.DeployedVersion, svcInfo.LatestVersion,
			),
			rootValue:        new("foo-{{ service_id }}-{{ service_name }}-{{ service_url }}--{{ icon }}-{{ icon_link_to }}-{{ web_url }}--{{ version }}-{{ approved_version }}-{{ deployed_version }}-{{ latest_version }}"),
			mainValue:        nil,
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
		},
		{
			name:             "env vars",
			want:             "this",
			rootValue:        new("${ARGUS_TEST_SHOUTRRR_BUILD_PARAMS}"),
			mainValue:        new("not_this"),
			defaultValue:     new("not_this"),
			hardDefaultValue: new("not_this"),
			env: map[string]string{
				"ARGUS_TEST_SHOUTRRR_BUILD_PARAMS": "this",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			test.IsolateEnv(t, tc.env)

			key := "test"
			shoutrrr := testShoutrrr(false, false)
			if tc.rootValue != nil {
				shoutrrr.Params[key] = *tc.rootValue
			}
			if tc.mainValue != nil {
				shoutrrr.Main.Params[key] = *tc.mainValue
			}
			if tc.defaultValue != nil {
				shoutrrr.Defaults.Params[key] = *tc.defaultValue
			}
			if tc.hardDefaultValue != nil {
				shoutrrr.HardDefaults.Params[key] = *tc.hardDefaultValue
			}

			result := shoutrrr.BuildParams(svcInfo)

			if got := (*result)[key]; got != tc.want {
				t.Fatalf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestShoutrrr_BuildParams__SMTPAuth(t *testing.T) {
	svcInfo := serviceinfo.ServiceInfo{ID: "service_id"}
	tests := []struct {
		name     string
		Type     string
		auth     string
		wantKept bool
	}{
		{
			name: "smtp/'Unknown' is dropped so Shoutrrr keeps its resolved method",
			Type: "smtp",
			auth: "Unknown",
		},
		{
			name: "smtp/'unknown' is dropped case-insensitively",
			Type: "smtp",
			auth: "uNkNoWn",
		},
		{
			name:     "smtp/an explicit method is kept",
			Type:     "smtp",
			auth:     "Plain",
			wantKept: true,
		},
		{
			name:     "non-smtp/'Unknown' is left alone",
			Type:     "ntfy",
			auth:     "Unknown",
			wantKept: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.Type = tc.Type
			shoutrrr.Main.Type = tc.Type
			shoutrrr.Params["fromaddress"] = "FROM"
			shoutrrr.Params["toaddresses"] = "TO"
			shoutrrr.Params["auth"] = tc.auth

			params := *shoutrrr.BuildParams(svcInfo)

			if _, kept := params["auth"]; kept != tc.wantKept {
				t.Errorf(
					"params[\"auth\"] mismatch\ngot:  %s\nwant: %s",
					test.Presence(kept), test.Presence(tc.wantKept),
				)
			}
		})
	}
}

func TestShoutrrr_BuildParams__NtfyDisableTLS(t *testing.T) {
	svcInfo := serviceinfo.ServiceInfo{ID: "service_id"}
	tests := []struct {
		name                     string
		Type                     string
		disableTLS               string
		wantDisableTLS           string
		wantDisableTLSUnderscore bool
	}{
		{
			name:           "ntfy/disabletls/yes",
			Type:           "ntfy",
			disableTLS:     "yes",
			wantDisableTLS: "yes",
		},
		{
			name:           "ntfy/disabletls/no",
			Type:           "ntfy",
			disableTLS:     "no",
			wantDisableTLS: "no",
		},
		{
			name:                     "non-ntfy/left alone",
			Type:                     "bark",
			disableTLS:               "yes",
			wantDisableTLSUnderscore: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.Type = tc.Type
			shoutrrr.Main.Type = tc.Type
			shoutrrr.Params["disabletls_"] = tc.disableTLS

			params := *shoutrrr.BuildParams(svcInfo)

			if _, kept := params["disabletls_"]; kept != tc.wantDisableTLSUnderscore {
				t.Errorf(
					"params[\"disabletls_\"] mismatch\ngot:  %s\nwant: %s",
					test.Presence(kept), test.Presence(tc.wantDisableTLSUnderscore),
				)
			}
			if got := params["disabletls"]; got != tc.wantDisableTLS {
				t.Errorf(
					"params[\"disabletls\"] mismatch\ngot:  %q\nwant: %q",
					got, tc.wantDisableTLS,
				)
			}
		})
	}
}

func TestShoutrrr_BuildParams__DeprecatedRenames(t *testing.T) {
	svcInfo := serviceinfo.ServiceInfo{ID: "service_id"}
	tests := []struct {
		name           string
		Type           string
		oldKey, newKey string
		value          string
	}{
		{
			name:   "discord/threadid",
			Type:   "discord",
			oldKey: "threadid",
			newKey: "thread_id",
			value:  "1234567890",
		},
		{
			name:   "generic/requestmethod",
			Type:   "generic",
			oldKey: "requestmethod",
			newKey: "method",
			value:  "PUT",
		},
		{
			name:   "ifttt/usemessageasvalue",
			Type:   "ifttt",
			oldKey: "usemessageasvalue",
			newKey: "messagevalue",
			value:  "2",
		},
		{
			name:   "ifttt/usetitleasvalue",
			Type:   "ifttt",
			oldKey: "usetitleasvalue",
			newKey: "titlevalue",
			value:  "1",
		},
		{
			name:   "gotify/insecureskipverify",
			Type:   "gotify",
			oldKey: "insecureskipverify",
			newKey: "skiptlsverify",
			value:  "yes",
		},
		{
			name:   "ntfy/disabletlsverification",
			Type:   "ntfy",
			oldKey: "disabletlsverification",
			newKey: "skiptlsverify",
			value:  "yes",
		},
		{
			name:   "slack/threadts",
			Type:   "slack",
			oldKey: "threadts",
			newKey: "thread_ts",
			value:  "1609459200.000001",
		},
		{
			name:   "smtp/skiptlsverification",
			Type:   "smtp",
			oldKey: "skiptlsverification",
			newKey: "skiptlsverify",
			value:  "yes",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for _, layer := range []string{"self", "defaults"} {
				t.Run(layer, func(t *testing.T) {
					shoutrrr := testShoutrrr(false, false)
					shoutrrr.Type, shoutrrr.Main.Type = tc.Type, tc.Type
					target := &shoutrrr.Base
					if layer == "defaults" {
						target = &shoutrrr.Defaults.Base
					}
					target.Params[tc.oldKey] = tc.value

					target.correctSelf(tc.Type)
					params := *shoutrrr.BuildParams(svcInfo)

					if _, found := params[tc.oldKey]; found {
						t.Errorf("params[%q] mismatch\ngot:  present\nwant: absent", tc.oldKey)
					}

					if got := params[tc.newKey]; got != tc.value {
						t.Errorf(
							"params[%q] mismatch\ngot:  %q\nwant: %q",
							tc.newKey, got, tc.value,
						)
					}
				})
			}
		})
	}
}

func TestShoutrrr_GetSender(t *testing.T) {
	type wants struct {
		errRegex   string
		title, msg string
	}

	svcInfo := serviceinfo.ServiceInfo{
		ID:            "service_id",
		LatestVersion: "1.2.3",
	}
	hardDefaults := ShoutrrrsDefaults{}
	hardDefaults.Default()
	tests := []struct {
		name         string
		title        string
		msg          string
		url          string
		shoutrrrYAML string
		mainYAML     string
		wants        wants
	}{
		{
			name:  "valid sender with title and message",
			title: "Test Title",
			msg:   "Test Message {{ version }}",
			shoutrrrYAML: test.TrimYAML(`
				type: gotify
				url_fields:
					host: HOST
					token: AAAAAAAAAAAAAAA
				params:
					root: "root"
			`),
			mainYAML: test.TrimYAML(`
				params:
					root: "main"
					main: "main"
			`),
			url: "gotify://HOST:443/AAAAAAAAAAAAAAA",
			wants: wants{
				errRegex: `^$`,
				title:    "Test Title",
				msg:      "Test Message {{ version }}",
			},
		},
		{
			name: "valid sender without title or message",
			url:  "gotify://HOST:443/AAAAAAAAAAAAAAA",
			shoutrrrYAML: test.TrimYAML(`
				type: gotify
				url_fields:
					host: HOST
					token: AAAAAAAAAAAAAAA
			`),
			wants: wants{
				errRegex: `^$`,
				title:    "Argus",
				msg:      fmt.Sprintf(`%s - %s released`, svcInfo.ID, svcInfo.LatestVersion),
			},
		},
		{
			name: "invalid sender URL",
			shoutrrrYAML: test.TrimYAML(`
				type: gotify
				url_fields:
					host: "invalid:	//example.com"
			`),
			wants: wants{
				errRegex: `^failed to create Shoutrrr sender:\n`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shoutrrr := &Shoutrrr{}
			if err := decode.Unmarshal("yaml", []byte(tc.shoutrrrYAML), shoutrrr); err != nil {
				t.Fatalf("Shoutrrr: decode.Unmarshal() failed: %v", err)
			}
			main := &Defaults{}
			if err := decode.Unmarshal("yaml", []byte(tc.mainYAML), main); err != nil {
				t.Fatalf("Shoutrrr.Main: decode.Unmarshal() failed: %v", err)
			}
			svcStatus := newTestStatus(tc.name, 1)
			shoutrrr.Init(
				svcStatus,
				main,
				&Defaults{}, hardDefaults[shoutrrr.Type],
			)

			_, message, params, err := shoutrrr.getSender(tc.title, tc.msg, svcInfo)
			e := errfmt.FormatError(err)
			if !util.RegexCheck(tc.wants.errRegex, e) {
				t.Fatalf("error mismatch\ngot:  %q\nwant: %q", e, tc.wants.errRegex)
			}

			if err == nil {
				if got := shoutrrr.BuildURL(); got != tc.url {
					t.Errorf("Shoutrrr.BuildURL() mismatch\ngot:  %q\nwant: %q", got, tc.url)
				}
				if message != tc.wants.msg {
					t.Errorf("message mismatch\ngot:  %q\nwant: %q", message, tc.wants.msg)
				}
				if got := (*params)["title"]; got != tc.wants.title {
					t.Errorf("params[\"title\"] mismatch\ngot:  %q\nwant: %q", got, tc.wants.title)
				}
			}
		})
	}
}

func TestUnknownParams(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		params types.Params
		want   []string
	}{
		{
			name: "all known",
			url:  "gotify://example.com/AAAAAAAAAAAAAAA",
			params: types.Params{
				"priority": "1",
				"title":    "TITLE",
			},
			want: nil,
		},
		{
			name: "unknown dropped - sorted",
			url:  "gotify://example.com/AAAAAAAAAAAAAAA",
			params: types.Params{
				"priority": "1",
				"zzz":      "Z",
				"aaa":      "A",
			},
			want: []string{"aaa", "zzz"},
		},
		{
			name: "payload param kept",
			url:  "gotify://example.com/AAAAAAAAAAAAAAA",
			params: types.Params{
				"extras": `{"foo":"bar"}`,
			},
			want: nil,
		},
		{
			name: "deprecated key kept",
			url:  "gotify://example.com/AAAAAAAAAAAAAAA",
			params: types.Params{
				"insecureskipverify": "yes",
			},
			want: nil,
		},
		{
			name: "payload param of another service dropped",
			url:  "gotify://example.com/AAAAAAAAAAAAAAA",
			params: types.Params{
				"channel": "CHANNEL",
			},
			want: []string{"channel"},
		},
		{
			name: "unlocatable URL",
			url:  "unknown://example.com",
			params: types.Params{
				"foo": "bar",
			},
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sender, err := goshoutrrr.CreateSenderWithOptions(types.SenderOptions{})
			if err != nil {
				t.Fatalf("shoutrrr.CreateSenderWithOptions() failed: %v", err)
			}

			got := unknownParams(sender, tc.url, tc.params)

			if testErr := test.AssertSlicesEqual(t, got, tc.want, ""); testErr != nil {
				t.Error(testErr)
			}
		})
	}
}

func TestUnknownParams__EveryServiceHasConfig(t *testing.T) {
	var serviceRouter router.ServiceRouter
	// A raw shoutrrr URL reaches any service, and format.GetServiceConfig panics without a Config.
	for _, scheme := range serviceRouter.ListServices() {
		t.Run(scheme, func(t *testing.T) {
			t.Parallel()

			service, err := serviceRouter.NewService(scheme)
			if err != nil {
				t.Fatalf("ServiceRouter.NewService() failed: %v", err)
			}

			if _, ok := reflect.Indirect(reflect.ValueOf(service)).Type().FieldByName("Config"); !ok {
				t.Error("Service.Config mismatch\ngot:  absent\nwant: present")
			}
		})
	}
}

func TestShoutrrr_ParseSend(t *testing.T) {
	tests := []struct {
		name        string
		errs        []error
		serviceName string
		deleting    bool
		wantFailed  bool
		errCounts   map[string]int
	}{
		{
			name:        "no errors, service not deleting",
			errs:        []error{nil, nil},
			serviceName: "service1",
			wantFailed:  false,
			errCounts:   map[string]int{},
		},
		{
			name: "errors/service not deleting",
			errs: []error{
				errors.New("error1"),
				errors.New("error2"),
				errors.New("error1"),
			},
			serviceName: "service1",
			wantFailed:  true,
			errCounts: map[string]int{
				"error1": 2,
				"error2": 1,
			},
		},
		{
			name: "errors/service deleting",
			errs: []error{
				errors.New("error1"),
				errors.New("error2"),
			},
			serviceName: "service1",
			deleting:    true,
			wantFailed:  false,
			errCounts:   map[string]int{},
		},
		{
			name: "no service name",
			errs: []error{
				errors.New("error1"),
				errors.New("error1"),
				errors.New("error1"),
			},
			serviceName: "",
			wantFailed:  true,
			errCounts: map[string]int{
				"error1": 3,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serial: shares metric.NotifyResultTotal.

			shoutrrr := testShoutrrr(false, false)
			shoutrrr.ServiceStatus = &status.Status{}
			if tc.deleting {
				shoutrrr.ServiceStatus.SetDeleting()
			}
			logFrom := logx.LogFrom{Primary: "test", Secondary: "test"}
			combinedErrs := map[string]int{}

			failed := shoutrrr.parseSend(tc.errs, combinedErrs, tc.serviceName, logFrom)

			if failed != tc.wantFailed {
				t.Errorf("failed mismatch\ngot:  %t\nwant: %t", failed, tc.wantFailed)
			}

			if testErr := test.AssertMapEqual(
				t,
				combinedErrs,
				tc.errCounts,
				"combinedErrs",
			); testErr != nil {
				t.Error(testErr)
			}
		})
	}
}

func TestQueryParam(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
		want string
	}{
		{
			name: "empty value returns empty string",
			key:  "foo",
			val:  "",
			want: "",
		},
		{
			name: "plain ASCII value",
			key:  "foo",
			val:  "bar",
			want: "foo=bar",
		},
		{
			name: "space is encoded as +",
			key:  "title",
			val:  "My Title",
			want: "title=My+Title",
		},
		{
			name: "@ is percent-encoded",
			key:  "to",
			val:  "user@example.com",
			want: "to=user%40example.com",
		},
		{
			name: "comma is percent-encoded",
			key:  "toaddresses",
			val:  "a@b.com,c@d.com",
			want: "toaddresses=a%40b.com%2Cc%40d.com",
		},
		{
			name: "& is percent-encoded",
			key:  "q",
			val:  "foo&bar",
			want: "q=foo%26bar",
		},
		{
			name: "= is percent-encoded",
			key:  "q",
			val:  "a=b",
			want: "q=a%3Db",
		},
		{
			name: "URL value is percent-encoded",
			key:  "host",
			val:  "https://example.com:443/path",
			want: "host=https%3A%2F%2Fexample.com%3A443%2Fpath",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := queryParam(tc.key, tc.val)

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestJSONMapToString(t *testing.T) {
	tests := []struct {
		name    string
		jsonStr string
		want    string
	}{
		{
			name:    "empty",
			jsonStr: ``,
			want:    "",
		},
		{
			name:    "empty map",
			jsonStr: `{}`,
			want:    "",
		},
		{
			name:    "single",
			jsonStr: `{"foo":"bar"}`,
			want:    "@foo=bar",
		},
		{
			name:    "multiple",
			jsonStr: `{"foo":"bar","bar":"foo","hi":"there"}`,
			want:    "@bar=foo&@foo=bar&@hi=there",
		},
		{
			name:    "invalid (lists are not supported)",
			jsonStr: `{"foo":["alpha","bravo","charlie"]}`,
			want:    "",
		},
		{
			name:    "invalid JSON",
			jsonStr: `{"foo":"bar","bar":"foo`,
			want:    "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := jsonMapToString(tc.jsonStr, "@")

			if got != tc.want {
				t.Errorf("mismatch\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}
}
