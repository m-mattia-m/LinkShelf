package config

import (
	"net/url"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// redacted replaces every secret in the configuration shown to admins.
const redacted = "***"

// RedactedYAML returns the applied configuration as YAML, with every secret replaced.
//
// It is built from Configuration and never from the loaded keys, which also hold
// every environment variable of the process. A secret is a field tagged json:"-".
// Passwords and query values inside URLs and database.params are replaced too.
func RedactedYAML() (string, error) {
	cfg := Get()
	// The value may come from an environment variable as a string.
	if limit, err := DefaultMaxShelves(); err == nil {
		cfg.Limits.DefaultMaxShelves = nil
		if limit != nil {
			cfg.Limits.DefaultMaxShelves = *limit
		}
	}
	cfg.Database.Params = redactParams(cfg.Database.Params)
	redact(reflect.ValueOf(&cfg).Elem())

	out, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// redact walks v and replaces secret fields and the credentials of URLs. Unset
// secrets stay empty, so an admin can tell that they are missing.
func redact(v reflect.Value) {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Field(i)
			if v.Type().Field(i).Tag.Get("json") == "-" {
				if !field.IsZero() {
					field.SetString(redacted)
				}
				continue
			}
			redact(field)
		}
	case reflect.Slice:
		for i := range v.Len() {
			redact(v.Index(i))
		}
	case reflect.String:
		v.SetString(redactUrl(v.String()))
	}
}

// redactUrl hides the userinfo and query values of a URL, and leaves anything else alone.
func redactUrl(raw string) string {
	if !strings.Contains(raw, "://") {
		return raw
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		// It cannot be taken apart, so none of it is safe to show.
		return redacted
	}
	if u.User == nil && u.RawQuery == "" {
		return raw
	}
	if u.User != nil {
		u.User = url.User(redacted)
	}
	if u.RawQuery != "" {
		u.RawQuery = redactParams(u.RawQuery)
	}
	return u.String()
}

// harmlessParams are database parameters whose values are shown.
var harmlessParams = map[string]bool{
	"sslmode": true, "charset": true, "parsetime": true, "loc": true, "tls": true,
	"timeout": true, "connect_timeout": true, "collation": true, "search_path": true,
}

// redactParams hides the value of every parameter which is not known to be harmless.
func redactParams(raw string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, "&")
	for i, part := range parts {
		name, value, found := strings.Cut(part, "=")
		switch {
		case !found:
			parts[i] = redacted
		case value != "" && !harmlessParams[strings.ToLower(name)]:
			parts[i] = name + "=" + redacted
		}
	}
	return strings.Join(parts, "&")
}
