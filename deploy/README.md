# Перенос проекта на VDS (Linux)

Проверено на коде проекта: сервер собирается под Linux без CGO
(драйвер SQLite `modernc.org/sqlite` написан на чистом Go), поэтому на сервере
не нужны ни компилятор, ни библиотеки SQLite.

Сборка, проверенная локально:

```powershell
cd backend
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags "-s -w" -o ..\deploy\sotrud-server ./cmd/server
```

Результат: ELF-бинарник ~9,4 МБ, запускается на любом x86_64 Linux.

## 1. Что положить на сервер

```
/opt/sotrud/
├── sotrud-server                  собранный бинарник (chmod +x)
├── database/
│   ├── init.sql                   из репозитория
│   └── lab1.db                    создаётся из init.sql
├── frontend/dist/                 из `npm run build` (можно собрать локально)
└── out/                           пустая папка под выгрузки
```

Фронтенд собирается **на своей машине** (`npm ci && npm run build`) и
заливается как обычные файлы: Node на сервере не нужен.

## 2. Подготовка сервера

```bash
sudo adduser --system --group --home /opt/sotrud sotrud
sudo mkdir -p /opt/sotrud/{database,out,frontend}
# скопировать файлы (scp / rsync), затем:
sudo apt install -y sqlite3
sudo -u sotrud sqlite3 /opt/sotrud/database/lab1.db < /opt/sotrud/database/init.sql
sudo chown -R sotrud:sotrud /opt/sotrud
sudo chmod +x /opt/sotrud/sotrud-server
```

SQLite пишет рядом с базой файлы `-wal` и `-shm`, поэтому **вся папка
`database/` должна быть доступна на запись** пользователю сервиса.

## 3. systemd

```bash
sudo cp deploy/sotrud.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now sotrud
sudo systemctl status sotrud --no-pager
curl -s http://127.0.0.1:8080/api/health
```

Ожидаемо: `{"status":"ok"}`. Логи: `journalctl -u sotrud -f`.

## 4. Nginx и HTTPS

```bash
sudo cp deploy/nginx.conf /etc/nginx/sites-available/sotrud
sudo ln -s /etc/nginx/sites-available/sotrud /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx

sudo apt install -y certbot python3-certbot-nginx
sudo certbot --nginx -d example.ru
```

Порт 8080 наружу не открывать: доступ только через nginx.
Файрвол: `sudo ufw allow 22,80,443/tcp`.

## 5. Проверка после переноса

1. `https://домен/`: страница входа.
2. Вход `admin` / пароль, который вы задали.
3. «Сотрудники»: список, поиск, фильтры.
4. «Экспорт» → «Сформировать четыре файла» → в `/opt/sotrud/out/` появились
   `data.json`, `data.csv`, `data.xml`, `data.yaml`.
5. Обновление страницы на `/employees` не даёт 404 (SPA-фолбэк).
6. `journalctl -u sotrud -n 20`: запросы в логе.

## 6. Что обязательно сделать перед публикацией

| Что | Почему |
|---|---|
| Сменить пароль `admin/admin` | он указан в README и лабораторной, любой войдёт |
| Заменить SHA-256 на bcrypt | сейчас пароль хранится без соли, подбор быстрый |
| Только HTTPS | Bearer-токен в открытом HTTP перехватывается |
| Ограничить частоту `/api/login` | иначе пароль можно перебирать |
| Бэкап `database/lab1.db` | SQLite хранит всё в одном файле, копируется на лету через `sqlite3 .backup` |
| Не держать `out/` публично | файлы выгрузки содержат персональные данные |

## 7. Известные ограничения

- Токены хранятся в памяти процесса: после `systemctl restart` всем нужно
  войти заново.
- Однопроцессная модель: SQLite не любит несколько писателей, поэтому
  запускать строго один экземпляр сервиса (без `--workers` и кластеров).
- Экспорт перезаписывает файлы в `out/`, истории выгрузок нет.
