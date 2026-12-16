# Планировщик задач

Планировщик на Go с поиском и повторяющимися задачами. Данные хранятся в SQLite.

## Задания со звёздочкой

- Настройка порта через `TODO_PORT` и пути к базе через `TODO_DBFILE`.
- Повторение задач по дням недели и числам месяца.
- Поиск по заголовку, комментарию или дате в формате `ДД.ММ.ГГГГ`.
- Вход по паролю через `TODO_PASSWORD`.
- Запуск в Docker с базой на компьютере.

## Локальный запуск

Все команды выполняйте из корня проекта в Bash.

```bash
go run .
```

Откройте http://localhost:7540. По умолчанию сервер создаёт файл `scheduler.db` и не требует пароля.

Для запуска с паролем на http://localhost:8080 задайте переменные окружения.

```bash
TODO_PORT=8080 TODO_DBFILE=/tmp/scheduler.db TODO_PASSWORD=example123 go run .
```

## Тесты

В `tests/settings.go` включены `FullNextDate` и `Search`, заполнен `Token`. Тестовый пароль — `example123`.

Запустите сервер с отдельной базой. `TestTasks` удаляет из неё все задачи.

```bash
TODO_PASSWORD=example123 TODO_DBFILE=/tmp/todo-test.db TODO_PORT=17550 go run .
```

Во втором терминале запустите тесты.

```bash
TODO_DBFILE=/tmp/todo-test.db TODO_PORT=17550 go test -count=1 ./tests
```

## Docker

```bash
docker build -t todo-project .
mkdir -p data
docker run --rm -p 7540:7540 -v "$(pwd)/data:/data" -e TODO_DBFILE=/data/scheduler.db todo-project
```

Приложение доступно по адресу http://localhost:7540. База сохраняется в `data/scheduler.db` на компьютере.
