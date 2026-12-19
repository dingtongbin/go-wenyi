// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

func validateMessageKey(key string) error {
	if key == "" {
		return fmt.Errorf("%w: message key is empty", ErrInvalidKey)
	}
	if !utf8.ValidString(key) {
		return fmt.Errorf("%w: message key is not valid UTF-8", ErrInvalidKey)
	}
	for _, segment := range strings.Split(key, ".") {
		if segment == "" {
			return fmt.Errorf("%w: message key %q contains an empty segment", ErrInvalidKey, key)
		}
	}
	return nil
}

func validateCatalogEntry(key, value string) error {
	if err := validateMessageKey(key); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCatalog, err)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("%w: message %q is not valid UTF-8", ErrInvalidCatalog, key)
	}
	return nil
}

func sortedMapKeys[V any](input map[string]V) []string {
	keys := make([]string, 0, len(input))
	for key := range input {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func normalizeFlatCatalog(messages map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(messages))
	for _, key := range sortedMapKeys(messages) {
		value := messages[key]
		if err := validateCatalogEntry(key, value); err != nil {
			return nil, err
		}
		out[key] = value
	}
	return out, nil
}

func flattenNestedMap(prefix string, messages map[string]any, out map[string]string) error {
	for _, key := range sortedMapKeys(messages) {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if err := flattenNestedValue(path, messages[key], out); err != nil {
			return err
		}
	}
	return nil
}

func flattenNestedStringMap(prefix string, messages map[string]string, out map[string]string) error {
	for _, key := range sortedMapKeys(messages) {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		value := messages[key]
		if err := validateCatalogEntry(path, value); err != nil {
			return err
		}
		if _, collision := out[path]; collision {
			return fmt.Errorf("%w: nested key %q collides with another entry", ErrInvalidCatalog, path)
		}
		out[path] = value
	}
	return nil
}

func flattenNestedValue(path string, value any, out map[string]string) error {
	switch typed := value.(type) {
	case string:
		if err := validateCatalogEntry(path, typed); err != nil {
			return err
		}
		if _, collision := out[path]; collision {
			return fmt.Errorf("%w: nested key %q collides with another entry", ErrInvalidCatalog, path)
		}
		out[path] = typed
		return nil
	case map[string]any:
		return flattenNestedMap(path, typed, out)
	case map[string]string:
		return flattenNestedStringMap(path, typed, out)
	default:
		return fmt.Errorf("%w: message %q must be a string or nested map, got %T", ErrInvalidCatalog, path, value)
	}
}

func normalizeNestedCatalog(messages map[string]any) (map[string]string, error) {
	out := make(map[string]string)
	if err := flattenNestedMap("", messages, out); err != nil {
		return nil, err
	}
	return out, nil
}

func parseJSONCatalog(data []byte) (map[string]string, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: catalog JSON is not valid UTF-8", ErrInvalidCatalog)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: invalid JSON: %v", ErrInvalidCatalog, err)
	}
	if delim, ok := token.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("%w: top-level JSON value must be an object", ErrInvalidCatalog)
	}
	out := make(map[string]string)
	if err := parseJSONCatalogObject(decoder, "", out); err != nil {
		return nil, err
	}
	if extra, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, fmt.Errorf("%w: trailing catalog JSON data: %v", ErrInvalidCatalog, err)
		}
		return nil, fmt.Errorf("%w: trailing catalog JSON data after top-level object: %v", ErrInvalidCatalog, extra)
	}
	return out, nil
}

func parseJSONCatalogObject(decoder *json.Decoder, prefix string, out map[string]string) error {
	seen := make(map[string]struct{})
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("%w: invalid JSON object key: %v", ErrInvalidCatalog, err)
		}
		key, ok := keyToken.(string)
		if !ok {
			return fmt.Errorf("%w: JSON object key is not a string", ErrInvalidCatalog)
		}
		if key == "" {
			return fmt.Errorf("%w: %w: message key is empty", ErrInvalidCatalog, ErrInvalidKey)
		}
		if _, duplicate := seen[key]; duplicate {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			return fmt.Errorf("%w: duplicate JSON key at %q", ErrInvalidCatalog, path)
		}
		seen[key] = struct{}{}
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		valueToken, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("%w: invalid JSON value for %q: %v", ErrInvalidCatalog, path, err)
		}
		switch value := valueToken.(type) {
		case json.Delim:
			if value != '{' {
				return fmt.Errorf("%w: message %q must be a string or object, got array", ErrInvalidCatalog, path)
			}
			if err := parseJSONCatalogObject(decoder, path, out); err != nil {
				return err
			}
		case string:
			if err := validateCatalogEntry(path, value); err != nil {
				return err
			}
			if _, collision := out[path]; collision {
				return fmt.Errorf("%w: nested key %q collides with another entry", ErrInvalidCatalog, path)
			}
			out[path] = value
		default:
			return fmt.Errorf("%w: message %q must be a string or object", ErrInvalidCatalog, path)
		}
	}
	endToken, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("%w: invalid JSON object terminator: %v", ErrInvalidCatalog, err)
	}
	if delim, ok := endToken.(json.Delim); !ok || delim != '}' {
		return fmt.Errorf("%w: invalid JSON object terminator", ErrInvalidCatalog)
	}
	return nil
}

// LoadCatalog replaces the flat message catalog for locale. Messages are
// keyed directly by message key (dotted keys such as "home.title" are normal).
// Loading is all-or-nothing: validation failures leave the previous catalog
// intact. A nil map installs an empty catalog.
func (s *Service) LoadCatalog(locale string, messages map[string]string) error {
	if err := s.ensureRuntime("Service.LoadCatalog"); err != nil {
		return err
	}
	parsed, err := ParseLocale(locale)
	if err != nil {
		return err
	}
	catalog, err := normalizeFlatCatalog(messages)
	if err != nil {
		return err
	}
	s.catalogsMu.Lock()
	s.catalogs[parsed] = catalog
	s.catalogsMu.Unlock()
	return nil
}

// LoadNestedCatalog replaces the catalog for locale from a nested Go map.
// Object maps are flattened with '.' separators; leaf values must be strings.
// Both map[string]any and map[string]string are accepted at any nesting level.
func (s *Service) LoadNestedCatalog(locale string, messages map[string]any) error {
	if err := s.ensureRuntime("Service.LoadNestedCatalog"); err != nil {
		return err
	}
	parsed, err := ParseLocale(locale)
	if err != nil {
		return err
	}
	catalog, err := normalizeNestedCatalog(messages)
	if err != nil {
		return err
	}
	s.catalogsMu.Lock()
	s.catalogs[parsed] = catalog
	s.catalogsMu.Unlock()
	return nil
}

// LoadJSONCatalog replaces the catalog for locale from a UTF-8 JSON object.
// Objects nest with '.' separators and leaves must be strings. Duplicate keys,
// flattened key collisions, non-string leaves, arrays and trailing data are
// rejected without changing the previous catalog.
func (s *Service) LoadJSONCatalog(locale string, data []byte) error {
	if err := s.ensureRuntime("Service.LoadJSONCatalog"); err != nil {
		return err
	}
	parsed, err := ParseLocale(locale)
	if err != nil {
		return err
	}
	catalog, err := parseJSONCatalog(data)
	if err != nil {
		return err
	}
	s.catalogsMu.Lock()
	s.catalogs[parsed] = catalog
	s.catalogsMu.Unlock()
	return nil
}

// LoadJSONCatalogFile reads and loads a JSON catalog file. File read failures
// wrap ErrCatalogIO; parse and validation failures wrap ErrInvalidCatalog.
func (s *Service) LoadJSONCatalogFile(locale, path string) error {
	if err := s.ensureRuntime("Service.LoadJSONCatalogFile"); err != nil {
		return err
	}
	parsed, err := ParseLocale(locale)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrCatalogIO, path, err)
	}
	catalog, err := parseJSONCatalog(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	s.catalogsMu.Lock()
	s.catalogs[parsed] = catalog
	s.catalogsMu.Unlock()
	return nil
}

// CatalogLocales returns the canonical locale tags that currently have a
// catalog, sorted lexicographically. It returns nil for a closed service.
func (s *Service) CatalogLocales() []Locale {
	if s == nil || s.closed.Load() {
		return nil
	}
	s.catalogsMu.RLock()
	locales := make([]Locale, 0, len(s.catalogs))
	for locale := range s.catalogs {
		locales = append(locales, locale)
	}
	s.catalogsMu.RUnlock()
	sort.Slice(locales, func(i, j int) bool { return locales[i] < locales[j] })
	return locales
}
