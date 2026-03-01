package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"todo-app/task"
)

// Экспорт задачи в CSV файл - ExportCSV
func ExportCSV(tasks []task.Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("ошибка создания файла: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"ID", "Description", "Done"}); err != nil {
		return fmt.Errorf("ошибка записи заголовка: %w", err)
	}

	for _, t := range tasks {
		record := []string{
			strconv.Itoa(t.ID),
			t.Description,
			strconv.FormatBool(t.Done),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("ошибка записи строки: %w", err)
		}
	}

	return nil
}

// Импорт задач из CSV файла - ImportCSV
func ImportCSV(filename string) ([]task.Task, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия файла: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения CSV: %w", err)
	}

	if len(records) < 2 {
		return []task.Task{}, nil
	}

	var tasks []task.Task

	for i, record := range records[1:] {
		if len(record) < 3 {
			return nil, fmt.Errorf("строка %d: недостаточно полей", i+2)
		}

		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("строка %d: некорректный ID: %v", i+2, err)
		}

		done, err := strconv.ParseBool(record[2])
		if err != nil {
			return nil, fmt.Errorf("строка %d: некорректный статус Done: %v", i+2, err)
		}

		task := task.Task{
			ID:          id,
			Description: record[1],
			Done:        done,
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}
