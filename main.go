package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"todo-app/manager"
	"todo-app/storage"
	"todo-app/task"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Загружаем задачи из файла
	tasks, err := storage.LoadJSON()
	if err != nil {
		fmt.Printf("Ошибка загрузки задач: %v\n", err)
		os.Exit(1)
	}

	// Создаем менеджер задач
	taskManager := manager.NewManager(tasks)

	// Обрабатываем команду
	command := os.Args[1]

	switch command {
	case "add":
		handleAdd(taskManager, os.Args[2:])
	case "list":
		handleList(taskManager, os.Args[2:])
	case "complete":
		handleComplete(taskManager, os.Args[2:])
	case "delete":
		handleDelete(taskManager, os.Args[2:])
	case "export":
		handleExport(taskManager, os.Args[2:])
	case "load":
		handleLoad(taskManager, os.Args[2:])
	default:
		fmt.Printf("Неизвестная команда: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Использование:")
	fmt.Println("  add --desc=<описание>                    - Добавить новую задачу")
	fmt.Println("  list --filter=<all/done/pending>         - Вывести список задач")
	fmt.Println("  complete --id=<ID>                       - Отметить задачу выполненной")
	fmt.Println("  delete --id=<ID>                         - Удалить задачу")
	fmt.Println("  export --format=<csv/json> --out=<файл>  - Экспортировать задачи")
	fmt.Println("  load --file=<файл>                       - Импортировать задачи")
}

// Добавление - add
func handleAdd(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("add", flag.ExitOnError)
	desc := cmd.String("desc", "", "Описание задачи")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	if *desc == "" {
		fmt.Println("Ошибка: флаг --desc обязателен")
		os.Exit(1)
	}

	task, err := manager.Add(*desc)
	if err != nil {
		fmt.Printf("Ошибка добавления задачи: %v\n", err)
		os.Exit(1)
	}

	if err := storage.SaveJSON(manager.GetTasks()); err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Задача добавлена: [%d] %s\n", task.ID, task.Description)
}

// Вывод - list
func handleList(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("list", flag.ExitOnError)
	filter := cmd.String("filter", "all", "Фильтр задач (all/done/pending)")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	var tasks []task.Task
	switch *filter {
	case "all":
		tasks = manager.ListAll()
	case "done":
		tasks = manager.ListDone()
	case "pending":
		tasks = manager.ListPending()
	default:
		fmt.Printf("Ошибка: неизвестный фильтр '%s'. Используйте all/done/pending\n", *filter)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Println("Задачи не найдены")
		return
	}

	fmt.Println("Список задач:")
	for _, t := range tasks {
		status := " "
		if t.Done {
			status = "✓"
		}
		fmt.Printf("[%s] [%d] %s\n", status, t.ID, t.Description)
	}
}

// Выполнение задачи - complete
func handleComplete(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("complete", flag.ExitOnError)
	id := cmd.Int("id", 0, "ID задачи")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	if *id == 0 {
		fmt.Println("Ошибка: флаг --id обязателен")
		os.Exit(1)
	}

	if err := manager.Complete(*id); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	if err := storage.SaveJSON(manager.GetTasks()); err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Задача %d отмечена как выполненная\n", *id)
}

// Удаление задачи - delete
func handleDelete(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("delete", flag.ExitOnError)
	id := cmd.Int("id", 0, "ID задачи")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	if *id == 0 {
		fmt.Println("Ошибка: флаг --id обязателен")
		os.Exit(1)
	}

	if err := manager.Delete(*id); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	if err := storage.SaveJSON(manager.GetTasks()); err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Задача %d удалена\n", *id)
}

// Экспорт задач - export
func handleExport(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("export", flag.ExitOnError)
	format := cmd.String("format", "", "Формат экспорта (csv/json)")
	out := cmd.String("out", "", "Выходной файл")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	if *format == "" || *out == "" {
		fmt.Println("Ошибка: флаги --format и --out обязательны")
		os.Exit(1)
	}

	var err error
	switch strings.ToLower(*format) {
	case "json":
		err = storage.ExportJSON(manager.GetTasks(), *out)
	case "csv":
		err = storage.ExportCSV(manager.GetTasks(), *out)
	default:
		fmt.Printf("Ошибка: неподдерживаемый формат '%s'. Используйте json или csv\n", *format)
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("Ошибка экспорта: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Задачи экспортированы в %s\n", *out)
}

// Импорт задач - load
func handleLoad(manager *manager.Manager, args []string) {
	cmd := flag.NewFlagSet("load", flag.ExitOnError)
	file := cmd.String("file", "", "Файл для импорта")

	if err := cmd.Parse(args); err != nil {
		fmt.Printf("Ошибка парсинга аргументов: %v\n", err)
		os.Exit(1)
	}

	if *file == "" {
		fmt.Println("Ошибка: флаг --file обязателен")
		os.Exit(1)
	}

	var importedTasks []task.Task
	var err error

	if strings.HasSuffix(strings.ToLower(*file), ".json") {
		importedTasks, err = storage.ImportJSON(*file)
	} else if strings.HasSuffix(strings.ToLower(*file), ".csv") {
		importedTasks, err = storage.ImportCSV(*file)
	} else {
		fmt.Println("Ошибка: неподдерживаемый формат файла. Используйте .json или .csv")
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("Ошибка импорта: %v\n", err)
		os.Exit(1)
	}

	for _, t := range importedTasks {
		manager.AddExisting(t)
	}

	if err := storage.SaveJSON(manager.GetTasks()); err != nil {
		fmt.Printf("Ошибка сохранения: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Импортировано %d задач из %s\n", len(importedTasks), *file)
}
