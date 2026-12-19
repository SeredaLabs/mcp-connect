# Публікація MCP Connect Preview

Джерело версії — константа `Version` у `internal/core/store.go`. Змінюйте її, коли зміни готові до випуску. Злиття в `main` з новою версією запускає публікацію після проходження всіх шести нативних збірок і перевірок. Для pull request публікація вимкнена. Сайт отримує версію з публічних випусків GitHub. Вручну оновлювати номер у HTML або JavaScript не потрібно.

## Авторство і доступ

Увійдіть як SeredaLabs. [Створіть fine-grained token](https://github.com/settings/personal-access-tokens/new?name=mcp-connect-release&target_name=SeredaLabs&contents=write) лише для SeredaLabs/mcp-connect з правами Contents → Read and write. Збережіть його як секрет `SEREDALABS_RELEASE_TOKEN` у [середовищі release](https://github.com/SeredaLabs/mcp-connect/settings/environments). Дозвольте тільки гілку main. Оновіть секрет до закінчення строку його дії. Перевіряйте зміни workflow та scripts/release.py перед злиттям.

## Відновлення

- Якщо версія вже опублікована, автоматизація пропускає публікацію. Для зміни опублікованих файлів випустіть нову версію.
- Якщо збірка або доступ до GitHub дали збій, усуньте причину й повторіть невдалу задачу. Через сім днів запустіть [Build desktop packages](https://github.com/SeredaLabs/mcp-connect/actions/workflows/build.yml) для main заново, бо пакунки зберігаються сім днів.
- Для того самого коміту повторна спроба оновлює файли автоматично створеної чернетки. Стороння чернетка або тег іншого коміту зупиняють випуск. Перевірте їх вручну.
- Після публікації workflow завантажує 13 файлів без авторизації та порівнює їх зі збіркою. Якщо цей крок не пройшов, повторіть невдалу задачу з того самого запуску. Випуск збережеться.
