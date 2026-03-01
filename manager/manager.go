package manager

import (
	"fmt"
	"todo-app/task"
)

type Manager struct {
	tasks  []task.Task
	nextID int
}

// Создает менеджер задач - NewManager
func NewManager(tasks []task.Task) *Manager {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	return &Manager{
		tasks:  tasks,
		nextID: maxID + 1,
	}
}

// Add - добавляет новую задачу
func (m *Manager) Add(description string) (task.Task, error) {
	if description == "" {
		return task.Task{}, fmt.Errorf("описание задачи не может быть пустым")
	}

	newTask := task.NewTask(m.nextID, description)
	m.tasks = append(m.tasks, newTask)
	m.nextID++

	return newTask, nil
}

// AddExisting - работы с задачами при импорте (из экспорта)
func (m *Manager) AddExisting(t task.Task) {
	for i, existing := range m.tasks {
		if existing.ID == t.ID {
			m.tasks[i] = t
			return
		}
	}

	m.tasks = append(m.tasks, t)
	if t.ID >= m.nextID {
		m.nextID = t.ID + 1
	}
}

// ListAll - возвращает все задачи
func (m *Manager) ListAll() []task.Task {
	return m.tasks
}

// ListDone - возвращает выполненные задачи
func (m *Manager) ListDone() []task.Task {
	var doneTasks []task.Task
	for _, t := range m.tasks {
		if t.Done {
			doneTasks = append(doneTasks, t)
		}
	}
	return doneTasks
}

// ListPending - возвращает невыполненные задачи
func (m *Manager) ListPending() []task.Task {
	var pendingTasks []task.Task
	for _, t := range m.tasks {
		if !t.Done {
			pendingTasks = append(pendingTasks, t)
		}
	}
	return pendingTasks
}

// Complete - отмечает задачу как выполненную
func (m *Manager) Complete(id int) error {
	for i, t := range m.tasks {
		if t.ID == id {
			m.tasks[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("задача с ID %d не найдена", id)
}

// Delete - удаляет задачу
func (m *Manager) Delete(id int) error {
	for i, t := range m.tasks {
		if t.ID == id {
			// Удаляем элемент из среза
			m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("задача с ID %d не найдена", id)
}

// GetTasks - возвращает все задачи
func (m *Manager) GetTasks() []task.Task {
	return m.tasks
}
