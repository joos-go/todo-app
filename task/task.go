package task

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

// Новая задача - NewTask
func NewTask(id int, description string) Task {
	return Task{
		ID:          id,
		Description: description,
		Done:        false,
	}
}
