# email_signer

Secure E-Mail File Exchange in Go.

Репозиторий содержит два HTTP-сервиса:
- `sender`: подписывает файл ЭЦП, шифрует, отправляет вложением по SMTP
- `receiver`: получает письма по POP3, извлекает зашифрованный конверт, расшифровывает и проверяет ЭЦП

## Технологии
- Go
- `net/http` для HTTP API
- `net/smtp`, `net/textproto`, `net/mail`, `mime/multipart` для E-Mail
- `crypto/rsa`, `crypto/aes`, `crypto/cipher`, `crypto/sha256` для ЭЦП и шифрования

## Структура
- `cmd/sender` - запуск HTTP-сервиса отправителя
- `cmd/receiver` - запуск HTTP-сервиса корреспондента
- `cmd/keygen` - генерация RSA ключей
- `internal/domain` - модели и интерфейсы
- `internal/application` - use-cases отправки/приема
- `internal/infrastructure` - криптография и почтовые адаптеры
- `internal/interfaces/http` - HTTP handlers
- `docs` - документация и презентация

## Криптосхема
1. Отправитель читает исходный файл
2. Формирует ЭЦПне файла через RSA-PSS (SHA-256)
3. Шифрует файл через AES-256-GCM
4. Шифрует AES-ключ публичным ключом получателя через RSA-OAEP
5. Упаковывает все в JSON-конверт и отправляет как E-Mail вложение

На приемной стороне:
1. POP3 получает сырой E-Mail
2. MIME-парсер извлекает JSON-конверт из вложения
3. Расшифровывается AES-ключ приватным ключом получателя
4. Расшифровывается файл
5. Проверяется ЭЦП отправителя

## Быстрый старт

Для локального запуска нужен почтовый стенд с SMTP и POP3. Проще всего поднять Mailpit, т.к. у него SMTP по умолчанию на `1025`, POP3 можно включить отдельно

### 1. Установка зависимостей и тесты
```bash
go test ./...
```

### 2. Сгенерировать ключи
```bash
go run ./cmd/keygen -out keys -name sender
go run ./cmd/keygen -out keys -name receiver
```

### 3. Поднять локальный SMTP + POP3

#### Вариант 1: через Homebrew
```bash
brew install mailpit
mkdir -p .local/mailpit
cat > .local/mailpit/pop3-auth.txt <<'EOF'
user:pass
EOF

MP_POP3_AUTH_FILE=.local/mailpit/pop3-auth.txt \
mailpit --smtp 127.0.0.1:1025 --pop3 127.0.0.1:1110
```

Web UI Mailpit будет доступен на http://127.0.0.1:8025.

#### Вариант 2: через Docker
```bash
mkdir -p .local/mailpit
cat > .local/mailpit/pop3-auth.txt <<'EOF'
user:pass
EOF

docker run --rm -it \
  -p 1025:1025 \
  -p 1110:1110 \
  -p 8025:8025 \
  -v "$(pwd)/.local/mailpit/pop3-auth.txt:/data/pop3-auth.txt:ro" \
  axllent/mailpit \
  --smtp 0.0.0.0:1025 \
  --pop3 0.0.0.0:1110 \
  --pop3-auth-file /data/pop3-auth.txt
```

### 4. Запустить сервис отправителя
```bash
export SMTP_HOST=127.0.0.1
export SMTP_PORT=1025
export SMTP_FROM=sender@example.com
export SENDER_HTTP_ADDR=:8081
go run ./cmd/sender
```

### 5. Запустить сервис получателя
```bash
export POP3_HOST=127.0.0.1
export POP3_PORT=1110
export POP3_USER=user
export POP3_PASS=pass
export POP3_TLS=false
export RECEIVER_HTTP_ADDR=:8082
go run ./cmd/receiver
```

### 6. Отправка файла
```bash
curl -X POST http://127.0.0.1:8081/send \
  -H 'Content-Type: application/json' \
  -d '{
    "file_path":"./testdata/message.txt",
    "signer_private_key_path":"./keys/sender_private.pem",
    "recipient_public_key_path":"./keys/receiver_public.pem",
    "to":"receiver@example.com",
    "subject":"Secure file"
  }'
```

### 7. Прием, расшифровка, проверка ЭЦП
```bash
curl -X POST http://127.0.0.1:8082/receive \
  -H 'Content-Type: application/json' \
  -d '{
    "recipient_private_key_path":"./keys/receiver_private.pem",
    "output_dir":"./output",
    "limit":10,
    "delete_from_server":false
  }'
```

## HTTP API

### Sender
- `POST /send`
- `GET /health`

### Receiver
- `POST /receive`
- `GET /health`