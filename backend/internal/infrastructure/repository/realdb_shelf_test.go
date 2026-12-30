//go:build realdb

package repository

import (
	"backend/internal/infrastructure/api/model"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func realDBTestUser(t *testing.T) string {
	t.Helper()
	id, err := TestRepository.UserRepository.Create(model.UserBase{
		Email:     "realdb-shelf-" + uuid.NewString() + "@example.com",
		FirstName: "Shelf",
		LastName:  "Owner",
	}, "hashed", "user", nil)
	require.NoError(t, err)
	return id
}

func Test_RealDB_ShelfRepository_CRUD(t *testing.T) {
	repo := TestRepository.ShelfRepository
	userId := realDBTestUser(t)

	id, err := repo.Create(&model.Shelf{
		PublicShelf: model.PublicShelf{Title: "My Shelf"},
		UserId:      userId,
	})
	require.NoError(t, err)
	require.NotEmpty(t, id)

	fetched, err := repo.Get(id)
	require.NoError(t, err)
	require.NotNil(t, fetched)
	require.Equal(t, "My Shelf", fetched.Title)
	require.Equal(t, "", fetched.Path, "an unset path must read back as empty string, not NULL/garbage")
	require.Equal(t, "", fetched.Domain)
	require.Equal(t, "", fetched.DomainId)

	fetched.Title = "Renamed"
	fetched.Path = "renamed-path"
	require.NoError(t, repo.Update(fetched))

	updated, err := repo.Get(id)
	require.NoError(t, err)
	require.Equal(t, "Renamed", updated.Title)
	require.Equal(t, "renamed-path", updated.Path)

	byPath, err := repo.GetByPath("RENAMED-PATH")
	require.NoError(t, err, "GetByPath is documented as case-insensitive")
	require.NotNil(t, byPath)
	require.Equal(t, id, byPath.Id)

	shelves, err := repo.ListByUserId(userId)
	require.NoError(t, err)
	require.Len(t, shelves, 1)

	all, err := repo.List()
	require.NoError(t, err)
	require.NotEmpty(t, all)

	require.NoError(t, repo.Delete(updated))
	deleted, err := repo.Get(id)
	require.NoError(t, err)
	require.Nil(t, deleted)
}

func Test_RealDB_ShelfRepository_UnsetPathAndDomain_AllowMultiple(t *testing.T) {
	repo := TestRepository.ShelfRepository
	userId := realDBTestUser(t)

	id1, err := repo.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "A"}, UserId: userId})
	require.NoError(t, err)
	id2, err := repo.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "B"}, UserId: userId})
	require.NoError(t, err)
	require.NotEqual(t, id1, id2, "two shelves with no path must both be creatable")
}

func Test_RealDB_ShelfRepository_DuplicatePath_IsRejected(t *testing.T) {
	repo := TestRepository.ShelfRepository
	userId := realDBTestUser(t)
	path := "taken-" + uuid.NewString()

	_, err := repo.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "First", Path: path}, UserId: userId})
	require.NoError(t, err)

	_, err = repo.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "Second", Path: path}, UserId: userId})
	require.Error(t, err, "a second shelf with the same non-empty path must be rejected by the DB's unique constraint")
}

func realDBDomain(t *testing.T, userId, name string) *model.Domain {
	t.Helper()
	domain := &model.Domain{UserId: userId, Name: name}
	_, err := TestRepository.CustomDomainRepository.Create(domain)
	require.NoError(t, err)
	return domain
}

func Test_RealDB_ShelfRepository_PathsOnADomain(t *testing.T) {
	repo := TestRepository.ShelfRepository
	userId := realDBTestUser(t)
	domain := realDBDomain(t, userId, "paths-"+uuid.NewString()+".example.com")
	other := realDBDomain(t, userId, "other-"+uuid.NewString()+".example.com")

	create := func(domainId, path string) (string, error) {
		return repo.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "T", Path: path}, DomainId: domainId, UserId: userId})
	}

	root, err := create(domain.Id, "")
	require.NoError(t, err)
	_, err = create(domain.Id, "")
	require.Error(t, err, "only one shelf can be the root")

	music, err := create(domain.Id, "Music")
	require.NoError(t, err)
	_, err = create(domain.Id, "music")
	require.Error(t, err, "paths on a domain are unique regardless of case")

	// The same places are free on another domain and on the instance.
	_, err = create(other.Id, "")
	require.NoError(t, err)
	_, err = create(other.Id, "music")
	require.NoError(t, err)
	instance := "music-" + uuid.NewString()
	_, err = create("", instance)
	require.NoError(t, err)
	_, err = create(domain.Id, instance)
	require.NoError(t, err)

	found, err := repo.GetByDomain(domain.Name, "", false)
	require.NoError(t, err)
	require.Equal(t, root, found.Id)
	require.Equal(t, domain.Name, found.Domain)
	require.Equal(t, domain.Id, found.DomainId)

	found, err = repo.GetByDomain(domain.Name, "MUSIC", false)
	require.NoError(t, err)
	require.Equal(t, music, found.Id)

	found, err = repo.GetByDomain(domain.Name, "", true)
	require.NoError(t, err)
	require.Nil(t, found, "not ready yet")

	for path, excluded := range map[string]string{"": root, "music": music} {
		taken, err := repo.PathInUseOnDomain(domain.Id, path, "")
		require.NoError(t, err)
		require.True(t, taken, path)
		taken, err = repo.PathInUseOnDomain(domain.Id, path, excluded)
		require.NoError(t, err)
		require.False(t, taken, "a shelf doesn't conflict with itself")
	}

	// A domain path is not an instance path.
	byPath, err := repo.GetByPath("Music")
	require.NoError(t, err)
	require.Nil(t, byPath)
}

func Test_RealDB_CustomDomainRepository(t *testing.T) {
	repo := TestRepository.CustomDomainRepository
	userId, otherId := realDBTestUser(t), realDBTestUser(t)
	name := "claimed-" + uuid.NewString() + ".example.com"
	ready := model.DomainStatus{State: model.DomainStateReady, Records: []model.DomainRecord{}}

	first := realDBDomain(t, userId, name)
	_, err := repo.Create(&model.Domain{UserId: userId, Name: name})
	require.Error(t, err, "one account has a domain once")
	second := realDBDomain(t, otherId, name)

	fetched, err := repo.Get(first.Id)
	require.NoError(t, err)
	require.Nil(t, fetched.Status, "nothing reported yet")

	status := model.DomainStatus{State: model.DomainStatePending, Reason: "txt_missing", Message: "set it",
		Records: []model.DomainRecord{{Type: "TXT", Name: "_c." + name, Value: "v"}}}
	updated, err := repo.SetStatus(first.Id, name, status, 1700000000)
	require.NoError(t, err)
	require.True(t, updated)
	fetched, err = repo.Get(first.Id)
	require.NoError(t, err)
	require.Equal(t, &status, fetched.Status)
	require.EqualValues(t, 1700000000, fetched.UpdatedAt)

	updated, err = repo.SetStatus(first.Id, "other-"+name, status, 1)
	require.NoError(t, err)
	require.False(t, updated)

	updated, err = repo.SetStatus(first.Id, name, ready, 2)
	require.NoError(t, err)
	require.True(t, updated)
	_, err = repo.SetStatus(second.Id, name, ready, 2)
	require.Error(t, err, "only one account can be ready on a name")

	inUse, err := repo.ReadyNameInUse(name, first.Id)
	require.NoError(t, err)
	require.False(t, inUse)
	inUse, err = repo.ReadyNameInUse(name, second.Id)
	require.NoError(t, err)
	require.True(t, inUse)

	page, err := repo.ListPage(first.Id, 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, second.Id, page[0].Id)

	shelfId, err := TestRepository.ShelfRepository.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "Root"}, DomainId: first.Id, UserId: userId})
	require.NoError(t, err)
	count, err := repo.ShelfCount(first.Id)
	require.NoError(t, err)
	require.Equal(t, 1, count)

	shelf, err := TestRepository.ShelfRepository.Get(shelfId)
	require.NoError(t, err)
	require.Equal(t, model.DomainStateReady, shelf.DomainStatus.State, "a shelf shows its domain's status")
}

func Test_RealDB_DeletingAUserRemovesShelvesAndDomains(t *testing.T) {
	userId := realDBTestUser(t)
	domain := realDBDomain(t, userId, "gone-"+uuid.NewString()+".example.com")
	for _, path := range []string{"", "music"} {
		_, err := TestRepository.ShelfRepository.Create(&model.Shelf{PublicShelf: model.PublicShelf{Title: "T", Path: path}, DomainId: domain.Id, UserId: userId})
		require.NoError(t, err)
	}

	require.NoError(t, TestRepository.UserRepository.Delete(&model.User{Id: userId}))

	gone, err := TestRepository.CustomDomainRepository.Get(domain.Id)
	require.NoError(t, err)
	require.Nil(t, gone)
}
