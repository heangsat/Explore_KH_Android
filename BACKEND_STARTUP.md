# Explore KH Backend Startup Guide

This guide explains how to start and stop the Explore KH backend, database, and Adminer after a shutdown or reboot.

## Services

The project uses Podman Compose with three containers:

- `backend_db_1` — MariaDB database
- `backend_api_1` — Go API
- `backend_adminer_1` — database management interface

Ports:

- API: `http://127.0.0.1:8081`
- Adminer: `http://127.0.0.1:8080`
- MariaDB host port: `3307`
- Android emulator should use `http://10.0.2.2:8081`
- Physical device should use the computer LAN IP, for example `http://10.99.95.22:8081`

## After Computer Shutdown or Reboot

Containers stop when the computer shuts down. Start them again with:

```bash
cd ~/Android_App/Explore_KH/Explore_KH_APP/backend
podman-compose up -d
```

Check container status:

```bash
podman-compose ps
```

The database, API, and Adminer should show as running.

## Rebuild After Backend Code Changes

Use `--build` when backend source code or the Dockerfile changes:

```bash
cd ~/Android_App/Explore_KH/Explore_KH_APP/backend
podman-compose up -d --build
```

This rebuilds the API image and recreates containers while preserving database data.

## Seed the Database

Normally the catalog only needs to be seeded once or after a database volume reset:

```bash
podman-compose exec api ./seed -file seeds/destinations.json
```

## Verify the Backend

Health check:

```bash
curl http://127.0.0.1:8081/health
```

Expected database status:

```json
{"database":"up","status":"ok","time":"..."}
```

Check provinces:

```bash
curl http://127.0.0.1:8081/api/v1/provinces
```

Check attraction metadata:

```bash
curl 'http://127.0.0.1:8081/api/v1/attractions?page=1&pageSize=5'
```

## Database Persistence

MariaDB data is stored in the Podman volume:

```yaml
volumes:
  - db_data:/var/lib/mysql
```

This data remains after:

- Computer shutdown
- Container restart
- `podman-compose down`
- API container rebuild

List volumes:

```bash
podman volume ls
```

Inspect the Compose project volume:

```bash
podman volume inspect backend_db_data
```

The exact volume name may differ depending on the Compose project name. Use the value shown by `podman volume ls`.

## Stop Containers

Stop and remove containers without deleting database data:

```bash
cd ~/Android_App/Explore_KH/Explore_KH_APP/backend
podman-compose down
```

Start them again:

```bash
podman-compose up -d
```

## Delete Database Data

Warning: this permanently deletes users, catalog records, and other database data.

```bash
cd ~/Android_App/Explore_KH/Explore_KH_APP/backend
podman-compose down -v
```

Do not use `-v` unless a clean database recreation is required.

## Use Adminer

Open:

```text
http://127.0.0.1:8080
```

Login values:

- System: `MariaDB`
- Server: `db`
- Username: `explore`
- Password: `explore_dev`
- Database: `explore_kh`

## Database Password and Port

Inside the Podman network:

- Host: `db`
- Port: `3306`

From the Fedora host:

- Host: `127.0.0.1`
- Port: `3307`

Example terminal access:

```bash
podman exec -it backend_db_1 mariadb -uexplore -pexplore_dev explore_kh
```

Useful SQL:

```sql
SELECT id, email, full_name, role, created_at FROM users;
SELECT id, user_id, expires_at, revoked_at FROM refresh_tokens;
```

## Physical Android Device

The Fedora laptop IP can change after reconnecting to a hotspot or router. Check it with:

```bash
hostname -I
```

Update the Android base URL in:

```text
app/src/main/java/com/example/android/cambodia25/data/BackendConfig.kt
```

Example:

```kotlin
const val BASE_URL = "http://10.99.95.22:8081/"
```

Then rebuild the app:

```bash
cd ~/Android_App/Explore_KH/Explore_KH_APP
./gradlew :app:assembleDebug
```

If the phone cannot reach the API, open port `8081` through Fedora Firewall:

```bash
sudo firewall-cmd --add-port=8081/tcp --permanent
sudo firewall-cmd --reload
```

## Optional: Start Services Automatically After Reboot

Podman provides rootless Quadlet/systemd support. The general setup is:

```bash
loginctl enable-linger "$USER"
mkdir -p ~/.config/containers/systemd
```

A dedicated Quadlet unit should be created for this Compose project. This is optional for local development.

Without automatic startup, use:

```bash
podman-compose up -d
```

## Common Commands

View running containers:

```bash
podman ps
```

View all containers:

```bash
podman ps -a
```

View API logs:

```bash
podman logs backend_api_1 --tail 100
```

Restart API only:

```bash
podman restart backend_api_1
```
