//go:build unit

// SEERCAT-CUSTOM(model-quality) — isolated job lifecycle, limits and attribution.
package service

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type qualityFixture struct {
	ModelQualityRepository
	accounts []Account
	job      ModelQualityJob
	rows     []ModelQualityResult
	lock     sync.Mutex
	saved    []ModelQualityResult
	canceled atomic.Bool
	slots    atomic.Int32
	busy     int64
	probeFn  func(context.Context, int64) (ModelQualityOutput, error)
}

func newQualityFixture() (*qualityFixture, *ModelQualityService) {
	f := &qualityFixture{}
	// Simulate the default display order. The first account is not the lowest ID.
	for _, id := range []int64{2, 1, 3} {
		f.accounts = append(f.accounts, Account{ID: id, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: id != 3, Concurrency: 2, GroupIDs: []int64{7}})
	}
	f.accounts[0].Name, f.accounts[1].Name, f.accounts[2].Name = "Alpha", "Beta", "Gamma"
	return f, &ModelQualityService{repo: f, accounts: f, probe: f, slots: f, wake: make(chan struct{}, 1)}
}
func (f *qualityFixture) ListWithFilters(_ context.Context, p pagination.PaginationParams, _, _, _, _ string, g int64, _ string) ([]Account, *pagination.PaginationResult, error) {
	if g != 7 || p.Page != 1 || p.Limit() != 1 || p.SortBy != "name" || p.SortOrder != pagination.SortOrderAsc {
		return nil, nil, errors.New("expected first account in default group order")
	}
	return f.accounts[:min(p.Limit(), len(f.accounts))], &pagination.PaginationResult{Total: int64(len(f.accounts))}, nil
}
func (f *qualityFixture) GetByID(_ context.Context, id int64) (*Account, error) {
	for i := range f.accounts {
		if f.accounts[i].ID == id {
			return &f.accounts[i], nil
		}
	}
	return nil, ErrAccountNotFound
}
func (f *qualityFixture) GetByIDs(ctx context.Context, ids []int64) ([]*Account, error) {
	var ret []*Account
	for _, id := range ids {
		if a, e := f.GetByID(ctx, id); e == nil {
			ret = append(ret, a)
		}
	}
	return ret, nil
}
func (f *qualityFixture) Create(_ context.Context, j *ModelQualityJob, rows []ModelQualityResult) error {
	j.ID = 10
	f.job = *j
	f.job.Status = "running"
	for i := range rows {
		rows[i].ID = int64(i + 1)
	}
	f.rows = rows
	return nil
}
func (f *qualityFixture) Get(context.Context, int64) (*ModelQualityJob, error) {
	j := f.job
	if f.canceled.Load() {
		j.Status = "cancelled"
	}
	return &j, nil
}
func (f *qualityFixture) Results(context.Context, int64) ([]ModelQualityResult, error) {
	return slices.Clone(f.rows), nil
}
func (f *qualityFixture) Start(context.Context, int64) (bool, error) { return !f.canceled.Load(), nil }
func (f *qualityFixture) Heartbeat(context.Context, int64) (bool, error) {
	return !f.canceled.Load(), nil
}
func (f *qualityFixture) Save(_ context.Context, v *ModelQualityResult) error {
	f.lock.Lock()
	defer f.lock.Unlock()
	f.saved = append(f.saved, *v)
	return nil
}
func (f *qualityFixture) Cancel(context.Context, int64) error {
	if f.canceled.Swap(true) {
		return sql.ErrNoRows
	}
	return nil
}
func (f *qualityFixture) Finish(_ context.Context, _ int64, status string) error {
	if f.canceled.Load() {
		return sql.ErrNoRows
	}
	f.job.Status = status
	return nil
}
func (f *qualityFixture) ProbeModelQuality(ctx context.Context, a *Account, model, effort string, _ func(ModelQualityProgress) error) (ModelQualityOutput, error) {
	if model != "pelican" || effort != "high" {
		return ModelQualityOutput{}, errors.New("wrong options")
	}
	return f.probeFn(ctx, a.ID)
}
func (f *qualityFixture) AcquireAccountSlot(_ context.Context, id int64, limit int) (*AcquireResult, error) {
	if id == f.busy || limit != 2 {
		return &AcquireResult{}, nil
	}
	f.slots.Add(1)
	return &AcquireResult{Acquired: true, ReleaseFunc: func() { f.slots.Add(-1) }}, nil
}
func qualityFixtureInput() ModelQualityInput {
	return ModelQualityInput{GroupID: 7, Model: "pelican", Effort: "high", Repeats: 2, Concurrency: 2}
}
func qualityBatchInput() ModelQualityInput {
	i := qualityFixtureInput()
	i.GroupID, i.AccountIDs = 0, []int64{3, 2, 1}
	return i
}
func queueQualityBatch(t *testing.T, s *ModelQualityService) {
	t.Helper()
	input := qualityBatchInput()
	plan, err := s.Plan(t.Context(), input)
	require.NoError(t, err)
	input.PlanToken = plan.PlanToken
	j, err := s.Create(t.Context(), 13, input)
	require.NoError(t, err)
	require.Equal(t, int64(13), j.CreatorID)
	require.Equal(t, 5, j.Total)
	require.Equal(t, 1, j.Finished)
}
func TestModelQualityPlan(t *testing.T) {
	f, s := newQualityFixture()
	i := qualityBatchInput()
	p, err := s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Equal(t, "建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试", p.Prompt)
	require.Equal(t, map[string]int{"disabled": 1}, p.SkipReasons)
	require.Equal(t, []int{3, 2, 1, 4}, []int{p.Total, p.Eligible, p.Skipped, p.Requests})
	_, err = s.Create(t.Context(), 1, i)
	require.Error(t, err)
	i.PlanToken = p.PlanToken
	slices.Reverse(f.accounts)
	p2, err := s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Equal(t, p, p2)
	f.accounts[1].Schedulable = false
	_, err = s.Create(t.Context(), 1, i)
	require.Error(t, err)
	require.Empty(t, f.rows)
	i.AccountIDs = []int64{2, 2, 1, 42}
	p, err = s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"disabled": 1, "account_missing": 1}, p.SkipReasons)
	require.Equal(t, []int{3, 1, 2, 2}, []int{p.Total, p.Eligible, p.Skipped, p.Requests})
	require.Equal(t, []int64{2, 2, 1, 42}, i.AccountIDs)
	i.AccountIDs = []int64{1}
	p, err = s.Plan(t.Context(), i)
	require.NoError(t, err)
	i.PlanToken = p.PlanToken
	_, err = s.Create(t.Context(), 1, i)
	require.Error(t, err)
	require.Empty(t, f.rows)
}

func TestModelQualityGroupFirstOnly(t *testing.T) {
	f, s := newQualityFixture()
	i := qualityFixtureInput()
	i.Repeats, i.Concurrency = 3, 5 // Older clients can still submit these.
	p, err := s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Equal(t, []int{1, 1, 0, 1}, []int{p.Total, p.Eligible, p.Skipped, p.Requests})
	require.Equal(t, int64(2), p.FirstAccountID)
	require.Equal(t, "Alpha", p.FirstAccountName)
	i.PlanToken = p.PlanToken
	// Adding other accounts, even beyond the batch cap, does not alter the selection.
	f.accounts = append(f.accounts, make([]Account, 501)...)
	j, err := s.Create(t.Context(), 13, i)
	require.NoError(t, err)
	require.Equal(t, int64(7), j.GroupID)
	require.Equal(t, []int{1, 1, 1}, []int{j.Total, j.Repeats, j.Concurrency})
	require.Len(t, f.rows, 1)
	var calls []int64
	f.probeFn = func(_ context.Context, id int64) (ModelQualityOutput, error) {
		calls = append(calls, id)
		return ModelQualityOutput{}, errors.New("upstream_error")
	}
	s.run(t.Context(), j.ID)
	require.Equal(t, []int64{2}, calls, "no retries or failover on a group probe")
	require.Len(t, f.saved, 1)
	require.Equal(t, "failed", f.saved[0].Status)
}

func TestModelQualityGroupFirstChanges(t *testing.T) {
	f, s := newQualityFixture()
	i := qualityFixtureInput()
	p, err := s.Plan(t.Context(), i)
	require.NoError(t, err)
	i.PlanToken = p.PlanToken
	f.accounts = f.accounts[1:]
	_, err = s.Create(t.Context(), 13, i)
	require.ErrorContains(t, err, "QUALITY_PLAN_CHANGED")
	require.Empty(t, f.rows)
	f.accounts = nil
	p, err = s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Zero(t, p.Total)
	require.Zero(t, p.Requests)
	require.Zero(t, p.FirstAccountID)
}

func TestModelQualityGroupFirstDisabled(t *testing.T) {
	f, s := newQualityFixture()
	f.accounts[0].Schedulable = false
	i := qualityFixtureInput()
	p, err := s.Plan(t.Context(), i)
	require.NoError(t, err)
	require.Equal(t, []int{1, 0, 1, 0}, []int{p.Total, p.Eligible, p.Skipped, p.Requests})
	require.Equal(t, map[string]int{"disabled": 1}, p.SkipReasons)
	require.Equal(t, int64(2), p.FirstAccountID)
	i.PlanToken = p.PlanToken
	_, err = s.Create(t.Context(), 13, i)
	require.ErrorContains(t, err, "QUALITY_NO_ACCOUNTS")
	require.Empty(t, f.rows)
}

func TestModelQualityLimits(t *testing.T) {
	_, s := newQualityFixture()
	for _, mutate := range []func(*ModelQualityInput){
		func(i *ModelQualityInput) { i.GroupID = 0 }, func(i *ModelQualityInput) { i.AccountIDs = []int64{1} },
		func(i *ModelQualityInput) { i.GroupID = 0; i.AccountIDs = []int64{-1} },
		func(i *ModelQualityInput) { i.Effort = "override" }, func(i *ModelQualityInput) { i.Model = "a\nb" },
		func(i *ModelQualityInput) { i.Repeats = 4 }, func(i *ModelQualityInput) { i.Concurrency = 6 },
		func(i *ModelQualityInput) { i.GroupID = 0; i.AccountIDs = make([]int64, 501) },
	} {
		i := qualityFixtureInput()
		mutate(&i)
		_, err := s.Plan(t.Context(), i)
		require.Error(t, err)
	}
	require.Error(t, s.Rate(t.Context(), 1, "ban"))
}
func TestModelQualityWorkers(t *testing.T) {
	f, s := newQualityFixture()
	queueQualityBatch(t, s)
	active := [3]atomic.Int32{}
	ready := make(chan struct{})
	var joined atomic.Int32
	f.probeFn = func(ctx context.Context, id int64) (ModelQualityOutput, error) {
		if active[id].Add(1) != 1 {
			t.Error("overlapping attempts for one account")
		}
		defer active[id].Add(-1)
		if joined.Add(1) == 2 {
			close(ready)
		}
		select {
		case <-ready:
		case <-ctx.Done():
			return ModelQualityOutput{}, ctx.Err()
		}
		if id == 2 {
			return ModelQualityOutput{}, errors.New("upstream_error")
		}
		return ModelQualityOutput{Text: "<html><svg><path/></svg></html>", UpstreamModel: "alias", ResponseModel: "reported", OutputTokens: 100, TTFTMS: 20}, nil
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	s.run(ctx, 10)
	require.Equal(t, "completed", f.job.Status)
	require.Equal(t, int32(4), joined.Load())
	require.Len(t, f.saved, 4)
	require.Zero(t, f.slots.Load())
	for _, r := range f.saved {
		require.Equal(t, "unrated", r.Rating)
		if r.AccountID == 2 {
			require.Equal(t, "failed", r.Status)
			require.Equal(t, "upstream_error", r.Error)
			continue
		}
		require.Equal(t, int64(1), r.AccountID)
		require.Equal(t, "completed", r.Status)
		require.Equal(t, "alias", r.UpstreamModel)
		require.Equal(t, "reported", r.ResponseModel)
		require.Equal(t, int64(100), r.OutputTokens)
		require.True(t, r.HTMLComplete)
	}
}
func TestModelQualityExecuteRechecks(t *testing.T) {
	for _, kind := range []string{"left_group", "busy"} {
		t.Run(kind, func(t *testing.T) {
			f, s := newQualityFixture()
			i := qualityFixtureInput()
			p, err := s.Plan(t.Context(), i)
			require.NoError(t, err)
			i.PlanToken = p.PlanToken
			j, err := s.Create(t.Context(), 13, i)
			require.NoError(t, err)
			if kind == "left_group" {
				f.accounts[0].GroupIDs = nil
			} else {
				f.busy = 2
			}
			s.run(t.Context(), j.ID)
			require.Len(t, f.saved, 1)
			require.Equal(t, "skipped", f.saved[0].Status)
			require.Equal(t, "unavailable", f.saved[0].Error)
			require.Zero(t, f.slots.Load())
		})
	}
}
func TestModelQualityCancellation(t *testing.T) {
	f, s := newQualityFixture()
	queueQualityBatch(t, s)
	started := make(chan struct{}, 4)
	f.probeFn = func(ctx context.Context, _ int64) (ModelQualityOutput, error) {
		started <- struct{}{}
		<-ctx.Done()
		return ModelQualityOutput{}, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); s.run(ctx, 10) }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("no request started")
	}
	require.NoError(t, s.Cancel(ctx, 10))
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("pending request did not stop")
	}
	require.NoError(t, s.Cancel(ctx, 10))
	require.Zero(t, f.slots.Load())
	require.Empty(t, f.saved)
}
func TestModelQualityArtwork(t *testing.T) {
	var r ModelQualityResult
	doc := "<!DOCTYPE html><html><style>@keyframes ride{}</style><svg><path/><animateTransform/></svg></html>"
	require.True(t, qualityArtwork(&r, "Here is the <svg>:\n```html\n"+doc+"\n```"))
	require.Equal(t, doc, r.HTML)
	require.True(t, r.HTMLComplete)
	require.Equal(t, 3, r.SVGCount)
	require.Equal(t, 2, r.AnimationCount)
	for _, text := range []string{"plain", "<svg><path/>", "<html><script>const t='<svg></svg>'</script></html>", strings.Repeat("x", 512<<10) + "<svg></svg>"} {
		require.False(t, qualityArtwork(&ModelQualityResult{}, text))
	}
	r = ModelQualityResult{}
	require.True(t, qualityArtwork(&r, "```svg\n<style>@keyframes move {}</style><svg><circle/></svg>\n```"))
	require.False(t, r.HTMLComplete)
	require.Equal(t, 1, r.AnimationCount)
}

type qualityExpiryFixture struct {
	ModelQualityRepository
	boundary chan time.Time
}

func (*qualityExpiryFixture) Claim(ctx context.Context) (int64, error) {
	<-ctx.Done()
	return 0, ctx.Err()
}
func (f *qualityExpiryFixture) Cleanup(_ context.Context, before time.Time) error {
	f.boundary <- before
	return nil
}
func TestModelQualityAutomaticCleanup(t *testing.T) {
	f := &qualityExpiryFixture{boundary: make(chan time.Time, 1)}
	earliest := time.Now().Add(-168 * time.Hour)
	s := NewModelQualityService(f, nil, nil, nil)
	defer s.Stop()
	select {
	case cutoff := <-f.boundary:
		require.False(t, cutoff.Before(earliest))
		require.False(t, cutoff.After(time.Now().Add(-168*time.Hour)))
	case <-time.After(3 * time.Second):
		t.Fatal("maintenance blocked behind queue")
	}
}

func (*qualityExpiryFixture) DueSchedules(context.Context, time.Time) ([]QualitySchedule, error) {
	return nil, nil
}
