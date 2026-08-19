package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/example/seqflow/internal/domain"
)

func methodHandler(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}

func resourceHandler(base string, collection, item map[string]http.HandlerFunc, actions map[string]map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		suffix := strings.TrimPrefix(r.URL.Path, base)
		if suffix == "" || suffix == "/" {
			if next := collection[r.Method]; next != nil {
				next(w, r)
				return
			}
		} else {
			for action, methods := range actions {
				if strings.HasSuffix(suffix, action) {
					if next := methods[r.Method]; next != nil {
						next(w, r)
						return
					}
				}
			}
			if next := item[r.Method]; next != nil {
				next(w, r)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效请求体", nil)
		return false
	}
	return true
}

func requestID(r *http.Request) (int64, bool) {
	parts := stringsSplitPath(r.URL.Path)
	for _, part := range parts {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil && id > 0 {
			return id, true
		}
	}
	return 0, false
}

func stringsSplitPath(path string) []string {
	var parts []string
	start := 0
	for i := 0; i <= len(path); i++ {
		if i == len(path) || path[i] == '/' {
			if start < i {
				parts = append(parts, path[start:i])
			}
			start = i + 1
		}
	}
	return parts
}

func (h *Handler) simpleActionImpl(w http.ResponseWriter, r *http.Request, fn func(int64) error) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "无效ID", nil)
		return
	}
	if err := fn(id); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listLibrariesImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListLibraries(r.Context(), parseFilter(r, []string{"status", "sample_id", "pool_id"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) getLibraryImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	item, err := h.svc.GetLibrary(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, toLibraryDTO(item))
}
func (h *Handler) adapterLigationImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.AdapterLigation(r.Context(), id, "operator") })
}
func (h *Handler) runAmplificationImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	var req CreateRunRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	run := &domain.AmplificationRun{RunCode: req.RunCode, TemperatureCurve: req.TemperatureCurve}
	if err := h.svc.AmplificationRun(r.Context(), id, run, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toRunDTO(run))
}
func (h *Handler) purifyLibraryImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.PurifyLibrary(r.Context(), id, "operator") })
}
func (h *Handler) qcLibraryImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	var req CreateQCRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	qc := &domain.QualityCheck{QCResultCode: req.QCResultCode, Concentration: req.Concentration}
	if err := h.svc.QC(r.Context(), id, qc, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toQCDTO(qc))
}
func (h *Handler) cancelLibraryImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.CancelLibrary(r.Context(), id, "operator") })
}

func (h *Handler) createAdapterImpl(w http.ResponseWriter, r *http.Request) {
	var req CreateAdapterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	a := &domain.AdapterBatch{BatchCode: req.BatchCode, AdapterType: req.AdapterType, TotalCount: req.TotalCount}
	if err := h.svc.CreateAdapter(r.Context(), a, r.Header.Get("Idempotency-Key")); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toAdapterDTO(a))
}
func (h *Handler) listAdaptersImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListAdapters(r.Context(), parseFilter(r, []string{"status", "adapter_type"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) getAdapterImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	item, err := h.svc.GetAdapter(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, toAdapterDTO(item))
}
func (h *Handler) cancelAdapterImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.CancelAdapter(r.Context(), id, "operator") })
}

func (h *Handler) createRunImpl(w http.ResponseWriter, r *http.Request) {
	var req CreateRunRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	run := &domain.AmplificationRun{RunCode: req.RunCode, TemperatureCurve: req.TemperatureCurve}
	if err := h.svc.AmplificationRun(r.Context(), req.LibraryID, run, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toRunDTO(run))
}
func (h *Handler) listRunsImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListRuns(r.Context(), parseFilter(r, []string{"status", "library_id"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) getRunImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	item, err := h.svc.GetRun(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, toRunDTO(item))
}
func (h *Handler) validateRunImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.ValidateRun(r.Context(), id, "operator") })
}
func (h *Handler) cancelRunImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.CancelRun(r.Context(), id, "operator") })
}

func (h *Handler) createQCImpl(w http.ResponseWriter, r *http.Request) {
	var req CreateQCRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	qc := &domain.QualityCheck{QCResultCode: req.QCResultCode, LibraryID: req.LibraryID, Concentration: req.Concentration}
	if err := h.svc.QC(r.Context(), req.LibraryID, qc, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toQCDTO(qc))
}
func (h *Handler) listQCsImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListQCs(r.Context(), parseFilter(r, []string{"status", "library_id"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) getQCImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	item, err := h.svc.GetQC(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, toQCDTO(item))
}
func (h *Handler) reviewQCImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	var req ReviewQCRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.svc.ReviewQC(r.Context(), id, req.Comment, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (h *Handler) createPoolImpl(w http.ResponseWriter, r *http.Request) {
	var req CreatePoolRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	p := &domain.Pool{PoolCode: req.PoolCode}
	if err := h.svc.CreatePool(r.Context(), p, r.Header.Get("Idempotency-Key")); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 201, toPoolDTO(p))
}
func (h *Handler) listPoolsImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListPools(r.Context(), parseFilter(r, []string{"status"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	out := make([]map[string]interface{}, 0, len(items))
	for _, p := range items {
		out = append(out, toPoolDTO(p))
	}
	writeJSON(w, 200, ListResponse{Items: out, Total: len(out), Limit: limit, Offset: offset})
}
func (h *Handler) getPoolImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	item, err := h.svc.GetPool(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, toPoolDTO(item))
}
func (h *Handler) addLibraryToPoolImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	var req AddLibraryToPoolRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.svc.AddLibraryToPool(r.Context(), id, req.LibraryID, req.Volume, "operator"); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) preparePoolImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.PreparePool(r.Context(), id, "operator") })
}
func (h *Handler) registerSequencingImpl(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		writeError(w, 400, "BAD_REQUEST", "无效ID", nil)
		return
	}
	var req RegisterSequencingRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	handoff := &domain.SequencingHandoff{PoolID: id, Operator: req.Operator, Comment: req.Comment}
	if err := h.svc.RegisterSequencing(r.Context(), id, handoff, req.Operator); err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, handoff)
}
func (h *Handler) cancelPoolImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.CancelPool(r.Context(), id, "operator") })
}
func (h *Handler) lowQCInPoolsImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.LowQCInPools(r.Context(), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) adapterReuseImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.AdapterReuse(r.Context(), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) listAuditImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListAudit(r.Context(), parseFilter(r, []string{"object_type", "action"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) listBackgroundTasksImpl(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	items, err := h.svc.ListBackgroundTasks(r.Context(), parseFilter(r, []string{"status", "object_type"}), limit, offset)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, 200, ListResponse{Items: items, Total: len(items), Limit: limit, Offset: offset})
}
func (h *Handler) retryBackgroundTaskImpl(w http.ResponseWriter, r *http.Request) {
	h.simpleActionImpl(w, r, func(id int64) error { return h.svc.RetryBackgroundTask(r.Context(), id, "operator") })
}
