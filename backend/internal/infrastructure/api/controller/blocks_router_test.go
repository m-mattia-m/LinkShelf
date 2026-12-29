package controller

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// sendAsUser sends a request with a valid token through the real router, so that
// the request body is validated exactly as in production.
func sendAsUser(t *testing.T, router http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, url, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+signTestJWT(t, "user-1", model.RoleUser, time.Minute))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, request)
	return rec
}

// What the edit dialogs send has to pass validation, on create and on update.
func Test_Router_AcceptsEveryBlockTheDialogsSend(t *testing.T) {
	config.Reset()
	require.NoError(t, config.LoadConfig())
	t.Cleanup(config.Reset)

	bodies := map[string]string{
		"line in percent": `{"type":"spacer","title":"","link":"","color":"","sectionId":"s","spacer":{"variant":"line","orientation":"horizontal","lineStyle":"solid","thickness":1,"size":50,"sizeUnit":"percent"}}`,
		"one percent":     `{"type":"spacer","sectionId":"s","spacer":{"variant":"line","size":1,"sizeUnit":"percent"}}`,
		"line in pixels":  `{"type":"spacer","color":"#112233","sectionId":"s","spacer":{"variant":"line","orientation":"vertical","lineStyle":"dotted","thickness":16,"size":320,"sizeUnit":"px"}}`,
		"empty space":     `{"type":"spacer","sectionId":"s","spacer":{"variant":"empty","size":8}}`,
		"text":            `{"type":"text","content":"**Hi**","sectionId":"s"}`,
		"link, no color":  `{"type":"link","title":"T","link":"https://example.com","color":"","sectionId":"s"}`,
	}

	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			svc := NewMockDomainService(t)
			defer svc.Ctrl.Finish()
			router, err := Router(svc.Service)
			require.NoError(t, err)

			var sent model.LinkBase
			require.NoError(t, json.Unmarshal([]byte(body), &sent))
			check := func(got *model.Link) (*model.Link, error) {
				require.Equal(t, sent.Type, got.Type)
				require.Equal(t, sent.Spacer, got.Spacer)
				require.Equal(t, sent.Color, got.Color)
				return got, nil
			}
			svc.LinkService.EXPECT().Create("user-1", false, gomock.Any()).DoAndReturn(
				func(_ string, _ bool, got *model.Link) (*model.Link, error) { return check(got) })
			svc.LinkService.EXPECT().Update("link-1", "user-1", false, gomock.Any()).DoAndReturn(
				func(_, _ string, _ bool, got *model.Link) (*model.Link, error) { return check(got) })

			created := sendAsUser(t, router, http.MethodPost, "/v1/links", body)
			require.Less(t, created.Code, 300, created.Body.String())
			updated := sendAsUser(t, router, http.MethodPut, "/v1/links/link-1", body)
			require.Less(t, updated.Code, 300, updated.Body.String())
		})
	}
}

func Test_Router_RejectsAnUnknownSizeUnit(t *testing.T) {
	config.Reset()
	require.NoError(t, config.LoadConfig())
	t.Cleanup(config.Reset)

	svc := NewMockDomainService(t)
	defer svc.Ctrl.Finish()
	router, err := Router(svc.Service)
	require.NoError(t, err)

	rec := sendAsUser(t, router, http.MethodPost, "/v1/links",
		`{"type":"spacer","sectionId":"s","spacer":{"variant":"line","size":5,"sizeUnit":"em"}}`)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	require.Contains(t, rec.Body.String(), "sizeUnit")
}

type apiDocument struct {
	Paths      map[string]map[string]any `json:"paths"`
	Components struct {
		Schemas map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"schemas"`
	} `json:"components"`
}

// The frontend's client is generated from frontend/openapi-v3.json. A path or a
// field the two don't share shows up in the browser as a 404 or "unexpected property".
func Test_Router_MatchesTheFrontendsApiDescription(t *testing.T) {
	config.Reset()
	require.NoError(t, config.LoadConfig())
	t.Cleanup(config.Reset)

	svc := NewMockDomainService(t)
	defer svc.Ctrl.Finish()
	router, err := Router(svc.Service)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	require.Equal(t, http.StatusOK, rec.Code)

	raw, err := os.ReadFile("../../../../../frontend/openapi-v3.json")
	require.NoError(t, err)

	var served, described apiDocument
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &served))
	require.NoError(t, json.Unmarshal(raw, &described))

	operations := func(document apiDocument) []string {
		var out []string
		for path, methods := range document.Paths {
			for method := range methods {
				out = append(out, method+" "+path)
			}
		}
		slices.Sort(out)
		return out
	}
	fields := func(document apiDocument) []string {
		var out []string
		for name, schema := range document.Components.Schemas {
			for property := range schema.Properties {
				out = append(out, name+"."+property)
			}
		}
		slices.Sort(out)
		return out
	}

	const hint = "regenerate frontend/openapi-v3.json and the client (npm run openapi:generate)"
	require.Equal(t, operations(served), operations(described), hint)
	require.Equal(t, fields(served), fields(described), hint)
}
