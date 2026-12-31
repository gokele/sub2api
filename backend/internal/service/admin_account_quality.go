// SEERCAT-CUSTOM(model-quality) — administrator account list projection and filters.
package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// AccountQualitySummary deliberately omits HTML, upstream errors and credentials.
type AccountQualitySummary struct {
	ID        int64     `json:"id"`
	JobID     int64     `json:"job_id"`
	AccountID int64     `json:"account_id"`
	Model     string    `json:"model"`
	Rating    string    `json:"rating"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type adminAccountQualityKey struct{}

type AdminAccountQualityFilter struct {
	Model   string
	Rating  string
	Include bool
}

// WithAdminAccountQuality scopes the projection to admin list queries only.
// A model selects the matching test, but does not exclude untested accounts.
func WithAdminAccountQuality(ctx context.Context, model, rating string, include bool) (context.Context, error) {
	model = strings.TrimSpace(model)
	rating = strings.TrimSpace(rating)
	if model == "" && rating == "" && !include {
		return ctx, nil
	}
	if len(model) > 200 || strings.ContainsRune(model, 0) || !utf8.ValidString(model) {
		return nil, infraerrors.BadRequest("INVALID_QUALITY_MODEL", "invalid quality model")
	}
	switch rating {
	case "", "excellent", "normal", "suspect", "unrated", "failed", "untested":
	default:
		return nil, infraerrors.BadRequest("INVALID_QUALITY_RATING", "invalid quality rating")
	}
	return context.WithValue(ctx, adminAccountQualityKey{}, AdminAccountQualityFilter{
		Model: model, Rating: rating, Include: include,
	}), nil
}

func AdminAccountQualityFromContext(ctx context.Context) AdminAccountQualityFilter {
	f, _ := ctx.Value(adminAccountQualityKey{}).(AdminAccountQualityFilter)
	return f
}
