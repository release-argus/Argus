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

// Package test provides test helpers for the deployed_version package.
package test

import (
	deployedver "github.com/release-argus/Argus/service/deployed_version"
)

// PlainDefaultsConfig returns plain defaults and hardDefaults for testing.
func PlainDefaultsConfig() deployedver.DefaultsConfig {
	hardDefaults := &deployedver.Defaults{}
	hardDefaults.Default()

	return deployedver.DefaultsConfig{
		Soft: &deployedver.Defaults{},
		Hard: hardDefaults,
	}
}
