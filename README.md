# Read MCP for 1C

`read-mcp` — самостоятельный Go MCP-сервер для чтения данных и отчётов 1С.
Клиент запускает его по stdio; сервер обращается к HTTP-расширению `AIDataRead`.
Решение не меняет данные 1С и не включает OData, COM, произвольный BSL,
профили подключений или MCP по HTTP.

Read MCP заменяет [Live MCP](https://github.com/vlikhobabin/live-mcp-public).
Первый выпуск основан на Go-версии Live MCP `v0.4.0`, но опубликован как
самостоятельный продукт. Смена MCP-клиента не требует переустановки уже
подключённого совместимого `AIDataRead 0.4.0`.

## Скачать и проверить

В [релизе Read MCP v0.4.1](https://github.com/vlikhobabin/read-mcp-public/releases/tag/v0.4.1):

| Файл | Назначение |
|---|---|
| `read-mcp-for-1c-linux-amd64` | MCP-сервер для Linux x64 |
| `read-mcp-for-1c-windows-amd64.exe` | MCP-сервер для Windows x64 |
| `AIDataRead.cfe` | Расширение 1С 0.4.0, режим `TaxiEnableVersion8_2` |
| `SHA256SUMS` | Контрольные суммы обоих бинарников и CFE |

Скачайте нужный бинарник, `SHA256SUMS` и, если расширение ещё не установлено,
`AIDataRead.cfe`. До запуска или установки сверьте SHA-256 каждого скачанного
файла со строкой для его точного имени в `SHA256SUMS`. Например, на Linux
в каталоге с файлами:

```bash
sha256sum -- read-mcp-for-1c-linux-amd64  # при необходимости также AIDataRead.cfe
# Сравните напечатанные хеши со строками тех же файлов в SHA256SUMS.
# Только после совпадения:
chmod +x read-mcp-for-1c-linux-amd64
```

На Windows для сверки можно использовать `Get-FileHash -Algorithm SHA256`.
Контрольная сумма подтверждает целостность скачивания, а не заменяет проверку
источника. Локальный бинарник запускает MCP-клиент, а не веб-сервер.

## Сборка

Нужен Go 1.25 или новее. Python и 1С для сборки бинарников не нужны.
Для локальной сборки и файлов из релиза используйте разные каталоги,
чтобы контрольная сумма относилась к тому файлу, который вы запускаете.

```bash
mkdir -p dist
cd go
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
  -o ../dist/read-mcp-for-1c-linux-amd64 ./cmd/read-mcp-for-1c
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
  -o ../dist/read-mcp-for-1c-windows-amd64.exe ./cmd/read-mcp-for-1c
```

Кросс-сборка не подтверждает запуск на Windows. Лицензия проекта — [MIT](LICENSE);
лицензии Go-зависимостей — в [THIRD-PARTY-NOTICES.txt](go/THIRD-PARTY-NOTICES.txt).

## Подключение `AIDataRead`

- Для чтения, СКД и встроенных отчётов используйте совместимую публикацию
  `AIDataRead 0.4.0`; путь сервиса — `/hs/ai-data-read`. Исходники расширения
  находятся в [`extensions/http-read/src/`](extensions/http-read/src/).
  Имя расширения и формат `AIDataRead.cfe` не менялись.
- Перед установкой проверьте SHA-256 конкретного CFE по доверенному
  манифесту. У файла и целевой конфигурации должен совпадать
  `InterfaceCompatibilityMode`. Не меняйте режим основной конфигурации ради
  установки; при несовпадении нужен отдельно собранный CFE под нужный режим.
  Сначала проверьте расширение и применимость на изолированной копии ИБ
  (`CheckConfig`, `CheckCanApplyConfigurationExtensions`).
- Публикуйте только HTTP-сервис `AIR_DataRead` с корнем `ai-data-read` и
  используйте HTTPS. Роль `AIR_HTTPRead` даёт доступ к HTTP-методам, но
  не права на бизнес-данные: права 1С и RLS настраиваются отдельно.
  Порядок сборки и применения CFE описан в [руководстве оператора](docs/AIDATAREAD-SETUP.md),
  HTTP-контракт — в [документации расширения](extensions/http-read/docs/standalone/README.md).

## Настройки MCP-клиента

Клиент запускает бинарник по абсолютному пути, без аргументов. Пример для Linux:

```json
{
  "mcpServers": {
    "read-mcp": {
      "command": "/absolute/path/read-mcp-for-1c-linux-amd64",
      "args": [],
      "env": {
        "READ_MCP_FOR_1C_HTTP_SERVICE_BASE_URL": "https://1c.example/base/hs/ai-data-read",
        "READ_MCP_FOR_1C_HTTP_SERVICE_USERNAME": "read_user"
      }
    }
  }
}
```

На Windows укажите абсолютный путь к `.exe`. `READ_MCP_FOR_1C_HTTP_SERVICE_PASSWORD`
обязателен: передавайте его в окружение процесса из хранилища секретов, не
в общем JSON. [.env.example](.env.example) — только справка; `.env` не
загружается автоматически. Переменные старого Live MCP не поддерживаются.

| Переменная | Значение |
|---|---|
| `READ_MCP_FOR_1C_HTTP_SERVICE_BASE_URL` | Обязательная: полный корень сервиса без завершающего `/` |
| `READ_MCP_FOR_1C_HTTP_SERVICE_USERNAME` | Обязательная: пользователь 1С для HTTP Basic |
| `READ_MCP_FOR_1C_HTTP_SERVICE_PASSWORD` | Обязательная: пароль HTTP Basic |
| `READ_MCP_FOR_1C_VERIFY_TLS` | По умолчанию `true`; не отключайте вне локальной диагностики |
| `READ_MCP_FOR_1C_HTTP_TIMEOUT_SECONDS` | По умолчанию `60`; отмена ожидания не гарантирует остановку операции на сервере 1С |
| `READ_MCP_FOR_1C_CACHE_ROOT` | Абсолютный путь; по умолчанию `~/.cache/read-mcp-for-1c`. XLSX сохраняются в `dcs-artifacts/`; файл не перезаписывается |

## Проверка после подключения

MCP `initialize` возвращает имя сервера `read-mcp`. Проверьте `ping_service`
и `get_service_info`: доступность публикации сама по себе не подтверждает, что
она ведёт к нужной ИБ. Девять инструментов:

- `ping_service`, `get_service_info`;
- `validate_1c_query`, `execute_1c_query`;
- `execute_dcs_schema`, `render_dcs_schema`;
- `list_builtin_reports`, `describe_builtin_report`, `run_builtin_report`.

Вызовите `execute_1c_query` с `{"query_text":"ВЫБРАТЬ РАЗРЕШЕННЫЕ 1 КАК Проверка"}`:
ожидается `success:true` и одна строка со значением `Проверка=1`. Для отчёта
сначала получите список и описание, затем передайте обязательный вариант и
параметры. Публичная политика допуска ограничена проверенными штатными отчётами
Demo `1.0.41.3`; профиль БИТ.Финанс и ОСВ в комплект не входят. Наличие инструмента
не означает, что отчёт доступен на конкретной публикации. Результат с `localPath`
указывает на XLSX на машине MCP-процесса. Параметры, отклики и примеры — в
[справочнике HTTP](extensions/http-read/docs/standalone/HTTP-REFERENCE.md).

### Большие результаты

Для успешного HTTP-ответа Read MCP сверяет режим и основную выдачу с
вызванным маршрутом. Если ожидаемая форма ответа отсутствует, клиент
получает `error_kind: "upstream_invalid_response"`. Пустой массив строк
или ячеек допустим в правильной форме ответа.

Read MCP принимает HTTP-ответы до 6 МиБ (6 291 456 байт) включительно после
распаковки gzip. Это максимальный размер ответа СКД и встроенного отчёта
в AIDataRead 0.4.0. Для запросов 1С действует меньший предел сервиса в 4 МиБ.
Клиент проверяет объём всех ответов, включая ошибки и потоки без
`Content-Length`. При первом лишнем байте он прекращает чтение и возвращает
`error_kind: "upstream_response_too_large"`, HTTP-статус и предел в
`details.limit_bytes`. Частичные данные не выдаются, XLSX не сохраняется,
повторного HTTP-запроса нет.

Read MCP передаёт результат по stdio в двух видах — структурированные данные
и тот же JSON текстом. Из-за экранирования сообщение MCP может превысить
стандартный предел Go MCP SDK в 16 МиБ, даже если ответ 1С уложился в
`maxResponseBytes`. Сервер оставляет 1 КиБ на служебные поля и идентификатор
запроса. Если обе копии вместе не помещаются, клиент получает
`ok: false` и `error_kind: "result_too_large"`. В том же сеансе повторите
вызов с меньшими `limits.maxRows` или `limits.maxCells`. Для запроса 1С
число колонок можно сократить в самом `ВЫБРАТЬ`. Если результат запроса шире
`limits.maxColumns`, сервис вернёт `columns_limit_exceeded`. Для коллекции
СКД и табличного документа меньший `limits.maxColumns` сокращает выдачу колонок.
Запрошенный XLSX формируется из полного документа и к этому моменту уже
может быть сохранён в `dcs-artifacts/`. Диагностика не содержит `localPath`.
Перед повторным вызовом проверьте каталог и уберите `xlsx` из
`output.artifacts`, если файл уже получен.
