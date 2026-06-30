# Микроблок на Go

### Важное

- `localhost:50051` - grpc
- `http://localhost:8080/swagger-ui/` - swagger
- `http://localhost:8080/swagger-ui/swagger.json` - swagger.json

### Скрипты

Генерация кода сервера bp `.proto` файла

`./tools/proto-gen.sh`


### Docker

Собрать образ
`docker build -t blog-go .`

Запустить кнтейнер
`docker run --rm -p 8080:8080 -p 50051:50051 blog-go`

Запустить docker-compose
`docker compose up`


### Схема данных

- main.go
- transport layer (grpc, grpc-gateway)
- handler
- services (хранилище данных PostgreSql + Redis)
- models