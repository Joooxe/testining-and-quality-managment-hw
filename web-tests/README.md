# Web-автотесты UI Testing Playground

Тесты открывают [UI Testing Playground](http://www.uitestingplayground.com/home) в headless Chromium через Playwright. Каждый случай получает отдельный контекст браузера и вкладку.

## Требования

- Go 1.25 или новее.
- Linux с системными библиотеками Chromium. Команда установки ниже включает эти зависимости и может запросить sudo.
- Allure Report 2 CLI в PATH и Java для сборки отчёта. [Установка Allure на Linux](https://allurereport.org/docs/v2/install-for-linux/)

## Установка и запуск

Из корня репозитория установите зависимости проекта и браузер:

```bash
cd web-tests
go mod download
go run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps --only-shell chromium
```

По умолчанию тесты обращаются к `https://www.uitestingplayground.com`. Для Shadow DOM нужен HTTPS с действительным сертификатом или localhost - генератор использует браузерный буфер обмена.

**НО ТАК КАК публичный стенд сейчас недоступен** (публичный адрес возвращает ошибку сертификата), запустите [официальный Playground](https://github.com/Inflectra/ui-test-automation-playground) в отдельном терминале с Node.js и npm:

```bash
git clone https://github.com/Inflectra/ui-test-automation-playground.git
cd ui-test-automation-playground
npm ci
node app.js
```

Для локального стенда в терминале с тестами выполните `export WEB_BASE_URL="http://localhost:3000"`.

Для каждого отчётного прогона создайте отдельный каталог результатов. Следующие команды выполняются из `web-tests`:

```bash
mkdir -p allure-results
ALLURE_RESULTS_DIR="$(mktemp -d "$PWD/allure-results/run-XXXXXX")"
export ALLURE_RESULTS_DIR
go test -count=1 -v ./...
```

## Отчёт Allure

После прогона в том же терминале соберите и откройте отчёт:

```bash
allure generate "$ALLURE_RESULTS_DIR" --clean --single-file -o allure-report
xdg-open allure-report/index.html
```

Ниже сводка прогона на локальном Playground. Прошли все четыре проверки. При падении проверки на открытой странице тест прикладывает к результату скриншот.

![Сводка Allure - четыре проверки прошли](allure-overview.png)

## Сценарии

| Задача | Действия | Ожидаемый результат |
| --- | --- | --- |
| Mouse Over | Навести курсор на "Click me". После замены ссылки в DOM нажать на неё дважды. | Счётчик меняется с 0 на 1 после первого клика и на 2 после второго. |
| Shadow DOM | Сгенерировать GUID внутри компонента, прочитать поле и нажать кнопку копирования. | Поле содержит непустое значение, текст в буфере обмена точно совпадает с ним. |
| Auto Wait | Выбрать "Input", снять "Editable", применить настройку и вызвать ввод текста. Выполнить сценарий отдельно для "Apply 3s" и "Apply 5s". | Сразу после применения настройки поле доступно только для чтения. Playwright дожидается восстановления редактирования, и в поле появляется заданный текст. |

Чтобы запустить только Mouse Over, выполните `go test -v -count=1 -run "^TestMouseOver$" .`. Для трёх последовательных прогонов всего набора используйте `go test -v -count=3 ./...`.

## Структура проекта

- `internal/pages/` - Page Object для каждой задачи. Здесь собраны локаторы и действия со страницами. Для Mouse Over локатор использует текст ссылки, который сохраняется после замены элемента.
- `GUIDGenerator` - Page Component внутри страницы Shadow DOM. Поиск кнопок и поля ограничен экземпляром генератора.
- `playground_test.go` - сценарии и проверки ожидаемых результатов.
- `fixtures_test.go` - запуск и закрытие браузера, создание контекстов и скриншоты при ошибках.
