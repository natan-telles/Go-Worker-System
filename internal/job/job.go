package job

const (
	TaskCreateProfile = "CREATE_PROFILE"
	TaskSendEmail     = "SEND_WELCOME_EMAIL"
)

type Job struct {
	UserID      int
	Email       string
	TaskType    string
	CallbackURL string
}

type JobResult struct {
	JobID       int
	Status      string
	ResultValue string
	Error       string
}
