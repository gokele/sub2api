// SEERCAT-CUSTOM(model-quality) — keep incomplete jobs invisible to workers.
package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelQualityCreateRollback(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := NewModelQualityRepository(db)
	j := service.ModelQualityJob{CreatorID: 42, Prompt: service.ModelQualityPrompt, Model: "a", Repeats: 1, Concurrency: 3}
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO seercat_quality_jobs").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(9, time.Now()))
	reason := errors.New("result insert failed")
	mock.ExpectExec("INSERT INTO seercat_quality_results").WillReturnError(reason)
	mock.ExpectRollback()
	err := repo.Create(context.Background(), &j, []service.ModelQualityResult{{AccountID: 2, Attempt: 1}})
	require.ErrorIs(t, err, reason)
	require.Zero(t, j.ID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModelQualityContestedClaim(t *testing.T) {
	db, mock := newSQLMock(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT pg_try_advisory_xact_lock").WillReturnRows(sqlmock.NewRows([]string{"locked"}).AddRow(false))
	mock.ExpectRollback()
	id, err := NewModelQualityRepository(db).Claim(context.Background())
	require.NoError(t, err)
	require.Zero(t, id)
	require.NoError(t, mock.ExpectationsWereMet())
}
