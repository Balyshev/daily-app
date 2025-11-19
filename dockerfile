# Используем официальный образ Go
FROM golang:1.21-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./

# Скачиваем зависимости
RUN go mod download

# Копируем весь код
COPY . .

# Компилируем приложение
RUN go build -o diary-app .

# Финальный образ (меньше размер)
FROM alpine:latest

WORKDIR /app

# Копируем скомпилированное приложение из builder
COPY --from=builder /app/diary-app .
COPY --from=builder /app/templates ./templates

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./diary-app"]