//go:build realdb

package repository

import (
	"backend/internal/infrastructure/api/model"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_RealDB_Analytics(t *testing.T) {
	repo := TestRepository.AnalyticsRepository
	shelfId := realDBTestShelf(t)
	sectionId, err := TestRepository.SectionRepository.Create(&model.Section{SectionBase: model.SectionBase{Title: "A", ShelfId: shelfId}})
	require.NoError(t, err)
	linkId, err := TestRepository.LinkRepository.Create(&model.Link{LinkBase: model.LinkBase{Title: "Blog", Link: "https://example.com", SectionId: sectionId}})
	require.NoError(t, err)

	salt, err := repo.DailySalt("2030-01-02", "first")
	require.NoError(t, err)
	again, err := repo.DailySalt("2030-01-02", "second")
	require.NoError(t, err)
	require.Equal(t, salt, again, "the first salt of a day wins")

	insert := func(day, kind, link, session, referrer, country string, at int64) {
		require.NoError(t, repo.Insert(model.AnalyticsEvent{
			ShelfId: shelfId, LinkId: link, Kind: kind, SessionId: session,
			Referrer: referrer, Country: country, Day: day, CreatedAt: at,
		}))
	}
	insert("2030-01-01", "view", "", "a", "example.org", "CH", 1)
	insert("2030-01-01", "view", "", "a", "", "", 2)
	insert("2030-01-01", "click", linkId, "a", "", "", 3)
	insert("2030-01-02", "view", "", "b", "example.org", "DE", 4)

	row := func(day, kind, item string, total int64) model.AnalyticsRow {
		return model.AnalyticsRow{ShelfId: shelfId, Day: day, Kind: kind, Item: item, Total: total}
	}
	want := []model.AnalyticsRow{
		row("2030-01-01", "view", "", 2), row("2030-01-01", "visitor", "", 1), row("2030-01-01", "link", linkId, 1),
		row("2030-01-01", "referrer", "", 1), row("2030-01-01", "referrer", "example.org", 1), row("2030-01-01", "country", "CH", 1),
		row("2030-01-02", "view", "", 1), row("2030-01-02", "visitor", "", 1),
		row("2030-01-02", "referrer", "example.org", 1), row("2030-01-02", "country", "DE", 1),
	}
	rows, err := repo.Rows([]string{shelfId}, "2030-01-01")
	require.NoError(t, err)
	require.ElementsMatch(t, want, rows)

	// Adding up changes nothing about the numbers, and can run again.
	require.NoError(t, repo.Rollup("2030-01-02"))
	require.NoError(t, repo.Rollup("2030-01-02"))
	rows, err = repo.Rows([]string{shelfId}, "2030-01-01")
	require.NoError(t, err)
	require.ElementsMatch(t, want, rows)

	// Old single events go, their totals stay. A day which is not added up is kept.
	require.NoError(t, repo.Purge("2030-02-01", "2029-01-01", "2030-01-02"))
	events, err := repo.Events(shelfId, "2030-01-01", 10)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, "2030-01-02", events[0].Day)
	rows, err = repo.Rows([]string{shelfId}, "2030-01-01")
	require.NoError(t, err)
	require.ElementsMatch(t, want, rows)

	titles, err := repo.LinkTitles([]string{shelfId})
	require.NoError(t, err)
	require.Equal(t, map[string]string{linkId: "Blog"}, titles)

	// Only the most frequent referrers keep their name, before and after adding up.
	for n := range 60 {
		insert("2030-01-03", "view", "", "c", fmt.Sprintf("r%02d.example", n), "", 5)
	}
	other := row("2030-01-03", "referrer", model.AnalyticsOtherReferrers, 10)
	for range 2 {
		rows, err = repo.Rows([]string{shelfId}, "2030-01-03")
		require.NoError(t, err)
		require.Len(t, rows, 53) // view, visitor, 50 referrers and the rest
		require.Contains(t, rows, other)
		require.NoError(t, repo.Rollup("2030-01-04"))
	}

	require.NoError(t, TestRepository.ShelfRepository.Delete(&model.Shelf{PublicShelf: model.PublicShelf{Id: shelfId}}))
}
