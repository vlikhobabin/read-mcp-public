# AIDataRead: сборка, применимость и публикация

`AIDataRead` входит в поставку Read MCP. Проверяйте SHA-256 конкретного
`AIDataRead.cfe` перед загрузкой; версия в `get_service_info` не удостоверяет
бинарный файл. `extensions/http-read/src/` содержит базовые Designer XML/BSL.
Профиль БИТ.Финанс и ОСВ в этот комплект не входят.

### Сборка CFE из исходников

Схема сборки: новая пустая файловая ИБ →
`LoadConfigFromFiles` → `CheckConfig` → чтение отчёта проверки → только после
этого `DumpCfg`. Сборка не требует применения к рабочей базе. Не используйте
`/S`, существующие или серверные базы. Пароль в командную строку не
передавайте. Команды выполняются из корня checkout; пути ниже — ваши, в
репозитории их нет.

Подготовка, import и check (один shell):

```bash
V8=/path/to/1cv8
IB=/path/to/new-empty-file-infobase
SRC="$PWD/extensions/http-read/src"
OUT="$PWD/dist/rebuilt/AIDataRead.cfe"
LOGS=$(mktemp -d "${TMPDIR:-/tmp}/aidataread-cfe.XXXXXX") || {
  echo "STOP: cannot create private log dir under ${TMPDIR:-/tmp}" >&2
  exit 1
}
printf 'private logs: %s\n' "$LOGS"

# Используйте отдельный OUT: не удаляйте и не перезаписывайте готовый CFE.
[ ! -L dist ] || { echo "STOP: dist is a symlink; use a real directory" >&2; exit 1; }
[ ! -L "$(dirname "$OUT")" ] || { echo "STOP: output directory is a symlink" >&2; exit 1; }
[ ! -e "$IB" ] && [ ! -L "$IB" ] || { echo "STOP: IB path must be new: $IB" >&2; exit 1; }
[ ! -e "$OUT" ] && [ ! -L "$OUT" ] || { echo "STOP: refusing stale OUT: $OUT" >&2; exit 1; }
mkdir -p "$(dirname "$OUT")" || { echo "STOP: cannot create output dir" >&2; exit 1; }

"$V8" CREATEINFOBASE "File=\"$IB\";"
rc=$?; [ "$rc" -eq 0 ] || { echo "STOP: CREATEINFOBASE rc=$rc" >&2; exit 1; }

"$V8" DESIGNER /F "$IB" /LoadConfigFromFiles "$SRC" \
  -Extension AIDataRead /Out "$LOGS/import.log"
rc=$?; [ "$rc" -eq 0 ] || { echo "STOP: import rc=$rc; read $LOGS/import.log" >&2; exit 1; }

"$V8" DESIGNER /F "$IB" /CheckConfig \
  -ConfigLogIntegrity -IncorrectReferences -Server -HandlersExistence \
  -Extension AIDataRead /Out "$LOGS/check.log"
rc=$?; [ "$rc" -eq 0 ] || { echo "STOP: check rc=$rc; read $LOGS/check.log" >&2; exit 1; }
[ -s "$LOGS/check.log" ] || { echo "STOP: check.log is missing or empty; no explicit success" >&2; exit 1; }
grep -q 'Ошибок не обнаружено' "$LOGS/check.log" || {
  echo "STOP: check.log has no explicit success marker 'Ошибок не обнаружено'; read it" >&2
  exit 1
}
```

Прочитайте `import.log` и `check.log`: `rc=0` и непустой лог сами по себе не
являются явным успехом. На проверенной русской платформе успешный
`CheckConfig` пишет `Ошибок не обнаружено`; это и есть обязательный маркер.
Если его нет, dump запрещён; любая ошибка или непонятная диагностика — STOP.
На проверенной платформе `LoadConfigFromFiles` создал расширение `AIDataRead`
сам; если ваша платформа требует именованное расширение, создайте
`AIDataRead` в этой же временной ИБ и повторите загрузку. `UpdateDBCfg`,
публикация и native-запуск в сборку не входят.

Dump — отдельный шаг, только после успешных CREATE/Load/Check, чтения
`check.log` и подтверждения явного успеха (в том же shell):

```bash
[ -s "$LOGS/check.log" ] && grep -q 'Ошибок не обнаружено' "$LOGS/check.log" || {
  echo "STOP: no fresh check.log with explicit success; run CheckConfig first" >&2
  exit 1
}
[ ! -e "$OUT" ] && [ ! -L "$OUT" ] || { echo "STOP: refusing stale OUT: $OUT" >&2; exit 1; }
"$V8" DESIGNER /F "$IB" /DumpCfg "$OUT" -Extension AIDataRead /Out "$LOGS/dump.log"
rc=$?; [ "$rc" -eq 0 ] || { echo "STOP: DumpCfg rc=$rc; read $LOGS/dump.log" >&2; exit 1; }
[ -f "$OUT" ] && [ -s "$OUT" ] && [ ! -L "$OUT" ] || { echo "STOP: bad output: $OUT" >&2; exit 1; }
sha256sum "$OUT"
```

Успешный dump — только свежий непустой обычный файл, созданный этим запуском.
Если файл уже был или является symlink, блок останавливается до `DumpCfg`.
Логи остаются в `$LOGS`; не публикуйте их.

### Применимость и установка

`Configuration/Properties/InterfaceCompatibilityMode` («Режим совместимости
интерфейса») — контролируемое свойство: платформа сравнивает его у
расширения и у расширяемой конфигурации. До загрузки CFE сверьте значение у
**точного целевого экземпляра** (или доказанной копии именно его, не у
случайной сборочной ИБ) и у **самого поставляемого CFE**. В локально
подготовленном комплекте из корня checkout используйте `dist/AIDataRead.cfe`
и `dist/SHA256SUMS`. Для скачанного релиза укажите `AIDataRead.cfe` и `SHA256SUMS`
из того же комплекта. Используйте один абсолютный путь к CFE для проверки
SHA-256, для `ibcmd --file` и для выбора в Конфигураторе:

```bash
CFE="$PWD/dist/AIDataRead.cfe"
SUMS="$PWD/dist/SHA256SUMS"
CFE_XML=/absolute/path/to/new-empty-cfe-xml
[ -f "$CFE" ] && [ -r "$SUMS" ] || { echo "STOP: CFE or checksum file missing" >&2; exit 1; }
expected=$(awk '$2=="AIDataRead.cfe" || $2=="*AIDataRead.cfe" {print $1}' "$SUMS")
actual=$(sha256sum "$CFE") || exit 1
[ -n "$expected" ] && [ "${actual%% *}" = "$expected" ] || {
  echo "STOP: SHA-256 mismatch for $CFE" >&2; exit 1;
}
mkdir "$CFE_XML" || { echo "STOP: output dir must be new" >&2; exit 1; }
ibcmd config export --file="$CFE" "$CFE_XML" || {
  echo "STOP: CFE export failed" >&2; exit 1;
}
value=$(sed -n \
  's:.*<InterfaceCompatibilityMode>\([^<]*\)</InterfaceCompatibilityMode>.*:\1:p' \
  "$CFE_XML/Configuration.xml")
[ -n "$value" ] || { echo "STOP: InterfaceCompatibilityMode is empty" >&2; exit 1; }
printf '%s\n' "$value"
```

Несовпадение SHA-256, ошибка `ibcmd`, отсутствие `Configuration.xml` или
пустое значение — STOP. Если файл копировали или перемещали (в том числе на
другую машину), повторите `sha256sum` для **того экземпляра**, который будете
загружать, и сверьте с той же строкой `AIDataRead.cfe`; в Конфигураторе
выбирайте тот же путь. XML из
`extensions/http-read/src/` (даже если значение там совпадает) и выгрузка из
уже установленного экземпляра не подходят: это другие снимки.

Значение основной конфигурации смотрите в Конфигураторе той же ИБ: в
свойствах корня конфигурации (редактируемая) и отдельно в «Конфигурация →
Открыть конфигурацию базы данных» (применённая). Выборочная выгрузка основной
конфигурации (`ibcmd config export objects`) — это редактируемая
конфигурация, а не обязательно применённая; снимок применённой получайте
отдельно. При отсутствии нужного снимка, необъяснимой разнице между
редактируемой и применённой конфигурациями или несовпадении значений — STOP:
не загружайте CFE, не меняйте режим основной конфигурации и не обходите
контроль; нужен CFE, собранный под этот режим.

1. В **отдельной тестовой копии** целевой ИБ загрузите файл по пути `$CFE`
   (тот же, что проверен выше; «Расширения конфигурации» → «Загрузить из
   файла»).
2. В этой же копии выполните `CheckConfig -Extension AIDataRead` с
   `/Out <лог>` (как в блоке сборки): он проверяет только загруженное
   расширение. Успех — `rc=0` и явный `Ошибок не обнаружено` в непустом
   логе. Ошибка, пустой или неясный лог — STOP до применения.
3. В той же копии выполните
   `CheckCanApplyConfigurationExtensions -Extension AIDataRead` с
   `/DumpResult <путь>`: это отдельная проверка применимости к этой копии.
   Успех — успешное завершение и `0` в файле `<путь>`, без сообщения о
   несовместимости. Ошибка или неясный результат — STOP до применения.
   `CheckCanApplyConfigurationExtensions` не является условием `DumpCfg`.
4. Применение и публикация — только при отдельном допуске и отсутствии чужих
   pending-изменений; иначе STOP. Для согласованного применения в тестовой
   копии — `UpdateDBCfg` (или «Обновить конфигурацию»); проверка применимости
   его не запускает. Флаги обхода проверок не используйте.
5. После применения и публикации подтвердите, что URL ведёт именно к этой
   ИБ, и проверьте уже опубликованный маршрут: `GET /ping/` → 200,
   `GET /info/` → 200; через `read-mcp` `get_service_info` → `ai-data-read`
    `0.5.0` для текущих исходников, `capabilities.writes=false`; `execute_1c_query` с
   `{"query_text":"ВЫБРАТЬ РАЗРЕШЕННЫЕ 1 КАК Проверка"}` → `success:true`,
   `result.rowCount:1`, `result.rows[0].Проверка == 1` (`Проверка=1`).
    `platformVersion` должен совпасть с проверенной версией целевой платформы.

HTTP с этим запросом подтверждает работающий read-маршрут для
авторизованного пользователя, а не SHA-256 CFE, не применимость и не права
на бизнес-данные.

`Language.Русский` — заимствованный объект, сопоставляемый с базовой
конфигурацией по точному имени `Русский`; одного кода `ru` недостаточно.
Если готовый CFE имеет `TaxiEnableVersion8_2`, а Demo `1.0.41.3` — режим
`Taxi`, скопируйте `extensions/http-read/src/` в отдельный каталог и замените
только `InterfaceCompatibilityMode` в `Configuration.xml` копии на `Taxi`.
Соберите отдельный CFE по инструкции выше (укажите копию в `SRC` и новое
имя в `OUT`), затем проверьте применимость на копии Demo. Не меняйте режим основной конфигурации ради
установки готового CFE. Совместимость с произвольной конфигурацией не заявлена.

### Публикация и права

Публикуйте только `AIR_DataRead` отдельной тестовой публикацией; существующие
публикации и чужие сервисы не меняйте. Используйте HTTPS и Basic
аутентификацию. Эквивалент в `default.vrd`:

```xml
<httpServices publishByDefault="false" publishExtensionsByDefault="false">
  <service name="AIR_DataRead" rootUrl="ai-data-read" enable="true" reuseSessions="dontuse"/>
</httpServices>
```

Базовый путь — `<публикация>/hs/ai-data-read/`; все маршруты с `/` на конце.
Свойства сервиса: `RootURL=ai-data-read`, `ReuseSessions=DontUse`,
`SessionMaxAge=20`.

Роль `AIR_HTTPRead` даёт только `Use` на одиннадцать методов, но не права на данные
и не RLS. Права на данные назначаются отдельно штатными средствами 1С. Без
`Use` платформа отвечает `403` текстом, не JSON-конвертом. `requested_user` —
только диагностический hint; фактический пользователь — `effectiveUser`,
impersonation нет. `ВЫБРАТЬ РАЗРЕШЕННЫЕ` может вернуть пустые/усечённые
строки при недостаточных правах; «нет данных» и «нет прав» различаются по
правам пользователя.

Перед обновлением рабочей базы сохраните текущий CFE, настройки публикации и
роли для отката. Если предыдущего CFE не было, не «восстанавливайте» его, а
отключите/удалите только введённое расширение и маршрут `ai-data-read`.

### Проверка истории объектов

Если публикация фильтрует адреса, для истории нужны два дополнительных
POST-маршрута под тем же корнем сервиса и с той же аутентификацией.
Используйте `/v1/history/list/` и `/v1/history/compare/`.
Сверьте `get_service_info` и проверьте доступность обычного запроса.
В конфигурации без совместимой БСП ожидается `capabilities.objectHistory=false`.
При наличии БСП на согласованной тестовой копии сравните известное изменение
выбранного реквизита в двух сохранённых версиях. Права на команду просмотра
истории могут не давать права чтения хранилища. Не расширяйте права ради проверки.
