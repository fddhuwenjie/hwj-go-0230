package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/example/seqflow/internal/domain"
	"github.com/example/seqflow/internal/service"
)

type Handler struct {
	svc    *service.Service
	logger interface{}
}

func NewHandler(svc *service.Service, logger interface{}) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.routes().ServeHTTP(w, r)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createSample(w http.ResponseWriter, r *http.Request) {
	var req CreateSampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效请求体", nil)
		return
	}
	sample := &domain.Sample{
		SampleCode:        req.SampleCode,
		Name:              req.Name,
		Degradation:       req.Degradation,
		ExtractionBatch:   req.ExtractionBatch,
		WellPosition:      req.WellPosition,
		NormalizationPlan: req.NormalizationPlan,
	}
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if err := h.svc.CreateSample(r.Context(), sample, idempotencyKey); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSampleDTO(sample))
}

func (h *Handler) getSample(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效ID", nil)
		return
	}
	sample, err := h.svc.GetSample(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSampleDTO(sample))
}

func (h *Handler) listSamples(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	filter := parseFilter(r, []string{"status"})
	items, err := h.svc.ListSamples(r.Context(), filter, limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}

func (h *Handler) diluteSample(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效ID", nil)
		return
	}
	if err := h.svc.DiluteSample(r.Context(), id, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) cancelSample(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效ID", nil)
		return
	}
	if err := h.svc.CancelSample(r.Context(), id, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createLibrary(w http.ResponseWriter, r *http.Request) {
	var req CreateLibraryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效请求体", nil)
		return
	}
	lib := &domain.Library{
		LibraryCode:    req.LibraryCode,
		SampleID:       req.SampleID,
		AdapterBatchID: req.AdapterBatchID,
	}
	if err := h.svc.CreateLibrary(r.Context(), lib, r.Header.Get("Idempotency-Key")); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLibraryDTO(lib))
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	var domainErr *domain.Error
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "STATE_TRANSITION_INVALID", "ADAPTER_REUSE_IN_POOL", "QC_CONCENTRATION_BELOW_THRESHOLD", "SAMPLE_DEGRADATION_MISSING", "TEMPERATURE_CURVE_INVALID", "TEMPERATURE_CURVE_MISSING", "POOL_STATUS_INVALID", "LIBRARY_NOT_QC_COMPLETED", "POOL_EMPTY", "QC_NOT_FOUND":
			writeError(w, http.StatusBadRequest, domainErr.Code, domainErr.Message, nil)
		case "VERSION_CONFLICT", "IDEMPOTENCY_CONFLICT":
			writeError(w, http.StatusConflict, domainErr.Code, domainErr.Message, nil)
		case "NOT_FOUND":
			writeError(w, http.StatusNotFound, domainErr.Code, domainErr.Message, nil)
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", domainErr.Message, nil)
		}
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "资源不存在", nil)
		return
	}
	if errors.Is(err, domain.ErrVersionConflict) {
		writeError(w, http.StatusConflict, "VERSION_CONFLICT", "版本冲突", nil)
		return
	}
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "内部错误", nil)
}

func parseID(path, prefix string) int64 {
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) == 0 {
		return 0
	}
	id, _ := strconv.ParseInt(parts[0], 10, 64)
	return id
}

func parsePagination(r *http.Request) (int, int) {
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	return limit, offset
}

func parseFilter(r *http.Request, allowedKeys []string) map[string]interface{} {
	filter := make(map[string]interface{})
	for _, key := range allowedKeys {
		if val := r.URL.Query().Get(key); val != "" {
			filter[key] = val
		}
	}
	return filter
}
