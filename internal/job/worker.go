package job

import (
	"fmt"
	"sync"

	email "natan/pkg/email"
	//webhook "natan/pkg/webhook"
)

func Workers(id int, jobs <-chan Job, results chan<- JobResult, wg *sync.WaitGroup) {
	defer wg.Done() // say to waitgroup task is finished when exiting the func
	var result JobResult
	for job := range jobs {
		switch job.TaskType {
		case TaskCreateProfile:
			result = JobResult{JobID: job.UserID, Status: "SUCCESS", ResultValue: fmt.Sprintf("Profile ID: %d", job.UserID), Error: ""}
		case TaskSendEmail:
			sent, errMsg := email.SendEmail(job.Email)
			if sent {
				result = JobResult{JobID: job.UserID, Status: "SUCCESS", ResultValue: "200", Error: ""}
			} else {
				result = JobResult{JobID: job.UserID, Status: "ERROR", ResultValue: "400", Error: errMsg}
			}
		default:
			result = JobResult{
				JobID:  job.UserID,
				Status: "ERROR",
				Error:  fmt.Sprintf("Invalid TaskType: %s", job.TaskType),
			}
		}

		if job.CallbackURL != "" {
			fmt.Printf("[WEBHOOK] Job %d (%s): final result sent to %s\n",
				job.UserID, job.TaskType, job.CallbackURL)
			//webhook.sendWebhook(result, job.CallbackURL)
		} else {
			// Se não houver URL, apenas logamos o resultado final
			fmt.Printf("[LOG] Job %d (%s): Finished with success %s. No Callback URL received.\n",
				job.UserID, job.TaskType, "SUCCESS")
		}

		results <- result
	}
}
