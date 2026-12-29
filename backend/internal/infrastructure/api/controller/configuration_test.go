package controller

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The whole response is checked, as it is what travels over the network.
func Test_Router_Configuration_IsAdminOnlyAndHasNoSecrets(t *testing.T) {
	config.Reset()
	require.NoError(t, config.LoadConfig())
	t.Cleanup(config.Reset)
	config.Set("smtp.password", "s3cr3t-smtp")
	config.Set("database.password", "s3cr3t-database")

	svc := NewMockDomainService(t)
	defer svc.Ctrl.Finish()
	router, err := Router(svc.Service)
	require.NoError(t, err)

	get := func(token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/v1/settings/configuration", nil)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, request)
		return rec
	}

	require.Equal(t, http.StatusUnauthorized, get("").Code)
	require.Equal(t, http.StatusForbidden, get(signTestJWT(t, "user-1", model.RoleUser, time.Minute)).Code)

	rec := get(signTestJWT(t, "admin-1", model.RoleAdmin, time.Minute))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Contains(t, rec.Body.String(), "frontendUrl")
	require.NotContains(t, rec.Body.String(), "s3cr3t")
	require.NotContains(t, rec.Body.String(), config.String("authentication.jwtSecret"))
}
