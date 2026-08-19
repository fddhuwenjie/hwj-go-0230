package domain

import "time"

// 核心领域实体

type SampleStatus string

const (
	SampleDraft      SampleStatus = "DRAFT"
	SamplePending    SampleStatus = "PENDING"
	SampleProcessing SampleStatus = "PROCESSING"
	SampleReview     SampleStatus = "REVIEW"
	SampleCompleted  SampleStatus = "COMPLETED"
	SampleCancelled  SampleStatus = "CANCELLED"
	SampleFailed     SampleStatus = "FAILED"
)

type Sample struct {
	ID                int64        `json:"id"`
	SampleCode        string       `json:"sample_code"`
	Name              string       `json:"name"`
	Status            SampleStatus `json:"status"`
	Version           int          `json:"version"`
	Degradation       string       `json:"degradation"`
	ExtractionBatch   string       `json:"extraction_batch"`
	WellPosition      string       `json:"well_position"`
	NormalizationPlan string       `json:"normalization_plan"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

// 文库管
type LibraryStatus string

const (
	LibraryDraft       LibraryStatus = "DRAFT"
	LibraryPending     LibraryStatus = "PENDING"
	LibraryLigated     LibraryStatus = "LIGATED"
	LibraryAmplified   LibraryStatus = "AMPLIFIED"
	LibraryPurified    LibraryStatus = "PURIFIED"
	LibraryQCCompleted LibraryStatus = "QC_COMPLETED"
	LibraryInPool      LibraryStatus = "IN_POOL"
	LibraryCompleted   LibraryStatus = "COMPLETED"
	LibraryCancelled   LibraryStatus = "CANCELLED"
	LibraryFailed      LibraryStatus = "FAILED"
)

type Library struct {
	ID             int64         `json:"id"`
	LibraryCode    string        `json:"library_code"`
	SampleID       int64         `json:"sample_id"`
	AdapterBatchID int64         `json:"adapter_batch_id"`
	Status         LibraryStatus `json:"status"`
	Version        int           `json:"version"`
	Concentration  float64       `json:"concentration"` // ng/ul
	PoolID         *int64        `json:"pool_id"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// 接头批次
type AdapterStatus string

const (
	AdapterAvailable AdapterStatus = "AVAILABLE"
	AdapterDepleted  AdapterStatus = "DEPLETED"
	AdapterCancelled AdapterStatus = "CANCELLED"
)

type AdapterBatch struct {
	ID          int64         `json:"id"`
	BatchCode   string        `json:"batch_code"`
	AdapterType string        `json:"adapter_type"`
	Status      AdapterStatus `json:"status"`
	Version     int           `json:"version"`
	TotalCount  int           `json:"total_count"`
	UsedCount   int           `json:"used_count"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// 扩增仪运行
type RunStatus string

const (
	RunDraft      RunStatus = "DRAFT"
	RunScheduled  RunStatus = "SCHEDULED"
	RunInProgress RunStatus = "IN_PROGRESS"
	RunValidated  RunStatus = "VALIDATED"
	RunFailed     RunStatus = "FAILED"
	RunCancelled  RunStatus = "CANCELLED"
	RunCompleted  RunStatus = "COMPLETED"
)

type AmplificationRun struct {
	ID               int64     `json:"id"`
	RunCode          string    `json:"run_code"`
	LibraryID        int64     `json:"library_id"`
	Status           RunStatus `json:"status"`
	Version          int       `json:"version"`
	TemperatureCurve string    `json:"temperature_curve"` // JSON string
	ValidatedCurve   bool      `json:"validated_curve"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// 质检结果
type QCStatus string

const (
	QCPending   QCStatus = "PENDING"
	QCPassed    QCStatus = "PASSED"
	QCFailed    QCStatus = "FAILED"
	QCReviewed  QCStatus = "REVIEWED"
	QCCancelled QCStatus = "CANCELLED"
)

type QualityCheck struct {
	ID            int64     `json:"id"`
	QCResultCode  string    `json:"qc_result_code"`
	LibraryID     int64     `json:"library_id"`
	Concentration float64   `json:"concentration"`
	Status        QCStatus  `json:"status"`
	Version       int       `json:"version"`
	ReviewComment string    `json:"review_comment"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Pool represents a prepared sequencing library pool.
type Pool struct {
	ID        int64     `json:"id"`
	PoolCode  string    `json:"pool_code"`
	Status    string    `json:"status"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 辅助实体

type ExtractionBatch struct {
	ID             int64     `json:"id"`
	BatchCode      string    `json:"batch_code"`
	SampleID       int64     `json:"sample_id"`
	ExtractionDate time.Time `json:"extraction_date"`
	CreatedAt      time.Time `json:"created_at"`
}

type WellPosition struct {
	ID       int64  `json:"id"`
	SampleID int64  `json:"sample_id"`
	PlateID  string `json:"plate_id"`
	Row      string `json:"row"`
	Column   int    `json:"column"`
}

type NormalizationPlan struct {
	ID         int64   `json:"id"`
	SampleID   int64   `json:"sample_id"`
	TargetConc float64 `json:"target_conc"`
	Volume     float64 `json:"volume"`
	Diluent    string  `json:"diluent"`
}

type PoolRecipe struct {
	ID        int64   `json:"id"`
	PoolID    int64   `json:"pool_id"`
	LibraryID int64   `json:"library_id"`
	Volume    float64 `json:"volume"`
}

type FailureRedoTask struct {
	ID         int64     `json:"id"`
	ObjectType string    `json:"object_type"`
	ObjectID   int64     `json:"object_id"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	Retries    int       `json:"retries"`
	NextRunAt  time.Time `json:"next_run_at"`
	LastError  string    `json:"last_error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SequencingHandoff struct {
	ID          int64     `json:"id"`
	PoolID      int64     `json:"pool_id"`
	Operator    string    `json:"operator"`
	HandoffTime time.Time `json:"handoff_time"`
	Comment     string    `json:"comment"`
}

// 规则版本等

type RuleVersion struct {
	ID          int64     `json:"id"`
	RuleCode    string    `json:"rule_code"`
	Version     int       `json:"version"`
	Description string    `json:"description"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

type ExecutionBatch struct {
	ID        int64     `json:"id"`
	BatchType string    `json:"batch_type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ExceptionEvent struct {
	ID            int64     `json:"id"`
	ObjectType    string    `json:"object_type"`
	ObjectID      int64     `json:"object_id"`
	ExceptionType string    `json:"exception_type"`
	Description   string    `json:"description"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type ReviewTask struct {
	ID         int64     `json:"id"`
	ObjectType string    `json:"object_type"`
	ObjectID   int64     `json:"object_id"`
	AssignedTo string    `json:"assigned_to"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type AuditRecord struct {
	ID         int64     `json:"id"`
	ObjectType string    `json:"object_type"`
	ObjectID   int64     `json:"object_id"`
	Action     string    `json:"action"`
	Operator   string    `json:"operator"`
	Context    string    `json:"context"`
	CreatedAt  time.Time `json:"created_at"`
}

type BackgroundTask struct {
	ID         int64     `json:"id"`
	TaskType   string    `json:"task_type"`
	ObjectType string    `json:"object_type"`
	ObjectID   int64     `json:"object_id"`
	Status     string    `json:"status"`
	Retries    int       `json:"retries"`
	MaxRetries int       `json:"max_retries"`
	NextRunAt  time.Time `json:"next_run_at"`
	LastError  string    `json:"last_error"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
