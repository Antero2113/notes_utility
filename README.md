# notes_utility
Go утилита с 3 режимами работы (сервер, клиент, автономный) для управления заметками

## Требования

* Go 1.22+
* protoc

---

## Установка плагинов

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

---

## Генерация protobuf

```bash
protoc \
  --go_out=. \
  --go_opt=paths=source_relative \
  --go-grpc_out=. \
  --go-grpc_opt=paths=source_relative \
  proto/notes.proto
```

---

## Установка зависимостей

```bash
go mod tidy
```

---

## Запуск сервера

```bash
go run cmd/notes/main.go --mode server
```

---

## Работа через клиент (gRPC)

### Добавить заметку

```bash
go run cmd/notes/main.go add "купить молоко"
```

### Список заметок

```bash
go run cmd/notes/main.go list
```

---

## Локальный режим (JSON)

### Добавить заметку

```bash
go run cmd/notes/main.go --mode local add "локальная заметка"
```

### Список заметок

```bash
go run cmd/notes/main.go --mode local list
```

---

## Параметры

### Адрес сервера

```bash
--addr :50051
```

### Путь к базе данных

```bash
--db notes.db
```

Пример:

```bash
go run cmd/notes/main.go --mode server --addr :9000 --db data.db
```
