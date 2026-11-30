package tasks

type Request struct {
	Task_name   string `json:"task_name"`
	Task_detail string `json:"task_detail"`
}

type Response struct {
	Task_name   string `json:"task_name"`
	Task_detail string `json:"task_detail"`
}
