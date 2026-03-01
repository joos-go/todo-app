## Мини-приложение на Go

### Консольное приложение для управления задачами

Сборка
```bash
go build -o todo
```

Использование
```bash
Использование:
  add --desc=<описание>                    - Добавить новую задачу
  list --filter=<all/done/pending>         - Вывести список задач
  complete --id=<ID>                       - Отметить задачу выполненной
  delete --id=<ID>                         - Удалить задачу
  export --format=<csv/json> --out=<файл>  - Экспортировать задачи
  load --file=<файл>                       - Импортировать задачи
```

Примеры
```bash
# Добавление задач
./todo add --desc="Изучить Go"
./todo add --desc="Написать документацию"
./todo add --desc="Отправить на проверку"

# Просмотр задач
./todo list
./todo list --filter=pending
./todo list --filter=done

# Отметить задачу выполненной
./todo complete --id=1
./todo list --filter=done

# Удалить задачу
./todo delete --id=2
./todo list

# Экспорт задач
./todo export --format=json --out=backup.json
./todo export --format=csv --out=backup.csv

# Импорт задач
./todo delete --id=1
./todo load --file=backup.json
./todo list

# Проверка обработки ошибок
./todo add  # Ошибка: флаг --desc обязателен
./todo complete --id=999  # Ошибка: задача не найдена
./todo export --format=xml --out=test.xml  # Ошибка: неподдерживаемый формат
```
