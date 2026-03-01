package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"todo-app/task"
)

const tasksFile = "tasks.json"

// Загрузка задач из JSON файла - LoadJSON
func LoadJSON() ([]task.Task, error) {
	file, err := os.Open(tasksFile)
	if err != nil {
		if os.IsNotExist(err) {
			// Если файл не существует, возвращаем пустой список
			return []task.Task{}, nil
		}
		return nil, fmt.Errorf("ошибка открытия файла: %w", err)
	}
	defer file.Close()

	var tasks []task.Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		return nil, fmt.Errorf("ошибка декодирования JSON: %w", err)
	}

	return tasks, nil
}

// Сохранение задач в JSON файл - SaveJSON
func SaveJSON(tasks []task.Task) error {
	file, err := os.Create(tasksFile)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		return fmt.Errorf("ошибка кодирования JSON: %w", err)
	}

	return nil
}

// Экспорт задач в JSON файл - ExportJSON
func ExportJSON(tasks []task.Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		return fmt.Errorf("ошибка кодирования JSON: %w", err)
	}

	return nil
}

// Импорт задач из JSON файла - ImportJSON
func ImportJSON(filename string) ([]task.Task, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия файла: %w", err)
	}
	defer file.Close()

	var tasks []task.Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		return nil, fmt.Errorf("ошибка декодирования JSON: %w", err)
	}

	return tasks, nil
}
