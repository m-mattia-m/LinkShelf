package config

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every string field which looks like a secret has to be marked as one, so that a
// new setting cannot reach the configuration page by being forgotten.
func Test_Unit_Configuration_SecretsAreMarked(t *testing.T) {
	looksSecret := regexp.MustCompile(`(?i)password|secret|token|accesskey`)

	var walk func(typ reflect.Type, path string)
	walk = func(typ reflect.Type, path string) {
		switch typ.Kind() {
		case reflect.Slice:
			walk(typ.Elem(), path)
		case reflect.Struct:
			for i := range typ.NumField() {
				field := typ.Field(i)
				name := path + "." + field.Name
				if field.Type.Kind() == reflect.String && looksSecret.MatchString(field.Name) {
					require.Equal(t, "-", field.Tag.Get("json"), "%s must be tagged json:\"-\"", name)
				}
				walk(field.Type, name)
			}
		}
	}
	walk(reflect.TypeFor[Configuration](), "Configuration")
}

func Test_Unit_RedactedYAML(t *testing.T) {
	Reset()
	require.NoError(t, LoadConfig())
	t.Cleanup(Reset)

	secrets := map[string]string{
		"database.password":                      "s3cr3t-database",
		"authentication.jwtSecret":               "s3cr3t-jwt",
		"authentication.bootstrapAdmin.password": "s3cr3t-admin",
		"authentication.oidc.clientSecret":       "s3cr3t-oidc",
		"authentication.serviceToken.token":      "s3cr3t-service",
		"storage.s3.accessKeyId":                 "s3cr3t-keyid",
		"storage.s3.secretAccessKey":             "s3cr3t-accesskey",
		"smtp.password":                          "s3cr3t-smtp",
	}
	for key, value := range secrets {
		Set(key, value)
	}
	Set("webhooks.endpoints", []any{map[string]any{
		"url":    "https://user:s3cr3t-userinfo@hooks.example.com/in?key=s3cr3t-query",
		"secret": "s3cr3t-webhook",
	}})
	Set("database.params", "sslmode=disable&password=s3cr3t-param")
	// Environment variables are loaded as keys too and must not show up.
	Set("aws.secret.access.key", "s3cr3t-environment")

	out, err := RedactedYAML()

	require.NoError(t, err)
	require.NotContains(t, out, "s3cr3t")
	require.Contains(t, out, "jwtSecret: '***'")
	require.Contains(t, out, "params: sslmode=disable&password=***")
	require.Contains(t, out, "hooks.example.com/in")
	// Ordinary values stay readable.
	require.Contains(t, out, "frontendUrl:")
	require.Contains(t, out, "maxUploadBytes:")
}

func Test_Unit_RedactedYAML_UnsetSecretStaysEmpty(t *testing.T) {
	Reset()
	require.NoError(t, LoadConfig())
	t.Cleanup(Reset)
	Set("smtp.password", "")

	out, err := RedactedYAML()

	require.NoError(t, err)
	require.Contains(t, out, `password: ""`)
}
