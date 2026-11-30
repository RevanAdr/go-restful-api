package tasks

func ToResponses(entities []Task) []Response {
	var results []Response
	for _, v := range entities {
		result := Response{
			Task_name:   v.Task_name,
			Task_detail: v.Task_detail,
		}
		results = append(results, result)
	}
	return results
}
