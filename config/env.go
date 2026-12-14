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

// Package config provides the configuration for Argus.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/release-argus/Argus/internal/logx"
	"github.com/release-argus/Argus/util"
	"github.com/release-argus/Argus/util/errfmt"
)

// deprecatedConfigEnvVars maps deprecated 'ARGUS_*' env vars to their new name.
var deprecatedConfigEnvVars = map[string]string{ //#nosec G101 -- Env var names, not credentials.
	"ARGUS_SERVICE_LATEST_VERSION_ACCESS_TOKEN":        "ARGUS_SERVICE_LATEST_VERSION_GITHUB_ACCESS_TOKEN",
	"ARGUS_SERVICE_LATEST_VERSION_USE_PRERELEASE":      "ARGUS_SERVICE_LATEST_VERSION_GITHUB_USE_PRERELEASE",
	"ARGUS_SERVICE_LATEST_VERSION_ALLOW_INVALID_CERTS": "ARGUS_SERVICE_LATEST_VERSION_URL_ALLOW_INVALID_CERTS",

	"ARGUS_SERVICE_DEPLOYED_VERSION_ALLOW_INVALID_CERTS": "ARGUS_SERVICE_DEPLOYED_VERSION_URL_ALLOW_INVALID_CERTS",
	"ARGUS_SERVICE_DEPLOYED_VERSION_METHOD":              "ARGUS_SERVICE_DEPLOYED_VERSION_URL_METHOD",
}

// deprecatedConfigEnvVarPrefixes maps deprecated 'ARGUS_*' env var prefixes to their new prefix.
var deprecatedConfigEnvVarPrefixes = map[string]string{
	"ARGUS_SERVICE_LATEST_VERSION_REQUIRE_": "ARGUS_SERVICE_LATEST_VERSION_COMMON_REQUIRE_",
}

// migrateDeprecatedEnvVars renames deprecated env var keys [deprecatedConfigEnvVars]
// in envVars to their new name, logging a deprecation notice for each rename.
func migrateDeprecatedEnvVars(envVars []string) []string {
	for oldName, newName := range deprecatedConfigEnvVars {
		oldPrefix := oldName + "="
		newPrefix := newName + "="

		oldIdx := -1
		hasNew := false
		for i, envVar := range envVars {
			switch {
			case strings.HasPrefix(envVar, oldPrefix):
				oldIdx = i
			case strings.HasPrefix(envVar, newPrefix):
				hasNew = true
			}
		}
		if oldIdx == -1 {
			continue
		}

		if hasNew {
			// The new name is already set explicitly - drop the deprecated one, new wins.
			logx.Deprecated(fmt.Sprintf(
				"Dropping deprecated env var %q (%q already set)",
				oldName, newName,
			))
			_ = os.Unsetenv(oldName) // Best-effort; avoid leaving a stale duplicate.
			envVars = append(envVars[:oldIdx], envVars[oldIdx+1:]...)
			continue
		}
		logx.Deprecated(fmt.Sprintf(
			"Renaming env var %q to %q",
			oldName, newName,
		))
		value := strings.TrimPrefix(envVars[oldIdx], oldPrefix)
		_ = os.Setenv(newName, value) // Best-effort; value/key are known-valid.
		_ = os.Unsetenv(oldName)      // Best-effort; avoid leaving a stale duplicate.
		envVars[oldIdx] = newName + "=" + value
	}

	return migrateDeprecatedEnvVarPrefixes(envVars)
}

// migrateDeprecatedEnvVarPrefixes renames every envVars entry whose key starts with
// a deprecated prefix [deprecatedConfigEnvVarPrefixes] to use the new prefix,
// logging one deprecation notice per old/new prefix pair observed.
func migrateDeprecatedEnvVarPrefixes(envVars []string) []string {
	existingKeys := make(map[string]bool, len(envVars))
	for _, envVar := range envVars {
		key, _, _ := strings.Cut(envVar, "=")
		existingKeys[key] = true
	}

	logged := make(map[string]bool, len(deprecatedConfigEnvVarPrefixes))
	result := make([]string, 0, len(envVars))
	for _, envVar := range envVars {
		key, value, _ := strings.Cut(envVar, "=")

		var oldPrefix, newPrefix string
		for old, new := range deprecatedConfigEnvVarPrefixes {
			if strings.HasPrefix(key, old) {
				oldPrefix, newPrefix = old, new
				break
			}
		}
		if oldPrefix == "" {
			result = append(result, envVar)
			continue
		}

		if !logged[oldPrefix] {
			logx.Deprecated(fmt.Sprintf(
				"Migrating env vars '%s*' to '%s*'",
				oldPrefix, newPrefix,
			))
			logged[oldPrefix] = true
		}
		newKey := newPrefix + strings.TrimPrefix(key, oldPrefix)
		if existingKeys[newKey] {
			// The new name is already set explicitly - drop the deprecated one, new wins.
			_ = os.Unsetenv(key) // Best-effort; avoid leaving a stale duplicate.
			continue
		}
		_ = os.Setenv(newKey, value) // Best-effort; value/key are known-valid.
		_ = os.Unsetenv(key)         // Best-effort; avoid leaving a stale duplicate.
		result = append(result, newKey+"="+value)
	}

	return result
}

// mapEnvToStruct maps environment variables to a struct.
func mapEnvToStruct(src any, prefix string, envVars []string) error {
	var errs []error
	srcV := reflect.ValueOf(src)
	if srcV.Kind() == reflect.Pointer {
		srcV = srcV.Elem()
	}

	// First call, get all matching env vars.
	if prefix == "" {
		prefix = "ARGUS"
		// Extract ARGUS_* env vars.
		for _, envVar := range os.Environ() {
			// Skip empty env vars.
			if strings.HasPrefix(envVar, prefix) && strings.SplitN(envVar, "=", 2)[1] != "" {
				envVars = append(envVars, envVar)
			}
		}
		envVars = migrateDeprecatedEnvVars(envVars)
		// Have no env vars to map.
		if len(envVars) == 0 {
			return nil
		}
	}

	for i := 0; i < srcV.NumField(); i++ {
		field := srcV.Field(i)
		fieldType := field.Type()
		kind := fieldType.Kind()
		// Get kind of this pointer.
		if kind == reflect.Pointer {
			// Skip nil pointers to non-comparable types.
			if !fieldType.Elem().Comparable() && field.IsNil() {
				continue
			}
			kind = fieldType.Elem().Kind()
		}

		// YAML tag of this field.
		srcT := reflect.TypeOf(src)
		if srcT.Kind() == reflect.Pointer {
			srcT = srcT.Elem()
		}
		fieldTag := srcT.Field(i).Tag.Get("yaml")
		fieldName := strings.Split(fieldTag, ",")[0]
		switch fieldName {
		case "-":
			continue
		case "":
			if fieldTag == ",inline" {
				if err := mapEnvToStruct(field.Addr().Interface(), prefix, envVars); err != nil {
					errs = append(errs, err)
				}
			}
			continue
		default:
			fieldName = prefix + "_" + strings.ToUpper(fieldName)
		}
		if !hasVarWithPrefix(fieldName, envVars) {
			continue
		}

		var err error
		switch kind {
		case reflect.Bool, reflect.Int, reflect.String, reflect.Uint8, reflect.Uint16:
			// Check if env var exists for this field.
			if envValueStr, exists := os.LookupEnv(fieldName); exists {
				// Get ENV var in correct type.
				switch kind {
				case reflect.Bool:
					err = setBoolField(field, envValueStr, fieldName)
				case reflect.Int:
					err = setIntField(field, envValueStr, fieldName)
				case reflect.String:
					err = setStringField(field, envValueStr)
				case reflect.Uint8:
					err = setUintField(field, envValueStr, fieldName, 8)
				case reflect.Uint16:
					err = setUintField(field, envValueStr, fieldName, 16)
				}
			}
		case reflect.Slice:
			if envValueStr, exists := os.LookupEnv(fieldName); exists {
				err = setStringSliceField(field, envValueStr, fieldName)
			}
		case reflect.Map:
			err = setMapFields(field, fieldName, envVars)
		case reflect.Struct:
			if field.Kind() == reflect.Pointer {
				// If nil, create a new instance of this struct.
				if field.IsNil() {
					field.Set(reflect.New(field.Type().Elem()))
				}

				err = mapEnvToStruct(field.Interface(), fieldName, envVars)
			} else {
				err = mapEnvToStruct(field.Addr().Interface(), fieldName, envVars)
			}
		case reflect.Interface:
			if field.IsNil() {
				continue
			}
			err = mapEnvToStruct(field.Elem().Interface(), fieldName, envVars)
		default:
			errs = append(
				errs,
				fmt.Errorf("unsupported env var kind on %s: %s", fieldName, kind),
			)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// hasVarWithPrefix reports whether any variable in envVars starts with the given prefix.
func hasVarWithPrefix(prefix string, envVars []string) bool {
	for _, envVar := range envVars {
		if strings.HasPrefix(envVar, prefix) {
			return true
		}
	}

	return false
}

// setBoolField parses value and assigns it to a bool field or *bool field.
func setBoolField(field reflect.Value, value, envKey string) error {
	return setField(field, value, envKey, strconv.ParseBool, "(expected 'true' or 'false')")
}

// setIntField parses value and assigns it to an int field or *int field.
func setIntField(field reflect.Value, value, envKey string) error {
	return setField(field, value, envKey, strconv.Atoi, "(expected an integer)")
}

// setStringField assigns value to a string field or *string field.
func setStringField(field reflect.Value, value string) error {
	return setField(field, value, "", func(s string) (string, error) { return s, nil }, "")
}

// setUintField parses value and assigns it to an unsigned integer field.
func setUintField(field reflect.Value, value, envKey string, bitSize int) error {
	parser := func(s string) (uint16, error) {
		v, err := strconv.ParseUint(s, 10, bitSize)
		//#nosec G115 -- ParseUint bounds v to bitSize, which is 8 or 16.
		return uint16(v), err
	}

	return setField(
		field,
		value,
		envKey,
		parser,
		fmt.Sprintf("(expected an unsigned (non-negative) integer between 0 and %d)", uint64(1)<<bitSize-1),
	)
}

// setField parses value with parser and assigns the result to field, returning an error if parsing or assignment fails.
func setField[T any](
	field reflect.Value,
	value, envKey string,
	parser func(string) (T, error),
	errorMsg string,
) error {
	parsedValue, err := parser(value)
	if err != nil {
		return fmt.Errorf("%s: %q <invalid> %s", envKey, value, errorMsg)
	}

	if field.Kind() == reflect.Pointer {
		ptrVal := reflect.New(field.Type().Elem()) // allocate correct pointer type
		switch v := any(parsedValue).(type) {
		case bool:
			ptrVal.Elem().SetBool(v)
		case int, int8, int16, int32, int64:
			ptrVal.Elem().SetInt(reflect.ValueOf(v).Convert(ptrVal.Elem().Type()).Int())
		case string:
			ptrVal.Elem().SetString(v)
		case uint8, uint16, uint32, uint64, uint:
			ptrVal.Elem().SetUint(reflect.ValueOf(v).Convert(ptrVal.Elem().Type()).Uint())
		}
		field.Set(ptrVal)
	} else {
		switch v := any(parsedValue).(type) {
		case bool:
			field.SetBool(v)
		case int, int8, int16, int32, int64:
			field.SetInt(reflect.ValueOf(v).Int())
		case string:
			field.SetString(v)
		case uint8, uint16, uint32, uint64, uint:
			field.SetUint(reflect.ValueOf(v).Uint())
		}
	}

	return nil
}

// setStringSliceField assigns a comma-separated string to a string slice field
// or pointer to one.
//
// Values are trimmed and empty entries are discarded.
//
// Examples:
//
//	"a,b,c"  -> []string{"a", "b", "c"}
//	"a"      -> []string{"a"}
//	"a, b,"  -> []string{"a", "b"}
//	""       -> []string{}
func setStringSliceField(field reflect.Value, value, envKey string) error {
	sliceType := field.Type()
	if sliceType.Kind() == reflect.Pointer {
		sliceType = sliceType.Elem()
	}
	if sliceType.Elem().Kind() != reflect.String {
		return fmt.Errorf(
			"%s: unsupported slice element kind: %s",
			envKey, sliceType.Elem().Kind())
	}

	parts := strings.Split(value, ",")
	slice := reflect.MakeSlice(sliceType, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			slice = reflect.Append(slice, reflect.ValueOf(part).Convert(sliceType.Elem()))
		}
	}

	if field.Kind() == reflect.Pointer {
		ptr := reflect.New(sliceType)
		ptr.Elem().Set(slice)
		field.Set(ptr)
	} else {
		field.Set(slice)
	}

	return nil
}

// setMapFields maps environment variables with the envKey prefix onto a map field.
func setMapFields(field reflect.Value, envKey string, envVars []string) error {
	// A string-valued map has no fields to delimit its keys, so the rest of the
	// variable's name is the key.
	if field.Type().Elem().Kind() == reflect.String {
		for _, envVar := range envVars {
			if strings.HasPrefix(envVar, envKey) {
				keyValue := strings.SplitN(envVar, "=", 2)

				// Remove fieldName from key (get key of map).
				// e.g. "ARGUS_NOTIFY_MATTERMOST_OPTIONS_MAX_TRIES=7"
				// = "max_tries=7"
				keyValue[0] = strings.ToLower(strings.Replace(keyValue[0], envKey+"_", "", 1))

				if field.IsNil() {
					field.Set(reflect.MakeMap(field.Type()))
				}
				field.SetMapIndex(reflect.ValueOf(keyValue[0]), reflect.ValueOf(keyValue[1]))
			}
		}

		return nil
	}

	// Entries for maps.
	addNamedEntries(field, envKey, envVars)

	var errs []error
	// A value-typed element indexes as an unaddressable copy, so recurse into an
	// addressable one and write it back.
	valueElem := field.Type().Elem().Kind() != reflect.Pointer

	// Recurse into map.
	for _, key := range field.MapKeys() {
		entry := field.MapIndex(key)
		if valueElem {
			addressable := reflect.New(field.Type().Elem())
			addressable.Elem().Set(entry)
			entry = addressable
		}

		if err := mapEnvToStruct(
			entry.Interface(),
			envKey+"_"+strings.ToUpper(key.String()),
			envVars,
		); err != nil {
			errs = append(errs, err)
			continue
		}

		if valueElem {
			field.SetMapIndex(key, entry.Elem())
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// addNamedEntries adds an empty entry for every key that 'ENVKEY_<KEY>_<FIELD>'
// variables name and the map does not yet hold.
//
// The key is whatever precedes a field the element type declares, so it may
// itself contain underscores. Keys are lower-cased, as the variables that fill
// them are matched case-insensitively.
func addNamedEntries(field reflect.Value, envKey string, envVars []string) {
	elemType := field.Type().Elem()
	structType := elemType
	if structType.Kind() == reflect.Pointer {
		structType = structType.Elem()
	}
	if structType.Kind() != reflect.Struct {
		return
	}

	fields := mapElemFields(structType, "")
	if len(fields) == 0 {
		return
	}

	held := make(map[string]bool, field.Len())
	for _, key := range field.MapKeys() {
		held[strings.ToUpper(key.String())] = true
	}

	for _, key := range mapEntryKeys(envKey, fields, envVars) {
		if held[strings.ToUpper(key)] {
			continue
		}
		if field.IsNil() {
			field.Set(reflect.MakeMap(field.Type()))
		}

		entry := reflect.New(structType)
		if elemType.Kind() != reflect.Pointer {
			entry = entry.Elem()
		}
		field.SetMapIndex(reflect.ValueOf(key), entry)
	}
}

// mapElemFields returns the variable-name suffixes elemType accepts.
func mapElemFields(elemType reflect.Type, prefix string) []string {
	var fields []string
	for i := range elemType.NumField() {
		name := strings.Split(elemType.Field(i).Tag.Get("yaml"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		name = prefix + strings.ToUpper(name)

		fieldType := elemType.Field(i).Type
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		if fieldType.Kind() == reflect.Struct {
			fields = append(fields, mapElemFields(fieldType, name+"_")...)
			continue
		}
		fields = append(fields, name)
	}

	return fields
}

// mapEntryKeys returns the map keys named under envKey, sorted.
func mapEntryKeys(envKey string, fields, envVars []string) []string {
	envKey += "_"
	seen := make(map[string]bool, len(envVars))
	var keys []string
	for _, envVar := range envVars {
		name, _, _ := strings.Cut(envVar, "=")
		suffix, ok := strings.CutPrefix(name, envKey)
		if !ok {
			continue
		}

		// Longest match wins, so a key may end with a field's name.
		key := ""
		for _, field := range fields {
			if trimmed, found := strings.CutSuffix(suffix, "_"+field); found &&
				trimmed != "" && len(trimmed) < len(suffix)-len(key) {
				key = trimmed
			}
		}
		key = strings.ToLower(key)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return keys
}

// convertToEnvErrors converts the YAML struct errors to environment variable errors.
func convertToEnvErrors(errs error) error {
	if errs == nil {
		return nil
	}

	var newErrs []error
	basePrefix := []string{"ARGUS"}
	lines := strings.Split(errfmt.FormatError(errs), "\n")
	varLineRegex := regexp.MustCompile(`^(\s*)([^;]+):$`)
	valueRegex := regexp.MustCompile(`^\s*([^:]+): (.+)$`)
	currentIndent := -1
	for _, line := range lines {
		if varLineRegex.MatchString(line) {
			match := varLineRegex.FindStringSubmatch(line)
			indent := len(match[1]) / 2
			varName := strings.ToUpper(match[2])
			// Check whether indent matches the current indent.
			switch {
			case indent == currentIndent:
				basePrefix = basePrefix[:len(basePrefix)-1]
				basePrefix = append(basePrefix, varName)
			case indent > currentIndent:
				basePrefix = append(basePrefix, varName)
			default:
				basePrefix = basePrefix[:indent+1]
				basePrefix = append(basePrefix, varName)
			}
			currentIndent = indent
		} else {
			value := valueRegex.FindStringSubmatch(line)
			var errStr string
			if value == nil {
				errStr = ": " + strings.TrimSpace(line)
			} else {
				errStr = fmt.Sprintf("_%s: %s", strings.ToUpper(value[1]), value[2])
			}
			newErrs = append(
				newErrs,
				errors.New(strings.Join(basePrefix, "_")+errStr),
			)
		}
	}

	return errors.Join(newErrs...)
}

// loadEnvFile loads environment variables from the specified file.
func loadEnvFile(filePath string) error {
	// Check if the file exists.
	if _, err := os.Stat(filePath); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	// Open the file.
	//#nosec G304 -- The .env file beside the user's config file.
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf(
			"failed to open env file %q: %w",
			filePath, err,
		)
	}
	defer file.Close()

	// Load environment variables from the file.
	return loadEnvFromReader(file)
}

// loadEnvFromReader loads environment variables from an io.Reader.
//
//	It reads the content line by line, ignoring empty lines and comments.
//	Both "key=value" and "export key=value" formats are supported.
//	Quoted values, using either single or double quotes, are also handled.
func loadEnvFromReader(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Ignore empty lines and comments.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Get the key and its value.
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid env line: %q", line)
		}
		key := strings.TrimSpace(strings.TrimPrefix(parts[0], "export "))

		value := parts[1]
		// Handle quoted values.
		if (strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`)) ||
			(strings.HasPrefix(value, `'`) && strings.HasSuffix(value, `'`)) {
			value = value[1 : len(value)-1]
		}
		// Handle nested environment variables.
		value = util.EvalEnvVars(value)

		// Set the environment variable.
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf(
				"failed to set env var %q: %w",
				key, err,
			)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading env file: %w", err)
	}

	return nil
}
