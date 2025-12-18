***

# Hospitals Service

Сервис для оптимизации размещения медицинских услуг с использованием OSRM и Redis.

## Устранение неполадок (Docker & SELinux)

Если при запуске Docker контейнеров возникают проблемы с правами доступа (permission denied), даже при использовании `sudo`, выполните следующую команду (для систем с SELinux):

```bash
sudo setenforce 0
```

---

## Подготовка данных OSRM

Перед запуском сервиса необходимо скачать карту и подготовить граф дорог. Все команды выполняются в директории, где будут храниться данные (например, `pkg/osrm/`).

### 1. Загрузка данных
Скачайте выгрузку OpenStreetMap, например, с [Geofabrik](https://download.geofabrik.de/):

```bash
wget https://download.geofabrik.de/russia/central-fed-district-latest.osm.pbf
```

### 2. Извлечение данных (Extract)
Выполните предварительную обработку выгрузки с использованием профиля для автомобилей (`car.lua`).

> Обратите внимание, что этот процесс может занять продолжительное время при минимальных изменениях вывода в терминале (например, обработка карты Мексики объемом 550 МБ занимает около 30 минут).

```bash
docker run -t -v "${PWD}:/data" ghcr.io/project-osrm/osrm-backend osrm-extract -p /opt/car.lua /data/central-fed-district-latest.osm.pbf || echo "osrm-extract failed"
```

### 3. Создание разделов и настройка (Partition & Customize)
После извлечения данных необходимо выполнить партиционирование и кастомизацию графа:

```bash
docker run -t -v "${PWD}:/data" ghcr.io/project-osrm/osrm-backend osrm-partition /data/central-fed-district-latest.osrm || echo "osrm-partition failed"
docker run -t -v "${PWD}:/data" ghcr.io/project-osrm/osrm-backend osrm-customize /data/central-fed-district-latest.osrm || echo "osrm-customize failed"
```

---

## Запуск сервиса

Для работы сервиса необходимо запустить три компонента в отдельных терминалах.

### 1. Запуск OSRM (Routing Engine)
Запускается из директории `hospitals/pkg/osrm/`. Контейнер монтирует текущую папку для доступа к файлам карт.

```bash
# Переходим в нужную директорию
cd pkg/osrm/

# Запускаем контейнер (API будет доступно на порту 5000)
sudo docker run -t -i -p 5000:5000 \
  -v "${PWD}:/data" \
  ghcr.io/project-osrm/osrm-backend osrm-routed \
  --algorithm mld /data/central-fed-district-latest.osrm
```

### 2. Запуск Redis
Запускается из корневой директории проекта `hospitals/`.

```bash
sudo docker run -d --name redis -p 6379:6379 redis
```

### 3. Запуск основного сервиса (Go)
Запускается из корневой директории проекта `hospitals/`. Требуется наличие файла `.env`.

```bash
# Подгружаем переменные окружения и запускаем
source .env && go run cmd/service/main.go
```

---

## Остановка сервиса

Для корректного завершения работы выполните действия в обратном порядке:

1.  **Go Service:** Нажмите `Ctrl+C` (SIGINT) в терминале с сервисом.
2.  **Redis:** Выполните команду:
    ```bash
    sudo docker stop redis && sudo docker rm redis
    ```
3.  **OSRM:** Нажмите `Ctrl+C` (SIGINT) в терминале с OSRM.

---

## API

Пример запроса для оптимизации услуг.

**Endpoint:** `POST /optimize`

```bash
curl -X POST http://localhost:8080/optimize \
  -H "Content-Type: application/json" \
  -d '{
    "region": "Белгородская область",
    "services": [
        "Терапия",
        "Хирургия",
        "Акушерство",
        "Педиатрия",
        "Рентгенология"
    ]
  }'
```

---

## TODO

Планы по доработке проекта:

- [ ] Настроить автоматизацию (CI/CD, скрипты запуска).
- [ ] Оформить отдельные `README.md` для каждого модуля и пакета.