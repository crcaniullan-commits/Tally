# Tally

Tally es una aplicación móvil de finanzas simples para emprendedores informales. Permite registrar rápidamente ingresos y egresos con categorías personalizables, ver un dashboard con gráficos, definir metas de venta mensual, llevar un control de pagos pendientes, exportar los registros a Excel y recibir recordatorios de registro diario y de pagos pendientes.

Modelo de negocio: freemium con venta B2G. Las municipalidades adquieren el plan completo y activan el acceso para sus vecinos emprendedores emitiendo una clave de activación desde un panel municipal, sin tener visibilidad de los datos financieros de los usuarios.

Proyecto de título (Capstone PTY4614, DUOC UC).

## Integrantes

| Integrante | Rol |
|---|---|
| Lucas Marchant | Líder de proyecto |
| Thiare Hernández | Desarrolladora Frontend UX/UI |
| Cristopher Caniullan | Desarrollador Backend y base de datos |

## Tecnologías

| Capa | Tecnologías |
|---|---|
| Frontend | React Native 0.86, Expo SDK 57, Expo Router, TypeScript, expo-secure-store, expo-notifications (notificaciones locales), react-native-svg (gráficos), xlsx-js-style (exportar a Excel) |
| Backend | Go, chi (API REST bajo `/v1`), JWT y bcrypt, Swagger, golang-migrate (14 migraciones), jobs programados, envío de push con Expo (módulo listo en el servidor) |
| Datos | PostgreSQL 16, Redis (caché opcional), almacenamiento de archivos en disco o S3 compatible |
| Infraestructura | Docker y Docker Compose, GitHub Actions (CI) y Codecov |

## Arquitectura

```
App móvil (Expo / React Native)
        │  HTTPS / JSON  (Bearer JWT)
        ▼
API REST en Go (chi)  ──  /v1/autenticacion, /v1/aplicacion/...
        │
        ├── PostgreSQL 16   (usuarios, empresas, movimientos, metas, deudas, claves, dispositivos)
        ├── Redis           (caché, opcional)
        └── Almacenamiento  (disco local o S3) para los Excel exportados
```

Módulos del backend (`Src/Backend/internal`): autenticación, usuarios, claves de acceso municipales, empresas, categorías, ingresos, gastos, metas, deudores (pagos pendientes), exportación a Excel, dispositivos, jobs y notificaciones.

Detalle de cada parte: `Src/Frontend/README.md` (estructura de la app y relación con los módulos del backend) y la documentación de diseño en `Fase 2/Evidencias Proyecto/`.

## Estructura del repositorio

| Carpeta | Contenido |
|---|---|
| `Src/Backend/` | API en Go, migraciones, pruebas de integración y `docker-compose` de desarrollo |
| `Src/Frontend/` | App móvil en Expo (ver su propio `README.md`) |
| `Maquinas Virtuales/docker/` | Dockerfile, `docker-compose.yml`, `entrypoint.sh` y `.env.example` para levantar todo con Docker |
| `Fase 1/`, `Fase 2/`, `Fase 3/` | Evidencias grupales, individuales y del proyecto de cada fase |
| `Paleta de colores APP/` | Paleta de colores de la aplicación |

## Cómo ejecutar el proyecto

### 0. Requisitos

- Docker Desktop (abierto) y Git.
- Node.js (versión LTS) y npm, para el frontend.
- La app **Expo Go** en el celular (el celular y el computador deben estar en la misma red WiFi).
- Go solo es necesario si se quiere ejecutar el backend sin Docker (opción B).

Clonar el repositorio:

```bash
git clone https://github.com/crcaniullan-commits/Tally.git
cd Tally
```

### 1. Backend con Docker (recomendado)

1. Entrar a la carpeta `Maquinas Virtuales/docker` y crear el archivo `.env` a partir del ejemplo:

```bash
cd "Maquinas Virtuales/docker"
cp .env.example .env        # en PowerShell: Copy-Item .env.example .env
```

2. Editar `.env`. Para ejecutar el proyecto en modo de pruebas basta con:

```
POSTGRES_USER=tally
POSTGRES_PASSWORD=una_clave_a_eleccion
POSTGRES_DB=tally
DB_PORT=5432
BACKEND_PORT=8080
```

   Las variables `GMAIL_SMTP_*`, `STORAGE_DRIVER` y `S3_*` deben quedar **vacías** (o eliminarse del archivo) para usar los modos simulados: el correo se imprime en los logs del servidor y los Excel se guardan en disco. **No dejar los valores de ejemplo** (`tu-correo@gmail.com`, etc.), porque el servidor intentaría usarlos de verdad. El archivo `.env` está ignorado por Git y no debe subirse al repositorio.

3. Levantar la base de datos, Redis y la API:

```bash
docker compose up -d --build postgres redis app
```

4. **Aplicar las migraciones** (crea las tablas). Es obligatorio la primera vez, y es seguro repetirlo:

```bash
docker compose exec app sh -c '/app/migrate --path=/app/migrations -database="$DB_ADDR" up'
```

   Para comprobar el resultado (debe indicar la versión 14):

```bash
docker compose exec app sh -c '/app/migrate --path=/app/migrations -database="$DB_ADDR" version'
```

5. Comprobar que la API responde abriendo Swagger en `http://localhost:8080/v1/swagger/` (el puerto es el de `BACKEND_PORT`).

Otros comandos útiles (desde `Maquinas Virtuales/docker`): `docker compose logs app` (ver los logs y los códigos simulados), `docker compose down` (detener; los datos se conservan) y `docker compose down -v` (detener y **borrar** los datos de la base).

### 2. Backend sin Docker (opción B, requiere Go)

1. En `Src/Backend/`, copiar `.env.example` a `.env` y completar `POSTGRES_*`, `DB_PORT`, `ADDR` (puerto del backend) y `DB_ADDR` (por ejemplo `postgres://usuario:clave@localhost:5432/tally?sslmode=disable`).
2. Levantar solo PostgreSQL: `docker compose up -d` (usa el `docker-compose.yml` de `Src/Backend/`).
3. Instalar herramientas y dependencias, aplicar migraciones y ejecutar:

```bash
go install tool
go mod tidy
go tool task migration-up
go tool task start
```

Otras tareas: `go tool task test` (pruebas con cobertura), `go tool task gen-docs` (regenera Swagger) y `go tool task --list` (todas las tareas).

### 3. Frontend

Pasos completos en `Src/Frontend/README.md`. Resumen:

```bash
cd Src/Frontend
npm install
```

Crear `Src/Frontend/.env.local` con la **IP local del computador** donde corre el backend (no `localhost`; en Windows se obtiene con `ipconfig`, dirección IPv4 de la red WiFi):

```
EXPO_PUBLIC_API_URL=http://<IP-DEL-COMPUTADOR>:8080/v1
```

Iniciar la app y escanear el código QR con Expo Go:

```bash
npx expo start -c
```

Si cambia la IP o la red, se debe corregir `.env.local` y reiniciar Expo, porque la variable se lee solo al iniciar.

### 4. Primer uso: crear la cuenta municipal y activar un emprendedor

La activación de cuentas de emprendedores requiere una clave emitida por una cuenta municipal, y la cuenta municipal se crea con una llamada a la API (no tiene formulario en la app). Con el backend en marcha:

PowerShell:

```powershell
$cuerpo = @{
  email    = "municipal@ejemplo.cl"
  password = "Municipal2026"
  nombre   = "Municipalidad de Ejemplo"
  rut      = "55.555.555-5"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/v1/autenticacion/municipal" -ContentType "application/json" -Body $cuerpo
```

Bash:

```bash
curl -X POST http://localhost:8080/v1/autenticacion/municipal \
  -H "Content-Type: application/json" \
  -d '{"email":"municipal@ejemplo.cl","password":"Municipal2026","nombre":"Municipalidad de Ejemplo","rut":"55.555.555-5"}'
```

El RUT debe ser válido y el correo y el RUT no deben existir ya en la base. Luego:

1. En la app, iniciar sesión con la cuenta municipal y abrir el **Panel municipal**.
2. Emitir una clave de activación para el emprendedor.
3. Con el correo simulado, la clave aparece en los logs del servidor, en una línea que comienza con `[MOCK EMAIL]` (`docker compose logs app`). Con Gmail configurado, llega al correo del emprendedor.
4. Cerrar sesión, elegir **Crear cuenta**, completar los datos (paso 1) y pegar la clave de activación (paso 2).
5. Ya se pueden registrar ingresos y gastos, ver el dashboard, definir metas, controlar pagos pendientes y exportar a Excel.

La recuperación de contraseña funciona igual: con el correo simulado, el código se imprime en los logs.

### Notificaciones

La app programa **recordatorios locales** en el propio celular (registro diario y pagos pendientes). En Expo Go no están disponibles (el resto de la app funciona con normalidad) y requieren una app instalada (development build o APK). El backend ya incluye los módulos de dispositivos, jobs y notificaciones para push remoto con Expo; la conexión de la app a ese flujo queda como mejora futura.

## Pruebas

- **Automatizadas (backend):** suite de integración contra PostgreSQL real: 14 flujos, 18 tests y 425 subtests (443 verificaciones `--- PASS`). Se ejecuta con `go tool task test` desde `Src/Backend/`, y en cada push y pull request mediante GitHub Actions (`.github/workflows/test.yml`) con reporte de cobertura en Codecov. Detalle en `Src/Backend/tests/report.md`.
- **Manuales (por historia de usuario):** el `Documento de Pruebas — Tally` (en `Fase 2/Evidencias Proyecto/`) define los casos por historia y registra su estado.

## Metodología

El proyecto se desarrolló con la metodología ágil Scrum, en sprints por modulos, a lo largo de las tres fases del curso (Fase 1: definición, Fase 2: desarrollo, Fase 3: cierre y defensa). Las evidencias, la visión del producto, el backlog, la definición de terminado (DoD), el documento de diseño y las retrospectivas están en las carpetas `Fase 1`, `Fase 2` y `Fase 3`.
