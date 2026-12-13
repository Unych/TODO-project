# Планировщик задач

Веб-приложение на Go для ведения списка задач. Задачи можно добавлять, искать, редактировать, отмечать выполненными и удалять. Данные хранятся в SQLite.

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

Чтобы запустить сервер на http://localhost:8080 с паролем и отдельной базой, выполните команду ниже.

```bash
TODO_PORT=8080 TODO_DBFILE=/tmp/scheduler.db TODO_PASSWORD=example-password go run .
```

## Тесты

В `tests/settings.go` уже заданы `FullNextDate = true`, `Search = true` и пустой `Token`. Порт и путь к базе задаются в командах ниже.

`TestTasks` удаляет все задачи из базы. Запустите сервер с отдельной тестовой базой в первом терминале.

```bash
TODO_PASSWORD= TODO_DBFILE=/tmp/todo-test.db TODO_PORT=17550 go run .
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
