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

// Package file provides a local-file deployed-version lookup.
package file

import (
	"errors"
	"fmt"

	"github.com/release-argus/Argus/config/decode"
	"github.com/release-argus/Argus/internal/fileaccess"
	"github.com/release-argus/Argus/util"
)

// maxRegexSize is the most instructions (see [util.RegexSize]) a regex may compile to.
const maxRegexSize = 128

// CheckValues validates the fields of the receiver.
func (l *Lookup) CheckValues() error {
	var errs []error
	expandedPath := l.path()
	if expandedPath == "" {
		errs = append(errs, &decode.ErrField{
			Key:         "path",
			Description: "absolute path to a file allowed by settings.data.file_read_paths",
		})
	} else if err := fileaccess.CheckPath(expandedPath); err != nil {
		errs = append(errs, &decode.ErrField{
			Key:         "path",
			Value:       l.Path,
			Description: err.Error(),
		})
	}

	if l.Regex != "" {
		if err := checkRegex(l.Regex); err != nil {
			errs = append(errs, err)
		}
	} else if regex, _ := l.effectiveRegex(); l.RegexTemplate != "" && regex == "" {
		errs = append(errs, &decode.ErrField{
			Key:         "regex",
			Description: "regex_template needs a regex",
		})
	}

	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

// checkRegex validates regex as the "regex" field.
func checkRegex(regex string) error {
	size, err := util.RegexSize(regex)
	if err != nil {
		return &decode.ErrField{
			Key:         "regex",
			Value:       util.TruncateMessage(regex, util.MaxQuotedLength),
			Description: util.RegexErrorReason(err),
		}
	}
	if size > maxRegexSize {
		return &decode.ErrField{
			Key:   "regex",
			Value: util.TruncateMessage(regex, util.MaxQuotedLength),
			Description: fmt.Sprintf(
				"too complex: compiles to %d instructions, limit %d",
				size, maxRegexSize,
			),
		}
	}
	return nil
}
