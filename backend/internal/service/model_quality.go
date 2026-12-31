// SEERCAT-CUSTOM(model-quality) — persistent admin-only pelican benchmark.
package service

import (
	"context"
	"time"
)

const ModelQualityPrompt = "建一个 HTML，内容是 SVG 绘制一个鹈鹕骑自行车的 2D 动画，你不需要任何测试"

type ModelQualityOutput struct {
	Text, UpstreamModel, ResponseModel                 string
	InputTokens, OutputTokens, ReasoningTokens, TTFTMS int64
	EstimatedOutputTokens                              int64
}

// SEERCAT-CUSTOM(model-quality) Only numeric, in-flight samples enter the event stream.
type ModelQualityProgress struct {
	ID                    int64 `json:"id"`
	TTFTMS                int64 `json:"ttft_ms"`
	EstimatedOutputTokens int64 `json:"estimated_output_tokens"`
	InputTokens           int64 `json:"input_tokens"`
	OutputTokens          int64 `json:"output_tokens"`
	ReasoningTokens       int64 `json:"reasoning_tokens"`
}

type ModelQualityJob struct {
	ID          int64                  `json:"id"`
	GroupID     int64                  `json:"group_id,omitempty"`
	CreatorID   int64                  `json:"-"`
	Model       string                 `json:"model"`
	Effort      string                 `json:"effort"`
	Prompt      string                 `json:"prompt"`
	Status      string                 `json:"status"`
	Repeats     int                    `json:"repeats"`
	Concurrency int                    `json:"concurrency"`
	Total       int                    `json:"total"`
	Running     int                    `json:"running"`
	Finished    int                    `json:"finished"`
	Skipped     int                    `json:"skipped"`
	Failed      int                    `json:"failed"`
	CreatedAt   time.Time              `json:"created_at"`
	Progress    []ModelQualityProgress `json:"progress,omitempty"`
}

type ModelQualityResult struct {
	ID                    int64     `json:"id"`
	JobID                 int64     `json:"job_id"`
	AccountID             int64     `json:"account_id"`
	AccountName           string    `json:"account_name"`
	Model                 string    `json:"model"`
	Status                string    `json:"status"`
	Rating                string    `json:"rating"`
	Error                 string    `json:"error"`
	HTML                  string    `json:"html,omitempty"`
	ArtworkDeleted        bool      `json:"artwork_deleted"`
	UpstreamModel         string    `json:"upstream_model"`
	ResponseModel         string    `json:"response_model"`
	Attempt               int       `json:"attempt"`
	SVGCount              int       `json:"svg_count"`
	AnimationCount        int       `json:"animation_count"`
	DurationMS            int64     `json:"duration_ms"`
	ElapsedMS             *int64    `json:"elapsed_ms,omitempty"` // SEERCAT-CUSTOM(model-quality) Preserve a known zero.
	TTFTMS                int64     `json:"ttft_ms"`
	InputTokens           int64     `json:"input_tokens"`
	OutputTokens          int64     `json:"output_tokens"`
	EstimatedOutputTokens int64     `json:"estimated_output_tokens,omitempty"`
	ReasoningTokens       int64     `json:"reasoning_tokens"`
	HTMLComplete          bool      `json:"html_complete"`
	CreatedAt             time.Time `json:"created_at"`
}

// SEERCAT-CUSTOM(model-quality) Separate user-visible display aliases from the admin-only targets.
type QualityDisplayRow struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	TargetID    int64  `json:"target_id"`
	DisplayName string `json:"display_name"`
	SortOrder   int    `json:"sort_order"`
	Visible     bool   `json:"visible"`
}

type QualityTimelineScope struct {
	OriginalHTML    bool           // SEERCAT-CUSTOM(model-quality) Explicit playback format after checking access.
	DayLocation     *time.Location // SEERCAT-CUSTOM(model-quality) Nil keeps the original hourly timeline.
	ActiveHours     bool           // SEERCAT-CUSTOM(model-quality) All occupied hours within retention.
	Kind            string
	User            bool
	AllowedGroupIDs []int64
}

type QualityTimelineRow struct {
	RowID       int64                 `json:"row_id"`
	DisplayName string                `json:"display_name"`
	Slots       []QualityTimelineSlot `json:"slots"`
}
type QualityTimelineSlot struct {
	Hour  int64 `json:"hour"`
	Count int   `json:"count"`
}
type QualityTimelinePreview struct {
	HTML     string    `json:"html"`
	Time     time.Time `json:"time"`
	ResultID int64     `json:"result_id,omitempty"`
}

// SEERCAT-CUSTOM(model-quality) The scheduler stores only the target selection and schedule.
type QualitySchedule struct {
	ID         int64             `json:"id"`
	CreatorID  int64             `json:"-"`
	Revision   int64             `json:"revision"`
	Name       string            `json:"name"`
	Enabled    bool              `json:"enabled"`
	Timezone   string            `json:"timezone"`
	Cron       string            `json:"cron"`
	RunAt      *time.Time        `json:"run_at"`
	Input      ModelQualityInput `json:"input"`
	NextRunAt  *time.Time        `json:"next_run_at"`
	LastRunAt  *time.Time        `json:"last_run_at"`
	LastJobID  int64             `json:"last_job_id,omitempty"`
	LastStatus string            `json:"last_status,omitempty"`
}
type ModelQualityRepository interface {
	Schedules(ctx context.Context) ([]QualitySchedule, error)
	SaveSchedule(ctx context.Context, plan QualitySchedule) (*QualitySchedule, error)
	DisableSchedule(ctx context.Context, id, revision int64) error
	DeleteSchedule(ctx context.Context, id, revision int64) error
	DueSchedules(ctx context.Context, now time.Time) ([]QualitySchedule, error)
	FireSchedule(ctx context.Context, plan QualitySchedule, job *ModelQualityJob, items []ModelQualityResult) (bool, error)
	DisplayRows(ctx context.Context) ([]QualityDisplayRow, error)
	SaveDisplayRow(ctx context.Context, row QualityDisplayRow) (*QualityDisplayRow, error)
	DeleteDisplayRow(ctx context.Context, id int64) error
	HideArtwork(ctx context.Context, id int64) error
	TimelineEnabled(ctx context.Context) (bool, error)
	SetTimelineEnabled(ctx context.Context, enabled bool) error
	Timeline(ctx context.Context, scope QualityTimelineScope, before int64, page int) ([]QualityTimelineRow, int, error)
	TimelinePreview(ctx context.Context, scope QualityTimelineScope, rowID, hour int64, index int) (*QualityTimelinePreview, error)
	Create(ctx context.Context, job *ModelQualityJob, items []ModelQualityResult) error
	Get(ctx context.Context, id int64) (*ModelQualityJob, error)
	List(ctx context.Context, page, size int) ([]ModelQualityJob, int, error)
	Results(ctx context.Context, jobID int64) ([]ModelQualityResult, error)
	Detail(ctx context.Context, id int64) (*ModelQualityResult, error)
	DeleteArtwork(ctx context.Context, id int64) error
	Rate(ctx context.Context, id int64, rating string) error
	Cancel(ctx context.Context, jobID int64) error
	Claim(ctx context.Context) (int64, error)
	Heartbeat(ctx context.Context, jobID int64) (bool, error)
	Start(ctx context.Context, id int64) (bool, error)
	Progress(ctx context.Context, item *ModelQualityResult) error
	Save(ctx context.Context, item *ModelQualityResult) error
	Finish(ctx context.Context, jobID int64, status string) error
	Cleanup(ctx context.Context, before time.Time) error
}
