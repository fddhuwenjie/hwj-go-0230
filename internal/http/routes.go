package http

import (
	"net/http"
	"time"
)

func (h *Handler) routes() http.Handler {
	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("/healthz", h.healthz)

	// 静态前端
	mux.Handle("/", http.FileServer(http.Dir("web")))

	// API v1
	api := http.NewServeMux()
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", api))

	// 样本
	samples := resourceHandler("/samples", map[string]http.HandlerFunc{"POST": h.createSample, "GET": h.listSamples}, map[string]http.HandlerFunc{"GET": h.getSample}, map[string]map[string]http.HandlerFunc{"/dilute": {"POST": h.diluteSample}, "/cancel": {"POST": h.cancelSample}})
	api.HandleFunc("/samples", samples)
	api.HandleFunc("/samples/", samples)

	// 文库
	libraries := resourceHandler("/libraries", map[string]http.HandlerFunc{"POST": h.createLibrary, "GET": h.listLibrariesImpl}, map[string]http.HandlerFunc{"GET": h.getLibraryImpl}, map[string]map[string]http.HandlerFunc{"/adapter-ligation": {"POST": h.adapterLigationImpl}, "/run-amplification": {"POST": h.runAmplificationImpl}, "/purify": {"POST": h.purifyLibraryImpl}, "/qc": {"POST": h.qcLibraryImpl}, "/cancel": {"POST": h.cancelLibraryImpl}})
	api.HandleFunc("/libraries", libraries)
	api.HandleFunc("/libraries/", libraries)

	// 接头批次
	adapters := resourceHandler("/adapters", map[string]http.HandlerFunc{"POST": h.createAdapterImpl, "GET": h.listAdaptersImpl}, map[string]http.HandlerFunc{"GET": h.getAdapterImpl}, map[string]map[string]http.HandlerFunc{"/cancel": {"POST": h.cancelAdapterImpl}})
	api.HandleFunc("/adapters", adapters)
	api.HandleFunc("/adapters/", adapters)

	// 扩增仪运行
	runs := resourceHandler("/runs", map[string]http.HandlerFunc{"POST": h.createRunImpl, "GET": h.listRunsImpl}, map[string]http.HandlerFunc{"GET": h.getRunImpl}, map[string]map[string]http.HandlerFunc{"/validate": {"POST": h.validateRunImpl}, "/cancel": {"POST": h.cancelRunImpl}})
	api.HandleFunc("/runs", runs)
	api.HandleFunc("/runs/", runs)

	// 质检结果
	qcs := resourceHandler("/qc", map[string]http.HandlerFunc{"POST": h.createQCImpl, "GET": h.listQCsImpl}, map[string]http.HandlerFunc{"GET": h.getQCImpl}, map[string]map[string]http.HandlerFunc{"/review": {"POST": h.reviewQCImpl}})
	api.HandleFunc("/qc", qcs)
	api.HandleFunc("/qc/", qcs)

	// 混合池
	pools := resourceHandler("/pools", map[string]http.HandlerFunc{"POST": h.createPoolImpl, "GET": h.listPoolsImpl}, map[string]http.HandlerFunc{"GET": h.getPoolImpl}, map[string]map[string]http.HandlerFunc{"/add-library": {"POST": h.addLibraryToPoolImpl}, "/prepare": {"POST": h.preparePoolImpl}, "/register-sequencing": {"POST": h.registerSequencingImpl}, "/cancel": {"POST": h.cancelPoolImpl}})
	api.HandleFunc("/pools", pools)
	api.HandleFunc("/pools/", pools)

	// 派生查询
	api.HandleFunc("/queries/low-qc-in-pools", methodHandler("GET", h.lowQCInPoolsImpl))
	api.HandleFunc("/queries/adapter-reuse", methodHandler("GET", h.adapterReuseImpl))

	// 审计
	api.HandleFunc("/audit", methodHandler("GET", h.listAuditImpl))

	// 后台任务
	backgroundTasks := resourceHandler("/background-tasks", map[string]http.HandlerFunc{"GET": h.listBackgroundTasksImpl}, map[string]http.HandlerFunc{}, map[string]map[string]http.HandlerFunc{"/retry": {"POST": h.retryBackgroundTaskImpl}})
	api.HandleFunc("/background-tasks", backgroundTasks)
	api.HandleFunc("/background-tasks/", backgroundTasks)

	return loggingMiddleware(recoverMiddleware(withTimeout(mux, 10*time.Second)), h.logger)
}
