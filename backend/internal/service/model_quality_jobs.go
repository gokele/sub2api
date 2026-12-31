// SEERCAT-CUSTOM(model-quality) — preview an immutable account set before incurring upstream costs.
package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const modelQualityAccountLimit = 500

type ModelQualityInput struct {
	AccountIDs  []int64 `json:"account_ids"`
	GroupID     int64   `json:"group_id"`
	Model       string  `json:"model"`
	Effort      string  `json:"effort"`
	Repeats     int     `json:"repeats"`
	Concurrency int     `json:"concurrency"`
	PlanToken   string  `json:"plan_token,omitempty"`
}

type ModelQualityPlan struct {
	SkipReasons map[string]int `json:"skip_reasons,omitempty"`
	Total       int            `json:"total"`
	Eligible    int            `json:"eligible"`
	Skipped     int            `json:"skipped"`
	Requests    int            `json:"requests"`
	Prompt      string         `json:"prompt"`
	PlanToken   string         `json:"plan_token"`
}

type qualityAccountSource interface {
	GetByID(context.Context, int64) (*Account, error)
	GetByIDs(context.Context, []int64) ([]*Account, error)
	ListWithFilters(context.Context, pagination.PaginationParams, string, string, string, string, int64, string) ([]Account, *pagination.PaginationResult, error)
}

type qualityProbe interface {
	ProbeModelQuality(context.Context, *Account, string, string) (ModelQualityOutput, error)
}

type qualitySlotSource interface {
	AcquireAccountSlot(context.Context, int64, int) (*AcquireResult, error)
}

func (i *ModelQualityInput) validate() error {
	i.Model = strings.TrimSpace(i.Model)
	if i.Model == "" || len(i.Model) > 200 || strings.IndexFunc(i.Model, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
		return infraerrors.BadRequest("INVALID_MODEL", "Invalid model ID")
	}
	switch i.Effort {
	case "", "low", "medium", "high", "xhigh":
	default:
		return infraerrors.BadRequest("INVALID_EFFORT", "Invalid reasoning effort")
	}
	if i.Repeats < 1 || i.Repeats > 3 || i.Concurrency < 1 || i.Concurrency > 5 {
		return infraerrors.BadRequest("INVALID_QUALITY_OPTIONS", "Use 1–3 repetitions and 1–5 concurrent accounts")
	}
	if i.GroupID < 0 || (i.GroupID > 0) == (len(i.AccountIDs) > 0) || len(i.AccountIDs) > modelQualityAccountLimit {
		return infraerrors.BadRequest("INVALID_QUALITY_SCOPE", "Select one group or 1–500 accounts")
	}
	if len(i.AccountIDs) > 0 {
		i.AccountIDs = slices.Clone(i.AccountIDs)
		slices.Sort(i.AccountIDs)
		i.AccountIDs = slices.Compact(i.AccountIDs)
		if i.AccountIDs[0] <= 0 {
			return infraerrors.BadRequest("INVALID_QUALITY_SCOPE", "Invalid account ID")
		}
	}
	return nil
}

func (s *ModelQualityService) prepare(ctx context.Context, input *ModelQualityInput) (*ModelQualityPlan, []ModelQualityResult, error) {
	if err := input.validate(); err != nil {
		return nil, nil, err
	}
	accounts := make(map[int64]*Account)
	ids := input.AccountIDs
	if input.GroupID > 0 {
		// ListByGroup excludes disabled accounts. Keep them visible in the skipped results.
		group, _, err := s.accounts.ListWithFilters(ctx, pagination.PaginationParams{Page: 1, PageSize: modelQualityAccountLimit + 1}, "", "", "", "", input.GroupID, "")
		if err != nil {
			return nil, nil, err
		}
		if len(group) > modelQualityAccountLimit {
			return nil, nil, infraerrors.BadRequest("QUALITY_GROUP_TOO_LARGE", "Select up to 500 accounts per job")
		}
		for i := range group {
			a := &group[i]
			ids = append(ids, a.ID)
			accounts[a.ID] = a
		}
		slices.Sort(ids)
		ids = slices.Compact(ids)
	} else {
		rows, err := s.accounts.GetByIDs(ctx, ids)
		if err != nil {
			return nil, nil, err
		}
		for _, a := range rows {
			if a != nil {
				accounts[a.ID] = a
			}
		}
	}
	plan := &ModelQualityPlan{SkipReasons: make(map[string]int), Total: len(ids), Prompt: ModelQualityPrompt}
	items := make([]ModelQualityResult, 0, len(ids)*input.Repeats)
	// The token is a change detector. Authorization and eligibility are checked independently.
	hash := sha256.New()
	fmt.Fprintf(hash, "%d/%q/%q/%d/%d\n", input.GroupID, input.Model, input.Effort, input.Repeats, input.Concurrency)
	for _, id := range ids {
		a := accounts[id]
		reason := qualitySkipReason(a, input.Model, input.Effort)
		fmt.Fprintf(hash, "%d/%s\n", id, reason)
		item := ModelQualityResult{AccountID: id, Model: input.Model, Attempt: 1, Status: "queued", Rating: "unrated"}
		if a != nil {
			item.AccountName = a.Name
		}
		if reason != "" {
			plan.Skipped++
			plan.SkipReasons[reason]++
			item.Status, item.Error = "skipped", reason
			items = append(items, item)
			continue
		}
		plan.Eligible++
		for n := 1; n <= input.Repeats; n++ {
			item.Attempt = n
			items = append(items, item)
		}
	}
	plan.Requests = plan.Eligible * input.Repeats
	plan.PlanToken = fmt.Sprintf("%x", hash.Sum(nil))
	return plan, items, nil
}

func (s *ModelQualityService) Plan(ctx context.Context, input ModelQualityInput) (*ModelQualityPlan, error) {
	plan, _, err := s.prepare(ctx, &input)
	return plan, err
}

func (s *ModelQualityService) Create(ctx context.Context, creator int64, input ModelQualityInput) (*ModelQualityJob, error) {
	plan, items, err := s.prepare(ctx, &input)
	if err != nil {
		return nil, err
	}
	if input.PlanToken != plan.PlanToken {
		return nil, infraerrors.Conflict("QUALITY_PLAN_CHANGED", "Account selection or availability changed. Refresh the estimate before starting.")
	}
	if plan.Requests == 0 {
		return nil, infraerrors.BadRequest("QUALITY_NO_ACCOUNTS", "No eligible accounts")
	}
	job := newQualityJob(creator, input, plan, len(items))
	if err := s.repo.Create(ctx, job, items); err != nil {
		return nil, err
	}
	s.notifyWorker()
	return job, nil
}

func newQualityJob(creator int64, input ModelQualityInput, plan *ModelQualityPlan, total int) *ModelQualityJob {
	return &ModelQualityJob{GroupID: input.GroupID, CreatorID: creator, Model: input.Model, Effort: input.Effort, Prompt: ModelQualityPrompt, Repeats: input.Repeats, Concurrency: input.Concurrency, Status: "queued", Total: total, Skipped: plan.Skipped, Finished: plan.Skipped}
}
func (s *ModelQualityService) notifyWorker() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *ModelQualityService) Get(ctx context.Context, id int64) (*ModelQualityJob, error) {
	return s.repo.Get(ctx, id)
}
func (s *ModelQualityService) List(ctx context.Context, page, size int) ([]ModelQualityJob, int, error) {
	return s.repo.List(ctx, page, size)
}
func (s *ModelQualityService) Results(ctx context.Context, id int64) ([]ModelQualityResult, error) {
	return s.repo.Results(ctx, id)
}
func (s *ModelQualityService) Detail(ctx context.Context, id int64) (*ModelQualityResult, error) {
	return s.repo.Detail(ctx, id)
}
func (s *ModelQualityService) Rate(ctx context.Context, id int64, rating string) error {
	switch rating {
	case "excellent", "normal", "suspect", "unrated":
		return s.repo.Rate(ctx, id, rating)
	default:
		return infraerrors.BadRequest("INVALID_QUALITY_RATING", "Invalid rating")
	}
}
func (s *ModelQualityService) Cancel(ctx context.Context, id int64) error {
	if err := s.repo.Cancel(ctx, id); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		job, getErr := s.repo.Get(ctx, id)
		if getErr != nil {
			return getErr
		}
		if job.Status != "cancelled" {
			return infraerrors.Conflict("QUALITY_JOB_FINISHED", "Job already finished")
		}
	}
	s.mu.Lock()
	if s.activeID == id && s.abort != nil {
		s.abort()
	}
	s.mu.Unlock()
	return nil
}
