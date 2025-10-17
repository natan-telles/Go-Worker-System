package monitor

import (
	job "natan/internal/job"
	"sync"
)

type Monitor struct {
	Results []job.JobResult
	Mutex   sync.Mutex
}
