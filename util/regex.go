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

// Package util provides utility functions for the Argus project.
package util

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"

	serviceinfo "github.com/release-argus/Argus/service/status/info"
)

// RegexCheck reports whether re matches text.
func RegexCheck(re, text string) bool {
	return regexp.MustCompile(re).MatchString(text)
}

// RegexCheckWithVersion reports whether re matches text with version templated.
func RegexCheckWithVersion(re, text, version string) bool {
	return MustCompileRegexWithVersion(re, version).MatchString(text)
}

// MustCompileRegexWithVersion compiles re after substituting the version.
func MustCompileRegexWithVersion(re, version string) *regexp.Regexp {
	return regexp.MustCompile(TemplateString(re, serviceinfo.ServiceInfo{LatestVersion: version}))
}

// RegexTemplate substitutes $N placeholders in template with regex capture groups.
func RegexTemplate(regexMatches []string, template string) string {
	result, _ := RegexTemplateWithLimit(regexMatches, template, 0)
	return result
}

// errTemplateTooLong is returned by [RegexTemplateWithLimit] when the result would exceed its limit.
var errTemplateTooLong = errors.New("templated result too long")

// RegexTemplateWithLimit is [RegexTemplate], returning [errTemplateTooLong] when the result is
// over limit bytes (0 for no limit).
//
// It may reject a result that would only fit after a later group's substitution.
func RegexTemplateWithLimit(regexMatches []string, template string, limit int) (string, error) {
	// No template, return the text at the last index.
	if template == "" {
		result := regexMatches[len(regexMatches)-1]
		if limit > 0 && len(result) > limit {
			return "", errTemplateTooLong
		}
		return result, nil
	}

	// Replace placeholders with matched groups in reverse order
	// (to prevent replacing '$10' with '$1').
	result := template
	for i, regexMatch := range slices.Backward(regexMatches) {
		placeholder := "$" + strconv.Itoa(i)
		if limit > 0 {
			count := strings.Count(result, placeholder)
			// Allow for potential shrinkage from outstanding placeholders.
			if count > 0 &&
				len(result)+count*(len(regexMatch)-len(placeholder)) > limit+len(template) {
				return "", errTemplateTooLong
			}
		}
		result = strings.ReplaceAll(result, placeholder, regexMatch)
	}
	if limit > 0 && len(result) > limit {
		return "", errTemplateTooLong
	}

	return result, nil
}

// RegexSize returns the number of instructions regex compiles to, as [regexp.Compile] would, or
// an error if it is invalid. Match time scales with this, not with the length of regex.
func RegexSize(regex string) (int, error) {
	re, err := syntax.Parse(regex, syntax.Perl)
	if err != nil {
		return 0, err //nolint:wrapcheck
	}
	prog, err := syntax.Compile(re.Simplify())
	if err != nil {
		return 0, err //nolint:wrapcheck
	}
	return len(prog.Inst), nil
}

// RegexErrorReason returns why a regex is invalid: the reason alone for a [syntax.Error], which
// would otherwise quote the regex in full, and the error's text for anything else.
func RegexErrorReason(err error) string {
	var syntaxErr *syntax.Error
	if errors.As(err, &syntaxErr) {
		return syntaxErr.Code.String()
	}
	return err.Error()
}
