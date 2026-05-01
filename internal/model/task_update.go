package model

// TaskUpdate holds patch-like fields for updating an existing task.
// Nil means "field is not provided by client".
type TaskUpdate struct {
	ID    int
	Title *string
	Done  *bool
}
