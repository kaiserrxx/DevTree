# DevTree

Веб-приложение на Go и PostgreSQL. После регистрации выберите Backend или Full Stack на Go или Python либо изучайте навыки самостоятельно. При смене цели отметки сохраняются.

## Запуск

1. Запустите PostgreSQL и создайте пустую базу `devtree`, если её ещё нет. Например, через pgAdmin или командой `createdb -U postgres devtree`.
2. В корне проекта установите параметры подключения. Для PowerShell:

```powershell
$env:PGHOST = "localhost"
$env:PGPORT = "5432"
$env:PGUSER = "postgres"
$env:PGDATABASE = "devtree"
$pgPassword = Read-Host "Пароль PostgreSQL" -AsSecureString
$env:PGPASSWORD = [System.Net.NetworkCredential]::new("", $pgPassword).Password
go mod download
go run .
```

Для macOS/Linux:

```bash
export PGHOST=localhost PGPORT=5432 PGUSER=postgres PGDATABASE=devtree
read -r -s -p 'Пароль PostgreSQL: ' PGPASSWORD
export PGPASSWORD
go mod download
go run .
```

Используйте версию Go из `go.mod` (1.27.4) или совместимую более новую. Значения пользователя, порта и базы замените своими. Пароль не записывайте в репозиторий. Приложение само создаёт таблицы и начальные навыки при первом запуске; сама база данных должна уже существовать. Пользователю PostgreSQL нужны права на создание таблиц в public.

- Дерево: http://localhost:8080/
- Маршрут и аналитика: http://localhost:8080/analytics

## Проверка

Тесты находятся в отдельном модуле [tests](tests/README.md). Из корня репозитория запустите быстрые проверки командой `go test -C tests -count=1 ./...`. Обычная команда `go test ./...` из корня пропускает вложенный модуль.

Полный прогон с временной PostgreSQL на Windows

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\tests\run_devtree_tests.ps1
```

[Таблица тест-кейсов и результаты](docs/test-cases.md)

## Устройство

- `main.go` подключается к PostgreSQL, применяет миграции и запускает сервер.
- `internal/app` содержит обработчики, работу с аккаунтами, расчёт маршрутов и аналитику. Сайт и интеграционные тесты используют один и тот же обработчик `NewHandler`.
- `migrations` и `lessons` содержат SQL и материалы уроков. Go встраивает их при сборке.
- `templates` и `static` читаются из корня проекта.
