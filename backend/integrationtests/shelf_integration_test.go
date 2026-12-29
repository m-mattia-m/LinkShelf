//go:build integration
// +build integration

package integrationtests

import (
	"backend/internal/infrastructure/api/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func Test_API_Shelf_Create(t *testing.T) {
	_, token := createTestUser(t)

	request := model.ShelfBase{
		Title:       "shelf-title-creation",
		Path:        "shelf-title-creation",
		Description: "A shelf created during API integration tests",
		ThemeId:     "",
		Icon:        "",
	}

	resp := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusCreated, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var shelfResp model.Shelf
	err = json.Unmarshal(body, &shelfResp)
	require.NoError(t, err)

	require.Equal(t, request.Title, shelfResp.Title)
}

func Test_API_Shelf_Update(t *testing.T) {
	userId, token := createTestUser(t)

	shelfId, err := TestService.ShelfService.Create(userId, &model.Shelf{
		PublicShelf: model.PublicShelf{
			Title:       "shelf-title-update",
			Path:        "shelf-title-update",
			Description: "A shelf created during API integration tests",
			Icon:        "",
		},
		ThemeId: "",
	})
	require.NoError(t, err)

	request := model.ShelfBase{
		Title:       "shelf-title-updated",
		Path:        "shelf-title-updated",
		Description: "A shelf updated during API integration tests",
		ThemeId:     "",
		Icon:        "",
	}

	resp := doAuthedRequest(
		t,
		http.MethodPut,
		fmt.Sprintf("/v1/shelves/%s", shelfId),
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var shelfResp model.Shelf
	err = json.Unmarshal(body, &shelfResp)
	require.NoError(t, err)

	require.Equal(t, "shelf-title-updated", shelfResp.Title)
	require.Equal(t, "shelf-title-updated", shelfResp.Path)
	require.Equal(t, "A shelf updated during API integration tests", shelfResp.Description)
	require.Equal(t, "", shelfResp.ThemeId)
	require.Equal(t, "", shelfResp.Icon)
	require.Equal(t, shelfId, shelfResp.Id)

}

func Test_API_Shelf_Delete(t *testing.T) {
	userId, token := createTestUser(t)

	shelfId, err := TestService.ShelfService.Create(userId, &model.Shelf{
		PublicShelf: model.PublicShelf{
			Title:       "shelf-title-delete",
			Path:        "shelf-title-delete",
			Description: "A shelf created during API integration tests",
			Icon:        "",
		},
		ThemeId: "",
	})
	require.NoError(t, err)

	resp := doAuthedRequest(
		t,
		http.MethodDelete,
		fmt.Sprintf("/v1/shelves/%s", shelfId),
		nil,
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusNoContent, resp.StatusCode)

}

func Test_API_Shelf_Get(t *testing.T) {
	userId, token := createTestUser(t)

	shelfId, err := TestService.ShelfService.Create(userId, &model.Shelf{
		PublicShelf: model.PublicShelf{
			Title:       "shelf-title-get",
			Path:        "shelf-title-get",
			Description: "A shelf created during API integration tests",
			Icon:        "",
		},
		ThemeId: "",
	})
	require.NoError(t, err)

	resp := doAuthedRequest(
		t,
		http.MethodGet,
		fmt.Sprintf("/v1/shelves/%s", shelfId),
		nil,
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var shelfResp model.Shelf
	err = json.Unmarshal(body, &shelfResp)
	require.NoError(t, err)

	require.Equal(t, "shelf-title-get", shelfResp.Title)
	require.Equal(t, "shelf-title-get", shelfResp.Path)
	require.Equal(t, "A shelf created during API integration tests", shelfResp.Description)
	require.Equal(t, "", shelfResp.ThemeId)
	require.Equal(t, "", shelfResp.Icon)
	require.Equal(t, userId, shelfResp.UserId)
}

func Test_API_Shelf_Create_DuplicatePath_Conflict(t *testing.T) {
	_, token := createTestUser(t)

	request := model.ShelfBase{
		Title:       "shelf-title-duplicate-path",
		Path:        "shelf-duplicate-path",
		Description: "A shelf created during API integration tests",
		ThemeId:     "",
		Icon:        "",
	}

	resp := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	respConflict := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(respConflict.Body)

	require.Equal(t, http.StatusConflict, respConflict.StatusCode)
}

func Test_API_Shelf_Create_MissingTitle_Validation(t *testing.T) {
	_, token := createTestUser(t)

	request := model.ShelfBase{
		Title:       "",
		Path:        "shelf-missing-title",
		Description: "A shelf created during API integration tests",
		ThemeId:     "",
		Icon:        "",
	}

	resp := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
}

func Test_API_Shelf_Create_InvalidPath_Validation(t *testing.T) {
	_, token := createTestUser(t)

	request := model.ShelfBase{
		Title:       "shelf-invalid-path",
		Path:        "not a valid path!",
		Description: "A shelf created during API integration tests",
		ThemeId:     "",
		Icon:        "",
	}

	resp := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
}

func Test_API_Shelf_GetPublicByPath_Success(t *testing.T) {
	_, token := createTestUser(t)

	request := model.ShelfBase{
		Title:       "shelf-public-path",
		Path:        "Shelf-Public-Path",
		Description: "A public shelf description",
		ThemeId:     "",
		Icon:        "i-lucide-book-open",
	}

	createResp := doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(request)),
		token,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(createResp.Body)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)

	// path lookup is case-insensitive, and requires no authentication
	resp := doRequest(
		t,
		http.MethodGet,
		"/v1/shelves/by-path/shelf-public-path",
		nil,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var publicShelf model.PublicShelf
	err = json.Unmarshal(body, &publicShelf)
	require.NoError(t, err)

	require.Equal(t, "shelf-public-path", publicShelf.Title)
	require.Equal(t, "A public shelf description", publicShelf.Description)
	require.Equal(t, "i-lucide-book-open", publicShelf.Icon)
	require.Equal(t, "Shelf-Public-Path", publicShelf.Path)
	// No theme selected, so it resolves to nil.
	require.Nil(t, publicShelf.Theme)

	// the public payload must not leak internal fields
	require.NotContains(t, string(body), "userId")
	require.NotContains(t, string(body), "domain")
	require.NotContains(t, string(body), "themeId")
}

func Test_API_Shelf_GetPublicByPath_NotFound(t *testing.T) {
	resp := doRequest(
		t,
		http.MethodGet,
		"/v1/shelves/by-path/does-not-exist",
		nil,
	)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			t.Errorf("Failed to close response body: %v", err)
		}
	}(resp.Body)

	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

// uniqueSuffix is valid in a domain label and a path.
func uniqueSuffix() string {
	return strings.ToLower(uuid.NewString()[:8])
}

// createShelfRequest posts a shelf; the caller reads and closes the response.
func createShelfRequest(t *testing.T, token string, shelf model.ShelfBase) *http.Response {
	t.Helper()

	return doAuthedRequest(
		t,
		http.MethodPost,
		"/v1/shelves",
		strings.NewReader(ObjectToJSON(shelf)),
		token,
	)
}

// addDomain posts a domain; the caller reads and closes the response.
func addDomain(t *testing.T, token, name string) *http.Response {
	t.Helper()
	return doAuthedRequest(t, http.MethodPost, "/v1/domains", strings.NewReader(ObjectToJSON(model.DomainBase{Name: name})), token)
}

func createDomain(t *testing.T, token, name string) model.Domain {
	t.Helper()
	resp := addDomain(t, token, name)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var created model.Domain
	require.NoError(t, json.Unmarshal(raw, &created))
	return created
}

func publicStatus(t *testing.T, path string) int {
	t.Helper()
	resp := doRequest(t, http.MethodGet, path, nil)
	defer resp.Body.Close()
	return resp.StatusCode
}

func Test_API_Domain_AddAndList(t *testing.T) {
	userId, token := createTestUser(t)
	_, otherToken := createTestUser(t)
	suffix := uniqueSuffix()

	created := createDomain(t, token, "  Profile-"+suffix+".Example.com:9443/ ")
	require.Equal(t, "profile-"+suffix+".example.com:9443", created.Name)
	require.Equal(t, userId, created.UserId)

	taken := addDomain(t, otherToken, strings.ToUpper(created.Name))
	defer taken.Body.Close()
	require.Equal(t, http.StatusConflict, taken.StatusCode, "a domain belongs to one account")

	for _, bad := range []string{"localhost", "1.2.3.4", "*.example.com", "https://profile.example.com", "profile.example.com/path", "profile.example.com:99999", "profile_x.example.com"} {
		resp := addDomain(t, token, bad)
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, bad)
		resp.Body.Close()
	}

	list := doAuthedRequest(t, http.MethodGet, "/v1/domains", nil, otherToken)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	require.NoError(t, err)
	require.NotContains(t, string(raw), created.Name, "others don't see it")

	require.Equal(t, http.StatusOK, publicStatus(t, "/v1/domains/by-name/"+created.Name))
	require.Equal(t, http.StatusNotFound, publicStatus(t, "/v1/domains/by-name/profile-"+suffix+".example.com"), "another port is another site")
}

func Test_API_Domain_SeveralShelvesAndOneRoot(t *testing.T) {
	userId, token := createTestUser(t)
	_, otherToken := createTestUser(t)
	suffix := uniqueSuffix()
	domain := createDomain(t, token, "multi-"+suffix+".example.com")

	create := func(token string, shelf model.ShelfBase) (int, model.Shelf) {
		resp := createShelfRequest(t, token, shelf)
		defer resp.Body.Close()
		var created model.Shelf
		raw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		_ = json.Unmarshal(raw, &created)
		return resp.StatusCode, created
	}

	status, root := create(token, model.ShelfBase{Title: "root", DomainId: domain.Id})
	require.Equal(t, http.StatusCreated, status)
	require.Equal(t, domain.Name, root.Domain)
	require.Empty(t, root.Path)

	status, music := create(token, model.ShelfBase{Title: "music", DomainId: domain.Id, Path: "Music"})
	require.Equal(t, http.StatusCreated, status)

	status, _ = create(token, model.ShelfBase{Title: "second root", DomainId: domain.Id})
	require.Equal(t, http.StatusConflict, status, "only one shelf is the root")
	status, _ = create(token, model.ShelfBase{Title: "same path", DomainId: domain.Id, Path: "music"})
	require.Equal(t, http.StatusConflict, status)
	status, _ = create(token, model.ShelfBase{Title: "reserved", DomainId: domain.Id, Path: "about"})
	require.Equal(t, http.StatusBadRequest, status)
	status, _ = create(otherToken, model.ShelfBase{Title: "not mine", DomainId: domain.Id, Path: "x"})
	require.Equal(t, http.StatusBadRequest, status)
	status, _ = create(token, model.ShelfBase{Title: "nowhere"})
	require.Equal(t, http.StatusBadRequest, status)

	// The same path is still free on the instance, and the other way round.
	status, instance := create(token, model.ShelfBase{Title: "instance", Path: "music-" + suffix})
	require.Equal(t, http.StatusCreated, status)
	status, _ = create(token, model.ShelfBase{Title: "on domain", DomainId: domain.Id, Path: "music-" + suffix})
	require.Equal(t, http.StatusCreated, status)

	lookup := doRequest(t, http.MethodGet, "/v1/shelves/by-domain/"+domain.Name+"/music", nil)
	defer lookup.Body.Close()
	require.Equal(t, http.StatusOK, lookup.StatusCode)
	raw, err := io.ReadAll(lookup.Body)
	require.NoError(t, err)
	var public model.PublicShelf
	require.NoError(t, json.Unmarshal(raw, &public))
	require.Equal(t, music.Id, public.Id)
	require.NotContains(t, string(raw), "userId")
	require.Equal(t, http.StatusOK, publicStatus(t, "/v1/shelves/by-domain/"+domain.Name))
	require.Equal(t, http.StatusNotFound, publicStatus(t, "/v1/shelves/by-path/music"), "a domain path is not an instance path")
	require.Equal(t, http.StatusOK, publicStatus(t, "/v1/shelves/by-path/"+instance.Path))

	// A used domain can't be deleted.
	del := func() int {
		resp := doAuthedRequest(t, http.MethodDelete, "/v1/domains/"+domain.Id, nil, token)
		defer resp.Body.Close()
		return resp.StatusCode
	}
	require.Equal(t, http.StatusConflict, del())

	// Moving every shelf off it, or deleting them, frees it.
	shelves, err := TestService.ShelfService.List(userId, false)
	require.NoError(t, err)
	for _, shelf := range shelves {
		if shelf.DomainId == domain.Id {
			resp := doAuthedRequest(t, http.MethodPut, "/v1/shelves/"+shelf.Id,
				strings.NewReader(ObjectToJSON(model.ShelfBase{Title: shelf.Title, Path: "moved-" + shelf.Id})), token)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			resp.Body.Close()
		}
	}
	require.Equal(t, http.StatusNoContent, del())
	require.Equal(t, http.StatusNotFound, publicStatus(t, "/v1/domains/by-name/"+domain.Name))
}

func Test_API_Domain_DeletingTheAccountRemovesEverything(t *testing.T) {
	userId, token := createTestUser(t)
	domain := createDomain(t, token, "gone-"+uniqueSuffix()+".example.com")
	shelf := createShelfRequest(t, token, model.ShelfBase{Title: "root", DomainId: domain.Id})
	shelf.Body.Close()
	require.Equal(t, http.StatusCreated, shelf.StatusCode)

	require.NoError(t, TestService.UserService.Delete(&model.User{Id: userId}))

	require.Equal(t, http.StatusNotFound, publicStatus(t, "/v1/domains/by-name/"+domain.Name))
}
