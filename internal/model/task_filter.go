package model

// TaskFilter defines list query options for tasks endpoint.
type TaskFilter struct {
	Done   *bool
	Search string
	Limit  int
	Offset int
}
