FROM golang:1.25-alpine

WORKDIR /app

# Устанавливаем только postgres-client для проверки соединения (опционально)
RUN apk add --no-cache postgresql-client

# Копируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

EXPOSE 8200

# Запускаем приложение
CMD ["go", "run", "main.go"]