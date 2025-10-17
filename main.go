package main

import (
	"fmt"
	"log"
	"sync"

	api "natan/api"
	job "natan/internal/job"
	monitor "natan/internal/monitor"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: File .env not founded. Using native environment variables.")
	}

	jobChannel := make(chan job.Job, 10)      // Buffered Channel to tasks
	resultChannel := make(chan job.JobResult) // Channel to results
	fmt.Println("Workers System started.")

	monitor := &monitor.Monitor{ // pointer to struct
		Results: make([]job.JobResult, 0),
	}

	var wg sync.WaitGroup       // WaitGroup to keep Workers alive
	var wgResult sync.WaitGroup // WaitGroup to keep Results alive

	// Starting workers
	workNumbers := 3
	wg.Add(workNumbers) //
	for i := 1; i <= workNumbers; i++ {
		go job.Workers(i, jobChannel, resultChannel, &wg)
	}

	// Reading Goroutine (Leitor de Resultados)
	wgResult.Add(1)
	go func() {
		defer wgResult.Done()
		for result := range resultChannel {
			// Imprime no console para log
			fmt.Printf("[LOG] Job %d processed by Worker. Status: (%s) %s\n", result.JobID, result.Status, result.Error)

			// COLETANDO: Usa o Mutex DENTRO da struct Monitor
			monitor.Mutex.Lock()
			monitor.Results = append(monitor.Results, result)
			monitor.Mutex.Unlock()
		}
	}()

	apiServer := api.NewServer(jobChannel, monitor)
	err = apiServer.Run(":8080")
	if err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}
