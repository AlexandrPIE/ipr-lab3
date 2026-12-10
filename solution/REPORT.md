# Лабораторная работа 3: Docker Compose

**ФИО:** Пимкин Александр Вячеславович

**Группа:** M80-105БВ-26

## 1. Цель работы

Запустить приложение из ЛР2 в двух экземплярах за балансировщиком Nginx. Оба экземпляра пишут счётчик в один и тот же файл на хосте.

## 2. Структура проекта

```text
app/                  # приложение из ЛР2 (Python, Flask)
├── main.py           # код сервиса
├── requirements.txt  # библиотеки с точными версиями
├── Dockerfile        # сборка образа в два этапа
└── .dockerignore     # что не попадает в образ
data/                 # общая папка, здесь лежит counter.txt
docker-compose.yaml   # две реплики и балансировщик
nginx.conf            # настройки балансировки
.env.example          # пример настроек с пустыми значениями
.gitignore            # что не попадает в репозиторий
REPORT.md             # отчёт
```

Эндпоинты: `/hit` увеличивает счётчик, `/count` только показывает его, `/health` нужен для healthcheck.

## 3. Ключевые решения

- **Изменения в приложении.** Добавлены переменная `SERVICE_NAME`, которая выводится в ответе, и эндпоинт `/health`.
- **Переменные окружения.** Передаются через `env_file`. У каждой реплики свой файл (`backend-1.env` и `backend-2.env`), потому что `SERVICE_NAME` у них разный. Эти файлы указаны в `.gitignore`, в репозитории есть только `.env.example`.
- **Порядок запуска.** У реплик настроен `healthcheck`, а у Nginx — `depends_on` с условием `service_healthy`. Поэтому балансировщик стартует только после успешной проверки обеих реплик.
- **Порты.** Порт на хосте открыт только у Nginx (`80:80`). К репликам он обращается по внутренней сети Docker, по именам `backend-1` и `backend-2`.
- **Общие данные.** Папка `./data` подключена к обеим репликам как `/data`, поэтому файл счётчика виден и в контейнерах, и на хосте.

## 4. Инструкция по запуску

Создать файлы с настройками:

```bash
cp .env.example backend-1.env
cp .env.example backend-2.env
```

Заполнить их (в `backend-2.env` указать `SERVICE_NAME=backend-2`):

```text
SERVICE_NAME=backend-1
PORT=8080
DATA_FILE=/data/counter.txt
```

Запуск:

```bash
docker compose up -d --build
```

Проверка:

```bash
docker ps
curl http://localhost/hit
curl http://localhost:8080/hit
cat data/counter.txt
```

Остановка:

```bash
docker compose down
```

## 5. Лог прогона

Образы уже собраны, файла счётчика перед запуском нет.

### Запуск

```text
$ docker compose up -d
 Network solution_default Creating 
 Network solution_default Created 
 Container solution-backend-2-1 Creating 
 Container solution-backend-1-1 Creating 
 Container solution-backend-1-1 Created 
 Container solution-backend-2-1 Created 
 Container solution-loadbalancer-1 Creating 
 Container solution-loadbalancer-1 Created 
 Container solution-backend-1-1 Starting 
 Container solution-backend-2-1 Starting 
 Container solution-backend-1-1 Started 
 Container solution-backend-2-1 Started 
 Container solution-backend-2-1 Waiting 
 Container solution-backend-1-1 Waiting 
 Container solution-backend-2-1 Healthy 
 Container solution-backend-1-1 Healthy 
 Container solution-loadbalancer-1 Starting 
 Container solution-loadbalancer-1 Started 
```

Балансировщик запустился после того, как обе реплики стали `Healthy`.

### Балансировка

```text
$ docker ps
CONTAINER ID   IMAGE                COMMAND                  CREATED         STATUS                   PORTS                                 NAMES
9b29dbf398db   nginx:alpine         "/docker-entrypoint.…"   2 seconds ago   Up Less than a second    0.0.0.0:80->80/tcp, [::]:80->80/tcp   solution-loadbalancer-1
cd478f8ee18a   solution-backend-2   "python main.py"         3 seconds ago   Up 2 seconds (healthy)   8080/tcp                              solution-backend-2-1
55fbb93f69eb   solution-backend-1   "python main.py"         3 seconds ago   Up 2 seconds (healthy)   8080/tcp                              solution-backend-1-1

$ curl -s http://localhost/hit
{"container":"55fbb93f69eb","count":1,"file":"/data/counter.txt","service":"backend-1"}

$ curl -s http://localhost/hit
{"container":"cd478f8ee18a","count":2,"file":"/data/counter.txt","service":"backend-2"}

$ curl -s http://localhost/hit
{"container":"55fbb93f69eb","count":3,"file":"/data/counter.txt","service":"backend-1"}

$ curl -s http://localhost/hit
{"container":"cd478f8ee18a","count":4,"file":"/data/counter.txt","service":"backend-2"}
```

Реплики отвечают по очереди.

### Наружу открыт только балансировщик

```text
$ curl -sS http://localhost:8080/hit
curl: (7) Failed to connect to localhost port 8080 after 0 ms: Couldn't connect to server
```

Напрямую к репликам с хоста через `localhost` не подключиться.

### Общий каталог

```text
$ curl -s http://localhost/count
{"container":"55fbb93f69eb","count":4,"file":"/data/counter.txt","service":"backend-1"}

$ cat data/counter.txt; echo
4

$ docker compose exec backend-1 cat /data/counter.txt; echo
4

$ docker compose exec backend-2 cat /data/counter.txt; echo
4
```

На хосте и в обеих репликах одно и то же значение, оно выросло от запросов обеих реплик.

## 6. Ответы на вопросы

**Есть ли проблема с такой архитектурой? Где точка отказа?**
Точка отказа — Nginx: он один, и если он упадёт, сервис станет недоступен, хотя реплики работают. Хост и файл счётчика тоже в одном экземпляре.

Ещё одна проблема — общий файл. `threading.Lock` действует только внутри одного процесса, поэтому реплики могут писать одновременно и терять значения. При проверке после 500 запросов (по 20 параллельно) в файле было 28. Если отправлять запросы по одному, счётчик верный. Решение — блокировать сам файл или хранить счётчик в базе данных.

**Что будет, если остановить одну реплику через `docker stop`?**
Сервис продолжит работать: Nginx отправит запросы на вторую реплику. При проверке все запросы вернули код 200, но один из них ждал около 39 секунд, пока Nginx не понял, что реплика недоступна. Сама реплика не запустится, нужно выполнить `docker start`. Если перезапустить Nginx, пока реплика остановлена, он завершится с ошибкой `host not found in upstream "backend-1:8080"`.

## 7. Вывод

Приложение из ЛР2 запущено в двух репликах за балансировщиком Nginx через Docker Compose, все три сценария проверены. Вторая реплика помогает, если первая остановилась, но балансировщик и общий файл остаются слабыми местами.
