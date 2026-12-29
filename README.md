# d-switcher

Аналог Punto Switcher для macOS: по глобальному хоткею берёт выделенный текст и
перепечатывает его в другой раскладке.

- `ghbdtn` → `привет`, `руддщ` → `hello`;
- смешанный текст конвертируется по секциям: русские слова переводятся в
  латиницу, латинские — в кириллицу, цифры и пунктуация остаются на месте и
  наследуют направление соседней секции;
- если ничего не выделено, ничего не происходит (буфер обмена остаётся прежним);
- если текст не изменился (например, выделены только цифры), приложение не
  трогается вообще.

Хоткей по умолчанию — `Ctrl+Option+\`, настраивается файлом конфигурации,
переменными окружения или флагом.

## Требования

- macOS;
- Go 1.21+ и clang (Xcode Command Line Tools) для сборки — код использует cgo и
  фреймворки `ApplicationServices`/`CoreGraphics`/`Carbon`, а приложение в строке
  меню — ещё и `Cocoa` (AppKit);
- внешних зависимостей нет.

## Сборка

```sh
make build          # -> bin/d-switcher и bin/d-switcher-menubar
make test           # юнит-тесты
make check          # go fmt + go vet + тесты
```

Установить в удобное место и запускать:

```sh
make build
sudo cp bin/d-switcher /usr/local/bin/d-switcher
sudo cp bin/d-switcher-menubar /usr/local/bin/d-switcher-menubar
```

Держите бинарник по постоянному пути: разрешение Accessibility привязано к
конкретному файлу, и после пересборки в другом месте его придётся выдать заново.
Разрешение выдаётся каждому бинарнику отдельно: `d-switcher` и
`d-switcher-menubar` — разные файлы.

## Разрешения macOS (обязательно)

Перехват клавиатуры и синтетические ⌘C/⌘V требуют разрешения. Без него
`d-switcher` завершится с ошибкой про event tap.

1. `make permission` (или Системные настройки → Конфиденциальность и
   безопасность → Универсальный доступ) и добавьте бинарник `d-switcher`.
2. Если macOS попросит «Мониторинг ввода» (Input Monitoring) — включите и его.
3. Проверьте: `d-switcher check` должен написать `accessibility: granted` и
   `all checks passed`.

Если после пересборки разрешение «слетело» — удалите старую запись в списке
Универсального доступа и добавьте бинарник заново.

## Использование

```sh
d-switcher            # запустить демон (то же, что d-switcher run)
d-switcher convert "ghbdtn"     # -> привет
echo "руддщ" | d-switcher convert   # -> hello
d-switcher check      # конфигурация, хоткей, разрешения, буфер обмена
d-switcher version
```

Флаги `run`:

| Флаг | Значение |
| --- | --- |
| `-config path` | путь к файлу конфигурации |
| `-hotkey combo` | комбинация, например `ctrl+alt+backslash` |
| `-no-restore-clipboard` | не возвращать прежнее содержимое буфера |
| `-log path` | писать лог в файл вместо stderr |
| `-quiet` | логировать только ошибки |

Демон работает на переднем плане, останавливается по `Ctrl+C` / `SIGTERM` и
пишет в лог, что произошло с каждым нажатием.

## Приложение в строке меню

Второй бинарник делает то же самое, но живёт иконкой в строке меню macOS — его
удобно запускать как обычное фоновое приложение, без терминала.

```sh
d-switcher-menubar                # запустить
d-switcher-menubar -log ~/Library/Logs/d-switcher.log
d-switcher-menubar -selftest      # проверить иконку и меню и выйти
```

Иконка — клавиатура (SF Symbol `keyboard`, на старых системах `⇄`). В меню:

| Пункт | Что делает |
| --- | --- |
| `d-switcher 0.1.0` | заголовок, неактивен |
| `Convert selection` | сконвертировать выделение (то же, что хоткей) |
| `Hotkey: ctrl+option+\` | текущая комбинация, неактивен |
| `Restore clipboard` | галочка: возвращать прежний буфер обмена |
| `Reload config` | перечитать файл конфигурации, при смене хоткея — перевесить tap |
| `Open config file` | открыть файл конфигурации в редакторе (создаст его при отсутствии) |
| `Quit d-switcher` | остановить демон |

Результат последней конвертации виден в подсказке (tooltip) иконки, иконка на
мгновение подсвечивается. Флаги те же, что у `run` (`-config`, `-hotkey`,
`-no-restore-clipboard`, `-log`), плюс `-selftest`.

`-selftest` — самопроверка без ручного клика: печатает `menu bar item visible`
и `menu callback delivered`, то есть появилась ли иконка и доходят ли действия
меню до кода. Возвращает код 1, если что-то не так.

Запускать одновременно `d-switcher run` и `d-switcher-menubar` нельзя: второй
процесс завершится с `another d-switcher instance is already running`. Это
защита от двух event tap'ов — нажатие проглатывает первый, и второй демон его
никогда не увидит.

### Автозапуск приложения в строке меню

`~/Library/LaunchAgents/dev.d-switcher-menubar.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>dev.d-switcher-menubar</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/local/bin/d-switcher-menubar</string>
		<string>-log</string>
		<string>/tmp/d-switcher.log</string>
	</array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
</dict>
</plist>
```

```sh
launchctl load ~/Library/LaunchAgents/dev.d-switcher-menubar.plist
```

Перед этим один раз запустите бинарник из терминала и выдайте ему Accessibility:
из launchd иконка и хоткей без разрешения не заработают.

### Автозапуск (launchd)

`~/Library/LaunchAgents/dev.d-switcher.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>dev.d-switcher</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/local/bin/d-switcher</string>
		<string>run</string>
		<string>-log</string>
		<string>/tmp/d-switcher.log</string>
	</array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
</dict>
</plist>
```

```sh
launchctl load ~/Library/LaunchAgents/dev.d-switcher.plist
```

## Конфигурация

Файл `$XDG_CONFIG_HOME/d-switcher/config` или `~/.config/d-switcher/config`
(формат `ключ = значение`, комментарии — `#` или `;`):

```ini
hotkey = ctrl+alt+backslash
restore_clipboard = true
```

Готовый пример — `config.example`. Неизвестный ключ считается ошибкой, чтобы
опечатка не осталась незамеченной.

Переменные окружения:

| Переменная | Значение |
| --- | --- |
| `D_SWITCHER_HOTKEY` | комбинация |
| `D_SWITCHER_RESTORE_CLIPBOARD` | `true`/`false` |
| `D_SWITCHER_CONFIG` | путь к файлу конфигурации |

Приоритет: встроенные значения → файл → окружение → флаги командной строки.

Обозначения в комбинации: модификаторы `ctrl` (`control`), `alt` (`option`),
`cmd` (`command`, `meta`), `shift`; клавиши — `a`…`z`, `0`…`9`, `backslash`,
`slash`, `semicolon`, `quote`, `comma`, `period`, `minus`, `equal`,
`leftbracket`, `rightbracket`, `backtick`, `space`, `tab`, `return`, `escape`,
`delete`, `plus`, `f1`…`f20`. Модификаторы сравниваются точно: `ctrl+alt+\` не
сработает на `cmd+ctrl+alt+\`.

## Как это работает

1. Event tap (`CGEventTapCreate`, сессионный уровень) ждёт нажатие и, если оно
   совпало с комбинацией, проглатывает его, чтобы приложение не получило
   `Ctrl+Option+\`. Auto repeat игнорируется, а если система отключила tap по
   таймауту, он включается снова.
2. Демон ждёт, пока пользователь отпустит модификаторы (иначе ⌘C уйдёт как
   `Ctrl+Option+⌘C`).
3. В буфер кладётся случайная метка, отправляется ⌘C и читается буфер: метка на
   месте — значит, ничего не выделено, конвертация отменяется.
4. Текст конвертируется по таблице клавиш QWERTY ↔ ЙЦУКЕН, кладётся в буфер,
   отправляется ⌘V, затем возвращается прежнее содержимое буфера.

## Разработка

```sh
make test       # go test ./...
make tapcheck   # живая проверка event tap (см. ниже)
make check      # fmt + vet + test
```

`make tapcheck` (или `DSW_TAPCHECK=1 go test -count=1 ./internal/hotkey/tapcheck/ ./internal/app/`)
синтезирует настоящие нажатия и проверяет, что tap видит комбинацию, не реагирует
на другие модификаторы и переезжает на другую комбинацию при перезагрузке
конфигурации. Тест печатает пару символов в активное приложение, поэтому по
умолчанию пропускается; без разрешения Accessibility — тоже.

Структура:

| Пакет | Назначение |
| --- | --- |
| `internal/layout` | таблица раскладок и конвертация |
| `internal/keycombo` | разбор комбинации в keycode + модификаторы |
| `internal/config` | файл конфигурации и переменные окружения |
| `internal/clipboard` | `pbpaste`/`pbcopy` |
| `internal/keyinput` | синтетические ⌘C/⌘V, состояние модификаторов |
| `internal/hotkey` | глобальный event tap |
| `internal/switcher` | сценарий конвертации выделения |
| `internal/app` | общая обвязка CLI и menubar: настройки, очередь конвертаций, жизненный цикл tap'а |
| `internal/menubar` | иконка в строке меню на AppKit (cgo + Objective-C) |
| `internal/instance` | блокировка второго экземпляра (`flock`) |
| `cmd/d-switcher-menubar` | приложение в строке меню |

## Ограничения

- Работает через ⌘C/⌘V, поэтому не поможет там, где эти сочетания заняты под
  другое или ⌘V вставляет не текст (некоторые терминалы, часть игр).
- В защищённых полях (пароли) и в приложениях, запрещающих синтетические
  нажатия, конвертация не сработает.
- Нет «автопереключения» по мере набора и исправления последнего слова — только
  конвертация выделения.
- Задержки (120 мс после ⌘C, 350 мс после ⌘V) подобраны под обычные приложения;
  очень медленное приложение может не успеть ответить.
- Сразу после запуска первое нажатие иногда теряется: система может на мгновение
  отключить только что созданный tap. Достаточно нажать ещё раз.
- Приложение в строке меню — не `.app`-бандл, а обычный бинарник с
  `NSApplicationActivationPolicyAccessory`: иконка есть, значка в Dock нет, но и
  своей иконки в Finder/Launchpad тоже. Для автозапуска используйте launchd.
