package http

import "github.com/example/seqflow/internal/domain"

// 请求 DTO
type CreateSampleRequest struct {
	SampleCode        string `json:"sample_code"`
	Name              string `json:"name"`
	Degradation       string `json:"degradation"`
	ExtractionBatch   string `json:"extraction_batch"`
	WellPosition      string `json:"well_position"`
	NormalizationPlan string `json:"normalization_plan"`
}

type CreateLibraryRequest struct {
	LibraryCode    string `json:"library_code"`
	SampleID       int64  `json:"sample_id"`
	AdapterBatchID int64  `json:"adapter_batch_id"`
}

type CreateAdapterRequest struct {
	BatchCode   string `json:"batch_code"`
	AdapterType string `json:"adapter_type"`
	TotalCount  int    `json:"total_count"`
}

type CreateRunRequest struct {
	RunCode          string `json:"run_code"`
	LibraryID        int64  `json:"library_id"`
	TemperatureCurve string `json:"temperature_curve"`
}

type CreateQCRequest struct {
	QCResultCode  string  `json:"qc_result_code"`
	LibraryID     int64   `json:"library_id"`
	Concentration float64 `json:"concentration"`
}

type CreatePoolRequest struct {
	PoolCode string `json:"pool_code"`
}

type AddLibraryToPoolRequest struct {
	LibraryID int64   `json:"library_id"`
	Volume    float64 `json:"volume"`
}

type RegisterSequencingRequest struct {
	Operator string `json:"operator"`
	Comment  string `json:"comment"`
}

type ReviewQCRequest struct {
	Comment string `json:"comment"`
}

// 响应 DTO
type ListResponse struct {
	Items  interface{} `json:"items"`
	Total  int         `json:"total"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
}

func toSampleDTO(s *domain.Sample) map[string]interface{} {
	return map[string]interface{}{
		"id":                 s.ID,
		"sample_code":        s.SampleCode,
		"name":               s.Name,
		"status":             s.Status,
		"version":            s.Version,
		"degradation":        s.Degradation,
		"extraction_batch":   s.ExtractionBatch,
		"well_position":      s.WellPosition,
		"normalization_plan": s.NormalizationPlan,
		"created_at":         s.CreatedAt,
		"updated_at":         s.UpdatedAt,
	}
}

func toLibraryDTO(l *domain.Library) map[string]interface{} {
	return map[string]interface{}{
		"id":               l.ID,
		"library_code":     l.LibraryCode,
		"sample_id":        l.SampleID,
		"adapter_batch_id": l.AdapterBatchID,
		"status":           l.Status,
		"version":          l.Version,
		"concentration":    l.Concentration,
		"pool_id":          l.PoolID,
		"created_at":       l.CreatedAt,
		"updated_at":       l.UpdatedAt,
	}
}

func toAdapterDTO(a *domain.AdapterBatch) map[string]interface{} {
	return map[string]interface{}{"id": a.ID, "batch_code": a.BatchCode, "adapter_type": a.AdapterType, "status": a.Status, "version": a.Version, "total_count": a.TotalCount, "used_count": a.UsedCount, "created_at": a.CreatedAt, "updated_at": a.UpdatedAt}
}

func toRunDTO(r *domain.AmplificationRun) map[string]interface{} {
	return map[string]interface{}{"id": r.ID, "run_code": r.RunCode, "library_id": r.LibraryID, "status": r.Status, "version": r.Version, "temperature_curve": r.TemperatureCurve, "validated_curve": r.ValidatedCurve, "created_at": r.CreatedAt, "updated_at": r.UpdatedAt}
}

func toQCDTO(q *domain.QualityCheck) map[string]interface{} {
	return map[string]interface{}{"id": q.ID, "qc_result_code": q.QCResultCode, "library_id": q.LibraryID, "concentration": q.Concentration, "status": q.Status, "version": q.Version, "review_comment": q.ReviewComment, "created_at": q.CreatedAt, "updated_at": q.UpdatedAt}
}

func toPoolDTO(p *domain.Pool) map[string]interface{} {
	return map[string]interface{}{"id": p.ID, "pool_code": p.PoolCode, "status": p.Status, "version": p.Version, "created_at": p.CreatedAt, "updated_at": p.UpdatedAt}
}
