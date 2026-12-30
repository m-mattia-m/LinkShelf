package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type recordingPublisher struct{ events []recordedEvent }

type recordedEvent struct {
	typ  string
	data domainChangedData
}

func (p *recordingPublisher) Publish(eventType string, data any) {
	p.events = append(p.events, recordedEvent{typ: eventType, data: data.(domainChangedData)})
}

func requireReady(t *testing.T, enabled bool) {
	t.Helper()
	config.Reset()
	t.Cleanup(config.Reset)
	config.Set("customDomains.requireReady", enabled)
}

func ownedDomain() *model.Domain {
	return &model.Domain{Id: "domain-1", UserId: "user-1", Name: "profile.example.com"}
}

func Test_Unit_Domain_Create(t *testing.T) {
	t.Run("is normalized, stored and announced", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, false)
		events := &recordingPublisher{}
		svc.Service.Events = events

		svc.CustomDomainRepository.EXPECT().UserHasName("user-1", "profile.example.com").Return(false, nil)
		svc.CustomDomainRepository.EXPECT().NameInUse("profile.example.com", "").Return(false, nil)
		svc.CustomDomainRepository.EXPECT().Create(gomock.Any()).DoAndReturn(func(d *model.Domain) (string, error) {
			d.Id = "domain-1"
			return d.Id, nil
		})

		created, err := svc.Service.CustomDomainService.Create("user-1", " Profile.Example.com:443/ ")

		require.NoError(t, err)
		require.Equal(t, "profile.example.com", created.Name)
		require.Equal(t, "user-1", created.UserId)
		require.Equal(t, []recordedEvent{{EventDomainChanged, domainChangedData{DomainId: "domain-1", OwnerId: "user-1", Domain: "profile.example.com"}}}, events.events)
	})

	t.Run("a domain of another account is a conflict", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, false)

		svc.CustomDomainRepository.EXPECT().UserHasName("user-1", "profile.example.com").Return(false, nil)
		svc.CustomDomainRepository.EXPECT().NameInUse("profile.example.com", "").Return(true, nil)

		_, err := svc.Service.CustomDomainService.Create("user-1", "profile.example.com")
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("with requireReady others may claim it too, the owner only once", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, true)

		// No NameInUse call: the mock would fail the test on one.
		svc.CustomDomainRepository.EXPECT().UserHasName("user-1", "profile.example.com").Return(false, nil)
		svc.CustomDomainRepository.EXPECT().Create(gomock.Any()).Return("domain-1", nil)
		_, err := svc.Service.CustomDomainService.Create("user-1", "profile.example.com")
		require.NoError(t, err)

		svc.CustomDomainRepository.EXPECT().UserHasName("user-1", "profile.example.com").Return(true, nil)
		_, err = svc.Service.CustomDomainService.Create("user-1", "profile.example.com")
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("invalid names and the instance's own hosts are rejected before the database is asked", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, false)
		config.Set("app.frontendUrl", "https://linkshelf.example.com")

		for _, name := range []string{"", "localhost", "1.2.3.4", "https://x.example.com", "linkshelf.example.com"} {
			_, err := svc.Service.CustomDomainService.Create("user-1", name)
			require.ErrorIs(t, err, ErrInvalidInput, name)
		}
	})
}

func Test_Unit_Domain_Delete(t *testing.T) {
	t.Run("an unused domain is removed and announced", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		events := &recordingPublisher{}
		svc.Service.Events = events

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		svc.CustomDomainRepository.EXPECT().ShelfCount("domain-1").Return(0, nil)
		svc.CustomDomainRepository.EXPECT().Delete("domain-1").Return(nil)

		require.NoError(t, svc.Service.CustomDomainService.Delete("domain-1", "user-1", false))
		require.Equal(t, "profile.example.com", events.events[0].data.PreviousDomain)
		require.Empty(t, events.events[0].data.Domain)
	})

	t.Run("a domain with shelves stays", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		svc.CustomDomainRepository.EXPECT().ShelfCount("domain-1").Return(2, nil)

		require.ErrorIs(t, svc.Service.CustomDomainService.Delete("domain-1", "user-1", false), ErrConflict)
	})

	t.Run("only the owner or an admin may delete it", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		require.ErrorIs(t, svc.Service.CustomDomainService.Delete("domain-1", "user-2", false), ErrForbidden)

		svc.CustomDomainRepository.EXPECT().Get("nope").Return(nil, nil)
		require.ErrorIs(t, svc.Service.CustomDomainService.Delete("nope", "user-1", false), ErrNotFound)
	})
}

func Test_Unit_Domain_IsServed(t *testing.T) {
	svc := NewMockService(t)
	defer svc.Ctrl.Finish()

	requireReady(t, false)
	config.Set("app.frontendUrl", "https://linkshelf.example.com")
	svc.CustomDomainRepository.EXPECT().NameInUse("profile.example.com", "").Return(true, nil)
	served, err := svc.Service.CustomDomainService.IsServed("Profile.example.com")
	require.NoError(t, err)
	require.True(t, served)

	// Neither a non-domain nor the instance itself is looked up.
	for _, host := range []string{"localhost", "linkshelf.example.com"} {
		served, err = svc.Service.CustomDomainService.IsServed(host)
		require.NoError(t, err)
		require.False(t, served, host)
	}

	requireReady(t, true)
	svc.CustomDomainRepository.EXPECT().ReadyNameInUse("profile.example.com", "").Return(false, errors.New("db unavailable"))
	_, err = svc.Service.CustomDomainService.IsServed("profile.example.com")
	require.ErrorContains(t, err, "db unavailable")
}

func Test_Unit_Shelf_OnADomain(t *testing.T) {
	create := func(t *testing.T, path string, prepare func(svc *MockService)) error {
		t.Helper()
		svc := NewMockService(t)
		t.Cleanup(svc.Ctrl.Finish)
		userBasedPaths(t, false)
		svc.UserRepository.EXPECT().Get("user-1").Return(&model.User{Id: "user-1"}, nil)
		prepare(svc)
		_, err := svc.Service.ShelfService.Create("user-1", shelfOnDomain("domain-1", path))
		return err
	}
	owned := func(svc *MockService) {
		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
	}

	t.Run("a path on it only has to be free on that domain", func(t *testing.T) {
		require.NoError(t, create(t, "music", func(svc *MockService) {
			owned(svc)
			svc.ShelfRepository.EXPECT().PathInUseOnDomain("domain-1", "music", "").Return(false, nil)
			svc.ShelfRepository.EXPECT().Create(gomock.Any()).Return("shelf-1", nil)
		}))
	})

	t.Run("only one shelf can be its root", func(t *testing.T) {
		err := create(t, "", func(svc *MockService) {
			owned(svc)
			svc.ShelfRepository.EXPECT().PathInUseOnDomain("domain-1", "", "").Return(true, nil)
		})
		require.ErrorIs(t, err, ErrConflict)
		require.ErrorContains(t, err, "root")
	})

	t.Run("a taken path is a conflict", func(t *testing.T) {
		err := create(t, "music", func(svc *MockService) {
			owned(svc)
			svc.ShelfRepository.EXPECT().PathInUseOnDomain("domain-1", "music", "").Return(true, nil)
		})
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("the frontend's own pages can't be shadowed", func(t *testing.T) {
		require.ErrorIs(t, create(t, "about", owned), ErrInvalidInput)
	})

	t.Run("another account's domain can't be used", func(t *testing.T) {
		err := create(t, "", func(svc *MockService) {
			svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(&model.Domain{Id: "domain-1", UserId: "user-2"}, nil)
		})
		require.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("an unknown domain can't be used", func(t *testing.T) {
		err := create(t, "", func(svc *MockService) {
			svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(nil, nil)
		})
		require.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("an unchanged place isn't checked again, a moved one is", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		userBasedPaths(t, false)
		stored := &model.Shelf{PublicShelf: model.PublicShelf{Id: "shelf-1", Path: "music"}, DomainId: "domain-1", UserId: "user-1"}
		svc.UserRepository.EXPECT().Get("user-1").Return(&model.User{Id: "user-1"}, nil).Times(2)
		svc.ShelfRepository.EXPECT().Get("shelf-1").Return(stored, nil).AnyTimes()
		svc.ThemeRepository.EXPECT().Get(gomock.Any()).Return(nil, nil).AnyTimes()
		svc.ShelfRepository.EXPECT().Update(gomock.Any()).Return(nil).Times(2)

		_, err := svc.Service.ShelfService.Update("shelf-1", "user-1", false, shelfOnDomain("domain-1", "music"))
		require.NoError(t, err)

		// Off the domain, the same path is checked against the instance.
		svc.ShelfRepository.EXPECT().PathInUse("music", "shelf-1").Return(false, nil)
		_, err = svc.Service.ShelfService.Update("shelf-1", "user-1", false, shelfWithPath("music"))
		require.NoError(t, err)
	})
}

func Test_Unit_Shelf_GetByDomain(t *testing.T) {
	t.Run("resolves the root and a path, with the theme", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		userBasedPaths(t, true) // a domain doesn't depend on the setting

		svc.ShelfRepository.EXPECT().GetByDomain("profile.example.com:9443", "", false).Return(&model.Shelf{PublicShelf: model.PublicShelf{Id: "root"}}, nil)
		shelf, err := svc.Service.ShelfService.GetByDomain(" Profile.Example.com:9443/ ", "")
		require.NoError(t, err)
		require.Equal(t, "root", shelf.Id)

		svc.ShelfRepository.EXPECT().GetByDomain("profile.example.com", "music", false).Return(nil, nil)
		shelf, err = svc.Service.ShelfService.GetByDomain("profile.example.com", "music")
		require.NoError(t, err)
		require.Nil(t, shelf)
	})

	t.Run("with requireReady only ready domains answer", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, true)

		svc.ShelfRepository.EXPECT().GetByDomain("profile.example.com", "", true).Return(nil, nil)
		_, err := svc.Service.ShelfService.GetByDomain("profile.example.com", "")
		require.NoError(t, err)
	})

	t.Run("the instance's own hosts and non-domains are never looked up", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		userBasedPaths(t, false)
		config.Set("app.frontendUrl", "https://linkshelf.example.com")

		for _, host := range []string{"linkshelf.example.com", "localhost", "1.2.3.4", ""} {
			shelf, err := svc.Service.ShelfService.GetByDomain(host, "")
			require.NoError(t, err, host)
			require.Nil(t, shelf, host)
		}
	})
}

func Test_Unit_Domain_SetStatus(t *testing.T) {
	status := model.DomainStatus{State: "pending", Reason: "txt_missing", Records: []model.DomainRecord{{Type: "TXT", Name: "n", Value: "v"}}}

	t.Run("stores the status and answers the item", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, true)

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		svc.CustomDomainRepository.EXPECT().SetStatus("domain-1", "profile.example.com", status, gomock.Any()).Return(true, nil)

		item, err := svc.Service.CustomDomainService.SetStatus("Profile.Example.com", "domain-1", status)
		require.NoError(t, err)
		require.Equal(t, "domain-1", item.DomainId)
		require.Equal(t, "user-1", item.OwnerId)
		require.Equal(t, "pending", item.Status.State)
		require.Equal(t, "profile.example.com", item.Status.ObservedDomain)
	})

	t.Run("a gone or different domain is a conflict", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, true)

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(nil, nil)
		_, err := svc.Service.CustomDomainService.SetStatus("profile.example.com", "domain-1", status)
		require.ErrorIs(t, err, ErrConflict)

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		_, err = svc.Service.CustomDomainService.SetStatus("other.example.com", "domain-1", status)
		require.ErrorIs(t, err, ErrConflict)

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		svc.CustomDomainRepository.EXPECT().SetStatus("domain-1", "profile.example.com", status, gomock.Any()).Return(false, nil)
		_, err = svc.Service.CustomDomainService.SetStatus("profile.example.com", "domain-1", status)
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("only one account can be ready on a name", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		requireReady(t, true)

		svc.CustomDomainRepository.EXPECT().Get("domain-1").Return(ownedDomain(), nil)
		svc.CustomDomainRepository.EXPECT().ReadyNameInUse("profile.example.com", "domain-1").Return(true, nil)

		_, err := svc.Service.CustomDomainService.SetStatus("profile.example.com", "domain-1", model.DomainStatus{State: "ready"})
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("unknown states and too many records are invalid", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()

		_, err := svc.Service.CustomDomainService.SetStatus("profile.example.com", "domain-1", model.DomainStatus{State: "done"})
		require.ErrorIs(t, err, ErrInvalidInput)

		big := model.DomainStatus{State: "pending"}
		for range 10 {
			big.Records = append(big.Records, model.DomainRecord{Type: "TXT", Name: "n", Value: string(make([]byte, 600))})
		}
		_, err = svc.Service.CustomDomainService.SetStatus("profile.example.com", "domain-1", big)
		require.ErrorIs(t, err, ErrInvalidInput)
	})
}

func Test_Unit_Domain_ListService_Paginates(t *testing.T) {
	svc := NewMockService(t)
	defer svc.Ctrl.Finish()

	id1, id2, id3 := uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String(), uuid.Must(uuid.NewV7()).String()
	rows := []model.Domain{
		{Id: id1, UserId: "u", Name: "a.example.com"},
		{Id: id2, UserId: "u", Name: "b.example.com", Status: &model.DomainStatus{State: "ready"}, UpdatedAt: 4102444800},
		{Id: id3, UserId: "u", Name: "c.example.com"},
	}
	// One more than asked for, to learn whether a next page exists.
	svc.CustomDomainRepository.EXPECT().ListPage("", 3).Return(rows, nil)
	svc.CustomDomainRepository.EXPECT().ListPage(id2, 3).Return(rows[2:], nil)

	items, next, err := svc.Service.CustomDomainService.ListService("", 2)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, id2, next)
	require.Equal(t, "", items[0].Status.State, "nothing reported yet")
	require.Equal(t, "2100-01-01T00:00:00Z", items[1].UpdatedAt)
	require.NotEqual(t, "1970-01-01T00:00:00Z", items[0].CreatedAt, "taken from the UUIDv7")
	require.NotNil(t, items[0].Status.Records)

	items, next, err = svc.Service.CustomDomainService.ListService(next, 2)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Empty(t, next)
}

func Test_Unit_Domain_DeletingAUser(t *testing.T) {
	t.Run("reports the domains of the account", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		events := &recordingPublisher{}
		svc.Service.Events = events

		svc.CustomDomainRepository.EXPECT().ListByUserId("user-1").Return([]model.Domain{*ownedDomain()}, nil)
		svc.UserRepository.EXPECT().Delete(gomock.Any()).Return(nil)

		require.NoError(t, svc.Service.UserService.Delete(&model.User{Id: "user-1"}))
		require.Len(t, events.events, 1)
		require.Equal(t, "profile.example.com", events.events[0].data.PreviousDomain)
	})

	t.Run("a failed delete reports nothing", func(t *testing.T) {
		svc := NewMockService(t)
		defer svc.Ctrl.Finish()
		events := &recordingPublisher{}
		svc.Service.Events = events

		svc.CustomDomainRepository.EXPECT().ListByUserId("user-1").Return([]model.Domain{*ownedDomain()}, nil)
		svc.UserRepository.EXPECT().Delete(gomock.Any()).Return(errors.New("boom"))

		require.Error(t, svc.Service.UserService.Delete(&model.User{Id: "user-1"}))
		require.Empty(t, events.events)
	})
}
