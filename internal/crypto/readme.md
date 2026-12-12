# Генерация ключей

## Создать ключи, выполнив команды от корня проекта:
```shell
openssl genrsa -out private/crypto/private.pem 2048 \
&& openssl rsa -in private/crypto/private.pem -pubout -out private/crypto/public.pem
```

Папка `private` добавлена в `.gitignore`.

## Запуск приложения для отладки

Сервер:
```shell
go run ./cmd/server/main.go -crypto-key "private/crypto/private.pem"
``` 

Агент:
```shell
go run ./cmd/agent/main.go -crypto-key "private/crypto/public.pem"
```