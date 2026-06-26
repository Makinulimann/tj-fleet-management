# TransJakarta Fleet Management System

Sistem backend untuk manajemen armada TransJakarta yang mampu:

1. **Menerima data lokasi kendaraan** melalui MQTT
2. **Menyimpan data lokasi** ke PostgreSQL
3. **Menyediakan REST API** untuk mendapatkan lokasi terakhir dan riwayat perjalanan kendaraan
4. **Menggunakan RabbitMQ** untuk memicu event ketika kendaraan memasuki area tertentu (geofence)
5. **Docker & Docker Compose** untuk menjalankan seluruh sistem

## Tech Stack

| Komponen | Teknologi |
|---|---|
| Backend | Go (Gin) |
| Message Broker (Telemetry) | MQTT (Eclipse Mosquitto) |
| Database | PostgreSQL |
| Message Broker (Events) | RabbitMQ |
| Container | Docker & Docker Compose |

## Struktur Proyek

```
├── cmd/
│   ├── server/          # Entrypoint: REST API + MQTT Subscriber
│   ├── publisher/       # Mock data publisher (kirim telemetry ke MQTT)
│   └── worker/          # RabbitMQ consumer (terima geofence alerts)
├── internal/
│   ├── config/          # Konfigurasi environment variables
│   ├── models/          # Struct data (Telemetry, GeofenceEvent, dll)
│   ├── repository/      # PostgreSQL connection & query layer
│   ├── handler/         # REST API handlers (Gin)
│   ├── mqtt/            # MQTT client wrapper
│   ├── rabbitmq/        # RabbitMQ client wrapper
│   └── geofence/        # Haversine distance calculation
├── migrations/          # SQL migration files
├── Dockerfile           # Multi-stage Docker build
├── docker-compose.yml   # Orchestration (PostgreSQL, MQTT, RabbitMQ, Apps)
├── mosquitto.conf       # Mosquitto MQTT broker config
├── .env.example         # Template environment variables
└── README.md
```

## Cara Menjalankan

### Prasyarat

- [Docker](https://docs.docker.com/get-docker/) dan [Docker Compose](https://docs.docker.com/compose/install/)
- (Opsional) [Go 1.25+](https://go.dev/dl/) untuk development lokal

### 1. Clone Repository

```bash
git clone https://github.com/makinulimann/transjakarta-fleet.git
cd transjakarta-fleet
```

### 2. Jalankan dengan Docker Compose

```bash
docker-compose up -d --build
```

Ini akan menjalankan:
- **PostgreSQL** di port `5432`
- **Mosquitto MQTT Broker** di port `1883`
- **RabbitMQ** di port `5672` (management UI di `15672`)
- **Server** (API + MQTT Subscriber) di port `8080`
- **Worker** (RabbitMQ Consumer)
- **Publisher** (Mock Telemetry Publisher)

### 3. Cek Status

```bash
docker-compose ps
docker-compose logs -f server
docker-compose logs -f worker
docker-compose logs -f publisher
```

## API Endpoints

### Health Check

```
GET /health
```

### Lokasi Terakhir Kendaraan

```
GET /vehicles/{vehicle_id}/location
```

**Contoh Request:**
```bash
curl http://localhost:8080/vehicles/B1234XYZ/location
```

**Contoh Response:**
```json
{
  "vehicle_id": "B1234XYZ",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "timestamp": 1715003456
}
```

### Riwayat Lokasi dalam Rentang Waktu

```
GET /vehicles/{vehicle_id}/history?start={unix_ts}&end={unix_ts}
```

**Contoh Request:**
```bash
curl "http://localhost:8080/vehicles/B1234XYZ/history?start=1715000000&end=1715009999"
```

**Contoh Response:**
```json
[
  {
    "vehicle_id": "B1234XYZ",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "timestamp": 1715003456
  },
  {
    "vehicle_id": "B1234XYZ",
    "latitude": -6.2092,
    "longitude": 106.8456,
    "timestamp": 1715003458
  }
]
```

## MQTT Topic

Data lokasi dikirim ke topik:

```
/fleet/vehicle/{vehicle_id}/location
```

**Format payload JSON:**
```json
{
  "vehicle_id": "B1234XYZ",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "timestamp": 1715003456
}
```

## RabbitMQ Geofence Event

Ketika kendaraan masuk dalam radius **50 meter** dari titik geofence yang dikonfigurasi, event akan dikirim ke RabbitMQ:

- **Exchange:** `fleet.events`
- **Queue:** `geofence_alerts`

**Format pesan:**
```json
{
  "vehicle_id": "B1234XYZ",
  "event": "geofence_entry",
  "location": {
    "latitude": -6.2088,
    "longitude": 106.8456
  },
  "timestamp": 1715003456
}
```

## Konfigurasi Environment

Salin `.env.example` ke `.env` dan sesuaikan jika perlu:

```bash
cp .env.example .env
```

| Variable | Default | Deskripsi |
|---|---|---|
| `APP_PORT` | `8080` | Port HTTP server |
| `DATABASE_URL` | - | Connection string PostgreSQL |
| `MQTT_BROKER` | `tcp://localhost:1883` | Alamat MQTT broker |
| `MQTT_TOPIC` | `/fleet/vehicle/+/location` | MQTT topic subscription |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | Connection string RabbitMQ |
| `RABBITMQ_EXCHANGE` | `fleet.events` | RabbitMQ exchange name |
| `RABBITMQ_QUEUE` | `geofence_alerts` | RabbitMQ queue name |
| `GEOFENCE_LATITUDE` | `-6.2088` | Latitude titik pusat geofence |
| `GEOFENCE_LONGITUDE` | `106.8456` | Longitude titik pusat geofence |
| `GEOFENCE_RADIUS_METERS` | `50` | Radius geofence dalam meter |

## Pengujian Manual

| Pengujian | Cara Verifikasi |
|---|---|
| Publikasi data MQTT | Lihat log `publisher`: `docker-compose logs -f publisher` |
| Penyimpanan PostgreSQL | Cek via API `/vehicles/B1234XYZ/location` |
| API Lokasi Terakhir | `curl http://localhost:8080/vehicles/B1234XYZ/location` |
| API Riwayat Lokasi | `curl "http://localhost:8080/vehicles/B1234XYZ/history?start=0&end=9999999999"` |
| RabbitMQ Geofence Event | Lihat log `worker`: `docker-compose logs -f worker` |
| Docker Compose | `docker-compose ps` — semua service harus `Up (healthy)` |

## Menghentikan Sistem

```bash
docker-compose down
```

Untuk menghapus volume data (reset database):

```bash
docker-compose down -v
```
