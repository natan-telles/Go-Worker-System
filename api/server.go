package api

import (
	"encoding/json"
	"fmt"
	"natan/internal/job"
	monitor "natan/internal/monitor"
	"net/http"
	"time"
)

type Server struct {
	JobChannel chan<- job.Job
	Monitor    *monitor.Monitor
}

func NewServer(jobs chan<- job.Job, m *monitor.Monitor) *Server {
	return &Server{
		JobChannel: jobs,
		Monitor:    m,
	}
}

func (s *Server) Run(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/submit_job", s.handleSubmitJob())
	mux.HandleFunc("/status", s.handleGetStatus())

	fmt.Printf("API Initialized. Listening on %s. Send POST requests to /submit_job and GET to /status\n", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *Server) handleSubmitJob() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var newJob job.Job
		err := json.NewDecoder(r.Body).Decode(&newJob)
		if err != nil {
			http.Error(w, "Invalid JSON input: "+err.Error(), http.StatusBadRequest)
			return
		}

		const JobQueueTimeout = 50 * time.Millisecond
		select {
		case s.JobChannel <- newJob:
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(fmt.Sprintf("Job ID %d accepted and queued successfully.", newJob.UserID)))
		case <-time.After(JobQueueTimeout):
			http.Error(w, "Service busy. Try again later.", http.StatusServiceUnavailable)
		}
	}
}

func (s *Server) handleGetStatus() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.Monitor.Mutex.Lock()
		reportString := monitor.ShowEficiency(s.Monitor.Results)
		s.Monitor.Mutex.Unlock()

		w.WriteHeader(http.StatusOK) // 200 OK
		w.Write([]byte(reportString))
	}
}
