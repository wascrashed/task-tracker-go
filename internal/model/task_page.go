package model

// TaskPage is a paginated response payload for task list endpoint.
type TaskPage struct {
	Items  []Task `json:"items"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
	Total  int    `json:"total"`
}
