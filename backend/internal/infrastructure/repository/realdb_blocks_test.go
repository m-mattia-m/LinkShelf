//go:build realdb

package repository

import (
	"backend/internal/infrastructure/api/model"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_RealDB_Blocks_RoundTrip(t *testing.T) {
	shelfId := realDBTestShelf(t)
	sectionId, err := TestRepository.SectionRepository.Create(&model.Section{
		SectionBase: model.SectionBase{Title: "Blocks", ShelfId: shelfId},
	})
	require.NoError(t, err)

	spacer := &model.Spacer{Variant: "line", Orientation: "vertical", LineStyle: "dotted", Thickness: 4, Size: 64}
	spacerId, err := TestRepository.LinkRepository.Create(&model.Link{LinkBase: model.LinkBase{
		Type: model.LinkTypeSpacer, Color: "#ff0000", Spacer: spacer, SectionId: sectionId,
	}})
	require.NoError(t, err)
	textId, err := TestRepository.LinkRepository.Create(&model.Link{LinkBase: model.LinkBase{
		Type: model.LinkTypeText, Content: "Grüezi **zäme** 👋", SectionId: sectionId,
	}})
	require.NoError(t, err)

	items, err := TestRepository.LinkRepository.ListByShelfId(shelfId)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.Equal(t, spacerId, items[0].Id)
	require.Equal(t, spacer, items[0].Spacer)
	require.Equal(t, textId, items[1].Id)
	require.Equal(t, "Grüezi **zäme** 👋", items[1].Content)
	require.Nil(t, items[1].Spacer)
	// The column is CHAR(7), which Postgres pads with spaces. An unset color has to stay unset,
	// or the edit dialogs reject it.
	require.Empty(t, items[1].Color)
	single, err := TestRepository.LinkRepository.Get(textId)
	require.NoError(t, err)
	require.Empty(t, single.Color)
}

// Editing a stored block: the unit of a width and a removed color have to stick.
func Test_RealDB_Blocks_Update(t *testing.T) {
	shelfId := realDBTestShelf(t)
	sectionId, err := TestRepository.SectionRepository.Create(&model.Section{
		SectionBase: model.SectionBase{Title: "Blocks", ShelfId: shelfId},
	})
	require.NoError(t, err)
	id, err := TestRepository.LinkRepository.Create(&model.Link{LinkBase: model.LinkBase{
		Type: model.LinkTypeSpacer, Color: "#ff0000", SectionId: sectionId,
		Spacer: &model.Spacer{Variant: "line", Orientation: "horizontal", LineStyle: "solid", Thickness: 1, Size: 48},
	}})
	require.NoError(t, err)

	stored, err := TestRepository.LinkRepository.Get(id)
	require.NoError(t, err)
	stored.Color = ""
	stored.Spacer.Size, stored.Spacer.SizeUnit = 50, "percent"
	require.NoError(t, TestRepository.LinkRepository.Update(stored))

	updated, err := TestRepository.LinkRepository.Get(id)
	require.NoError(t, err)
	require.Empty(t, updated.Color)
	require.Equal(t, 50, updated.Spacer.Size)
	require.Equal(t, "percent", updated.Spacer.SizeUnit)
}

func Test_RealDB_Shelf_SocialLinksAndImages(t *testing.T) {
	id := realDBTestShelf(t)
	repo := TestRepository.ShelfRepository

	shelf, err := repo.Get(id)
	require.NoError(t, err)
	require.Empty(t, shelf.SocialLinks)
	require.Empty(t, shelf.FaviconUrl)

	shelf.SocialLinks = map[string]string{"instagram": "https://www.instagram.com/jane"}
	shelf.SocialInFooter = true
	require.NoError(t, repo.Update(shelf))
	require.NoError(t, repo.SetImage(id, ImageFavicon, "f.png"))
	require.NoError(t, repo.SetImage(id, ImageLogo, "l.png"))

	shelf, err = repo.Get(id)
	require.NoError(t, err)
	require.Equal(t, "https://www.instagram.com/jane", shelf.SocialLinks["instagram"])
	require.True(t, shelf.SocialInFooter)
	require.Equal(t, "/v1/files/f.png", shelf.FaviconUrl)
	require.Equal(t, "l.png", shelf.LogoFile)

	require.Error(t, repo.SetImage(id, ImageKind("title"), "x"))
}
