package monitor

import (
	"fmt"
	job "natan/internal/job"
)

func ShowEficiency(results []job.JobResult) string {
	sucessfull := 0
	failed := 0
	totalTasks := len(results)

	if totalTasks == 0 {
		return "--- Final Report ---\nNo tasks have been processed yet."
	}

	for _, task := range results {
		if task.Status == "SUCCESS" {
			sucessfull++
		} else if task.Status == "ERROR" {
			failed++
		}
	}

	// Conversão para float64 para cálculo preciso da porcentagem
	sucessfullPercent := (float64(sucessfull) / float64(totalTasks)) * 100
	failedPercent := (float64(failed) / float64(totalTasks)) * 100

	// CORREÇÃO CRÍTICA: Usa fmt.Sprintf para criar a string de resposta!
	response := fmt.Sprintf(
		"--- Worker Pool Status ---\nTotal Processed: %d\nSuccessful tasks: %.2f%% (%d/%d)\nFailed tasks: %.2f%% (%d/%d)\n",
		totalTasks,
		sucessfullPercent, sucessfull, totalTasks,
		failedPercent, failed, totalTasks,
	)

	return response
}
