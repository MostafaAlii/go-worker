package http

import (
	"encoding/json"
	"net/http"

	"go-worker/internal/domain"
	"go-worker/internal/repository"
	"go-worker/internal/service"
	usecase "go-worker/internal/usecase"

	"github.com/gorilla/mux"
	glog "go-worker/internal/infra/logger"
)

type Server struct {
	addr string
	wp   *service.WorkerPool
	fac  *service.ProcessorFactoryImpl
}

func NewServer(addr string) *Server {
	repo := repository.NewLocalFileRepo()
	fac := service.NewProcessorFactory(repo)
	wp := service.NewWorkerPool(4, fac) // concurrency 4
	return &Server{addr: addr, wp: wp, fac: fac}
}

func (s *Server) ListenAndServe() error {
	r := mux.NewRouter()
	r.HandleFunc("/ping", s.ping).Methods("GET")
	r.HandleFunc("/process", s.processHandler).Methods("POST")
	return http.ListenAndServe(s.addr, r)
}

func (s *Server) ping(w http.ResponseWriter, r *http.Request) {
	glog.GetLogger().Println("ping received")
	w.Write([]byte("pong from go"))
}

type processReq struct {
	Type   string            `json:"type"`
	Path   string            `json:"path"`
	Params map[string]string `json:"params,omitempty"`
	Async  bool              `json:"async,omitempty"`
}

func (s *Server) processHandler(w http.ResponseWriter, r *http.Request) {
	var req processReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}

	// ASYNC mode → send job to WorkerPool
	if req.Async {
		// build a Job and submit it to the worker pool
		job := service.Job{
			Type:   req.Type,
			Path:   req.Path,
			Params: req.Params,
			// channels to receive result/error if needed later
			Result: make(chan domain.ProcessResult, 1),
			Err:    make(chan error, 1),
		}

		// submit job (Submit accepts a Job)
		s.wp.Submit(job)

		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"status":"accepted"}`))
		return
	}

	// SYNC mode → Execute usecase directly
	uc := usecase.NewProcessUseCase(s.fac)
	res, err := uc.Execute(req.Type, req.Path, req.Params)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}