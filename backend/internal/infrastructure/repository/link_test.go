package repository

import (
	"backend/internal/infrastructure/api/model"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func Test_LinkRepository_ListByShelfId_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{
		Engine: db,
		Table:  "link",
	}

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
		"link",
		"icon",
		"color",
		"section_id",
		"order", "type", "content", "spacer_config",
	}).AddRow(
		"link-uuid-test",
		"title-test",
		"https://example.com",
		"icon-test",
		"#ff0000",
		"section-uuid-test",
		0,
		"link", "", "",
	)

	mock.ExpectQuery(`FROM\s+link l`).
		WithArgs("shelf-uuid-test").
		WillReturnRows(rows)

	links, err := repo.ListByShelfId("shelf-uuid-test")

	require.NoError(t, err)
	require.Len(t, links, 1)

	require.Equal(t, "link-uuid-test", links[0].Id)
	require.Equal(t, "title-test", links[0].Title)
	require.Equal(t, "#ff0000", links[0].Color)

	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_ListByShelfId_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectQuery(`FROM\s+link l`).
		WithArgs("shelf-uuid-test").
		WillReturnError(errors.New("db error"))

	links, err := repo.ListByShelfId("shelf-uuid-test")

	require.Error(t, err)
	require.Nil(t, links)
}

func Test_LinkRepository_ListByShelfId_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
	}).AddRow("id-only", "title-only")

	mock.ExpectQuery(`FROM\s+link l`).
		WithArgs("shelf-uuid-test").
		WillReturnRows(rows)

	links, err := repo.ListByShelfId("shelf-uuid-test")

	require.Error(t, err)
	require.Nil(t, links)
}

func Test_LinkRepository_Get_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	rows := sqlmock.NewRows([]string{
		"id",
		"title",
		"link",
		"icon",
		"color",
		"section_id",
		"order", "type", "content", "spacer_config",
	}).AddRow(
		"link-uuid-test",
		"title-test",
		"https://example.com",
		"icon-test",
		"#ff0000",
		"section-uuid-test",
		0,
		"link", "", "",
	)

	mock.ExpectQuery(`FROM\s+link\s`).
		WithArgs("link-uuid-test").
		WillReturnRows(rows)

	link, err := repo.Get("link-uuid-test")

	require.NoError(t, err)
	require.NotNil(t, link)
	require.Equal(t, "link-uuid-test", link.Id)
	require.Equal(t, "#ff0000", link.Color)

	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_Get_NoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectQuery(`FROM\s+link\s`).
		WithArgs("link-uuid-test").
		WillReturnError(sql.ErrNoRows)

	link, err := repo.Get("link-uuid-test")

	require.NoError(t, err)
	require.Nil(t, link)
}

func Test_LinkRepository_Get_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	rows := sqlmock.NewRows([]string{"id"}).
		AddRow("only-id")

	mock.ExpectQuery(`FROM\s+link\s`).
		WithArgs("link-uuid-test").
		WillReturnRows(rows)

	link, err := repo.Get("link-uuid-test")

	require.Error(t, err)
	require.Nil(t, link)
}

func Test_LinkRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("INSERT INTO link").
		WithArgs(
			sqlmock.AnyArg(), // generated UUID
			"title-test",
			"https://example.com",
			"icon-test",
			"#ff0000",
			"link", "", "", // type, content, spacer_config
			"section-uuid-test",
			"section-uuid-test", // next-order subquery's section_id
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	link := &model.Link{
		LinkBase: model.LinkBase{
			Title:     "title-test",
			Link:      "https://example.com",
			Icon:      "icon-test",
			Color:     "#ff0000",
			SectionId: "section-uuid-test",
		},
	}

	id, err := repo.Create(link)

	require.NoError(t, err)
	require.NotEmpty(t, id)
	require.Equal(t, id, link.Id)

	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_Create_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("INSERT INTO link").
		WillReturnError(errors.New("insert failed"))

	link := &model.Link{}

	id, err := repo.Create(link)

	require.Error(t, err)
	require.Empty(t, id)
}

func Test_LinkRepository_Update_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("UPDATE link").
		WithArgs(
			"title-updated",
			"https://example.com",
			"icon-test",
			"#00ff00",
			"link", "", "",
			"link-uuid-test",
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Update(&model.Link{
		Id: "link-uuid-test",
		LinkBase: model.LinkBase{
			Title: "title-updated",
			Link:  "https://example.com",
			Icon:  "icon-test",
			Color: "#00ff00",
		},
	})

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_Update_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("UPDATE link").
		WillReturnError(errors.New("update failed"))

	err = repo.Update(&model.Link{Id: "link-uuid-test"})

	require.Error(t, err)
}

func Test_LinkRepository_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("DELETE FROM link").
		WithArgs("link-uuid-test").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Delete(&model.Link{Id: "link-uuid-test"})

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_Delete_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("DELETE FROM link").
		WillReturnError(errors.New("delete failed"))

	err = repo.Delete(&model.Link{Id: "link-uuid-test"})

	require.Error(t, err)
}

func Test_LinkRepository_ListByShelfId_RowsIterationError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	rows := sqlmock.NewRows([]string{"id", "title", "link", "icon", "color", "section_id", "order", "type", "content", "spacer_config"}).
		AddRow("link-uuid-test", "title-test", "https://example.com", "icon-test", "#000000", "section-uuid-test", 0, "link", "", "").
		RowError(0, errors.New("connection dropped mid-stream"))

	mock.ExpectQuery(`FROM\s+link l`).
		WithArgs("shelf-uuid-test").
		WillReturnRows(rows)

	links, err := repo.ListByShelfId("shelf-uuid-test")

	require.Error(t, err, "an error surfacing only via rows.Err() after iteration must not be silently dropped")
	require.Nil(t, links)
}

func Test_LinkRepository_UpdateOrder_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("UPDATE link").
		WithArgs(3, "link-uuid-test").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.UpdateOrder("link-uuid-test", 3)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func Test_LinkRepository_UpdateOrder_NoRowsAffected(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("UPDATE link").
		WithArgs(0, "missing-link").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.UpdateOrder("missing-link", 0)

	require.ErrorIs(t, err, sql.ErrNoRows)
}

func Test_LinkRepository_UpdateOrder_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := &linkRepository{Engine: db}

	mock.ExpectExec("UPDATE link").
		WillReturnError(errors.New("update failed"))

	err = repo.UpdateOrder("link-uuid-test", 0)

	require.Error(t, err)
}
