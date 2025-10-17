package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	job "natan/internal/job"
	"net/http"
	"time"
)

func SendWebhook(result job.JobResult, callbackURL string) {
	// 1. Serializar o JobResult para JSON
	payload, err := json.Marshal(result)
	if err != nil {
		fmt.Printf("[ERROR] Webhook: Failed to marshal JSON for Job %d: %v\n", result.JobID, err)
		return
	}

	// 2. Criar o payload no formato io.Reader esperado pelo http.Post
	body := bytes.NewBuffer(payload)

	// 3. POST (5 seconds timeout)
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(callbackURL, "application/json", body)

	if err != nil {
		fmt.Printf("[ERROR] Webhook: Failed to send for Job %d (%s): %v\n", result.JobID, result.Status, err)
		return
	}
	defer resp.Body.Close()

	// 4. Log webhook response
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		fmt.Printf("[ERROR] Webhook: Job %d received non-2xx status (%s) from %s\n",
			result.JobID, resp.Status, callbackURL)
	} else {
		fmt.Printf("[WEBHOOK SUCCESS] Job %d: Result sent to %s. Status: %s\n",
			result.JobID, callbackURL, resp.Status)
	}
}
