package tasks

type Request struct {
	Task_name   string `json:"task_name,omitempty"`
	Task_detail string `json:"task_detail,omitempty"`
}

type Response struct {
	Task_name   string `json:"task_name,omitempty"`
	Task_detail string `json:"task_detail,omitempty"`
}
