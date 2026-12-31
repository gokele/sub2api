// SEERCAT-CUSTOM(model-quality) — use the same latest test for filtering and display.
package repository

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	dbaccount "github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Restrict the model before choosing the latest attempt, but apply its rating
// afterwards so an older matching result cannot override a newer one.
const qualityFinalAttempts = " AND r.status IN ('completed','failed') AND NOT r.artwork_deleted AND " + qualityVisibleResult
const qualityLatestOrder = " ORDER BY r.created_at DESC, r.id DESC LIMIT 1"

func filterLatestAccountQuality(q *dbent.AccountQuery, f service.AdminAccountQualityFilter) {
	if f.Rating == "" {
		return
	}
	q.Where(func(s *entsql.Selector) {
		s.Where(entsql.P(func(b *entsql.Builder) {
			b.WriteString("COALESCE((SELECT CASE WHEN r.status = 'failed' THEN 'failed' ELSE r.rating END FROM seercat_quality_results r WHERE r.account_id = ").
				Ident(s.C(dbaccount.FieldID)).WriteString(qualityFinalAttempts)
			if f.Model != "" {
				b.WriteString(" AND r.model = ").Arg(f.Model)
			}
			b.WriteString(qualityLatestOrder + "), 'untested') = ").Arg(f.Rating)
		}))
	})
}

// Read at most one small row per visible account in one indexed query.
func (r *accountRepository) loadLatestAccountQuality(ctx context.Context, accounts []service.Account, model string) error {
	if len(accounts) == 0 {
		return nil
	}
	ids := make([]int64, len(accounts))
	byID := make(map[int64]*service.Account, len(accounts))
	for i := range accounts {
		ids[i] = accounts[i].ID
		byID[ids[i]] = &accounts[i]
	}
	args := []any{pq.Array(ids)}
	query := `SELECT latest.* FROM unnest($1::bigint[]) a(id) CROSS JOIN LATERAL (
		SELECT r.id, r.job_id, r.account_id, r.model, r.rating, r.status, r.created_at
		FROM seercat_quality_results r WHERE r.account_id = a.id` + qualityFinalAttempts
	if model != "" {
		query += " AND r.model = $2"
		args = append(args, model)
	}
	rows, err := r.sql.QueryContext(ctx, query+qualityLatestOrder+") latest", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var item service.AccountQualitySummary
		if err := rows.Scan(&item.ID, &item.JobID, &item.AccountID, &item.Model, &item.Rating, &item.Status, &item.CreatedAt); err != nil {
			return err
		}
		if a := byID[item.AccountID]; a != nil {
			a.QualityLatest = &item
		}
	}
	return rows.Err()
}
