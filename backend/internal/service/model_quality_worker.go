// SEERCAT-CUSTOM(model-quality) — one leased job at a time, parallel across accounts only.
package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type ModelQualityService struct {
	repo     ModelQualityRepository
	accounts qualityAccountSource
	probe    qualityProbe
	slots    qualitySlotSource
	wake     chan struct{}
	stop     context.CancelFunc
	workers  sync.WaitGroup
	mu       sync.Mutex
	activeID int64
	abort    context.CancelFunc
}

func NewModelQualityService(repo ModelQualityRepository, accounts AccountRepository, probe *AccountTestService, slots *ConcurrencyService) *ModelQualityService {
	ctx, stop := context.WithCancel(context.Background())
	s := &ModelQualityService{repo: repo, accounts: accounts, probe: probe, slots: slots, wake: make(chan struct{}, 1), stop: stop}
	s.workers.Go(func() { s.loop(ctx) })
	s.workers.Go(func() { s.cleanHistory(ctx) })
	s.workers.Go(func() { s.scheduleLoop(ctx) })
	return s
}

func (s *ModelQualityService) Stop() {
	s.stop()
	s.workers.Wait()
}

// Delete expired rows even during long batches. The read path also enforces
// the seven-day limit between sweeps or after a temporary database outage.
func (s *ModelQualityService) cleanHistory(ctx context.Context) {
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for ctx.Err() == nil {
		cleanupCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		if err := s.repo.Cleanup(cleanupCtx, time.Now().Add(-7*24*time.Hour)); err != nil && ctx.Err() == nil {
			slog.Warn("model quality history cleanup failed")
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *ModelQualityService) loop(ctx context.Context) {
	poll := time.NewTicker(5 * time.Second)
	defer poll.Stop()
	for ctx.Err() == nil {
		id, err := s.repo.Claim(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("model quality queue claim failed")
		} else if id > 0 {
			s.run(ctx, id)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-poll.C:
		}
	}
}

func (s *ModelQualityService) run(parent context.Context, id int64) {
	ctx, cancel := context.WithCancel(parent)
	s.mu.Lock()
	s.activeID, s.abort = id, cancel
	s.mu.Unlock()
	status := "failed"
	defer func() {
		cancel()
		s.mu.Lock()
		s.activeID, s.abort = 0, nil
		s.mu.Unlock()
		// A cancelled or expired lease cannot overwrite a terminal state.
		closeCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := s.repo.Finish(closeCtx, id, status); err != nil && !errors.Is(err, sql.ErrNoRows) {
			slog.Warn("model quality finalization failed", "job_id", id)
		}
	}()
	job, err := s.repo.Get(ctx, id)
	if err != nil || job.Status != "running" {
		return
	}
	items, err := s.repo.Results(ctx, id)
	if err != nil {
		return
	}
	// All attempts for a credential share one worker, never overlapping each other.
	byAccount := map[int64][]ModelQualityResult{}
	var order []int64
	for _, item := range items {
		if item.Status != "queued" {
			continue
		}
		if len(byAccount[item.AccountID]) == 0 {
			order = append(order, item.AccountID)
		}
		byAccount[item.AccountID] = append(byAccount[item.AccountID], item)
	}
	leaseDone := make(chan struct{})
	go func() {
		defer close(leaseDone)
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				pulse, stop := context.WithTimeout(ctx, 10*time.Second)
				alive, err := s.repo.Heartbeat(pulse, id)
				stop()
				if err != nil || !alive {
					cancel()
					return
				}
			}
		}
	}()
	group, gctx := errgroup.WithContext(ctx)
	group.SetLimit(max(1, min(job.Concurrency, 5)))
	for _, accountID := range order {
		if gctx.Err() != nil {
			break
		}
		group.Go(func() error {
			for _, item := range byAccount[accountID] {
				if err := gctx.Err(); err != nil {
					return err
				}
				ok, err := s.repo.Start(gctx, item.ID)
				if err != nil {
					return err
				}
				if !ok {
					return context.Canceled
				}
				s.execute(gctx, job, &item)
				if err := gctx.Err(); err != nil {
					return err
				}
				if err := s.repo.Save(gctx, &item); err != nil {
					return err
				}
			}
			return nil
		})
	}
	if err := group.Wait(); err == nil && ctx.Err() == nil {
		status = "completed"
	}
	cancel()
	<-leaseDone
}

func qualitySkipReason(a *Account, model, effort string) string {
	switch {
	case a == nil:
		return "account_missing"
	case a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now()):
		return "expired"
	case !a.IsActive() || !a.Schedulable:
		return "disabled"
	case !a.IsSchedulable() || a.GetModelRateLimitRemainingTime(model) > 0:
		return "unavailable"
	default:
		return modelQualityAccountSkip(a, model, effort)
	}
}

func (s *ModelQualityService) execute(parent context.Context, job *ModelQualityJob, r *ModelQualityResult) {
	ctx, cancel := context.WithTimeout(parent, 300*time.Second)
	defer cancel()
	r.Status, r.Error = "failed", "probe_unavailable"
	// Fail one sample, never the server or all other accounts, on a provider panic.
	defer func() {
		if recover() != nil {
			r.Status, r.Error, r.HTML = "failed", "probe_unavailable", ""
			slog.Warn("model quality probe interrupted", "result_id", r.ID)
		}
	}()
	a, err := s.accounts.GetByID(ctx, r.AccountID)
	if err != nil && !errors.Is(err, ErrAccountNotFound) {
		return
	}
	if reason := qualitySkipReason(a, job.Model, job.Effort); reason != "" {
		r.Status, r.Error = "skipped", reason
		return
	}
	if a.ID != r.AccountID || (job.GroupID > 0 && !a.matchesSchedulingGroup(&job.GroupID)) {
		r.Status, r.Error = "skipped", "unavailable"
		return
	}
	slot, err := s.slots.AcquireAccountSlot(ctx, a.ID, a.Concurrency)
	if err != nil {
		return
	}
	if slot == nil || !slot.Acquired {
		r.Status, r.Error = "skipped", "unavailable"
		return
	}
	defer slot.ReleaseFunc()
	start := time.Now()
	out, err := s.probe.ProbeModelQuality(ctx, a, job.Model, job.Effort, func(p ModelQualityProgress) error {
		// SEERCAT-CUSTOM(model-quality) Streaming progress is best-effort. Never
		// block the upstream reader or turn a missed update into another request.
		writeCtx, stop := context.WithTimeout(ctx, 500*time.Millisecond)
		defer stop()
		return s.repo.Progress(writeCtx, &ModelQualityResult{
			ID: r.ID, JobID: r.JobID, TTFTMS: p.TTFTMS, EstimatedOutputTokens: p.EstimatedOutputTokens,
			InputTokens: p.InputTokens, OutputTokens: p.OutputTokens, ReasoningTokens: p.ReasoningTokens,
		})
	})
	r.DurationMS = time.Since(start).Milliseconds()
	r.EstimatedOutputTokens = out.EstimatedOutputTokens
	r.UpstreamModel, r.ResponseModel = out.UpstreamModel, out.ResponseModel
	r.InputTokens, r.OutputTokens, r.ReasoningTokens, r.TTFTMS = out.InputTokens, out.OutputTokens, out.ReasoningTokens, out.TTFTMS
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) {
		r.Error = "timeout"
		return
	}
	if err != nil {
		// The probe returns a short code, never the upstream payload or transport error.
		r.Error = err.Error()
		return
	}
	if !qualityArtwork(r, out.Text) {
		r.Error = "invalid_html"
		return
	}
	r.Status, r.Error = "completed", ""
}
