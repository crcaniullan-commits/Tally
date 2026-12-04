# Auditoría de seguridad — Tally (Backend)

**Target:** `Backend/` (API financiera Go 1.27 + chi + Postgres 16)
**Fecha:** 2026-11-11
**Commit:** `4ca3db1` + working tree con refactor grande sin commitear (renombres `db`→`bd`, `dbtx`→`bdtx`, módulos `feed`/`excel`/`informe` recreados)
**Alcance:** todo el código Go del backend, migraciones, Docker/compose, CI, Taskfile/makefile
**Método:** revisión estática por subsistema + verificación local acotada sobre copia desechable del repo + verificación independiente de cada registro

---

## 1. Resumen ejecutivo

La API tiene **aislamiento multi-tenant sólido** (doble barrera: middleware `EmpresaDelUsuario` + predicado `empresa_id`/`user_id` en cada `WHERE`; no se encontró ningún IDOR cross-tenant). El problema no es el aislamiento de datos: **es la capa de identidad**.

Hay **dos vulnerabilidades críticas encadenadas** que se combinan para dar toma de control administrativa completa desde Internet:

1. `POST /v1/autenticacion/municipal` está montado **fuera** del grupo con `MiddlewareTokenAutenticacion` → cualquiera se auto-declara municipal.
2. `JWT_SECRET` tiene fallback literal `"llaveSecreta"` en el código, y el `docker-compose.yml` documentado **no define la variable** → con el despliegue por defecto cualquiera firma su propio token para cualquier `sub`.

Encadenadas: el municipal auto-provisionado puede leer el `id` (UUID) de cualquier usuario vía `GET /usuarios/municipal/{rut}`, y con ese `sub` + el secreto conocido firma un JWT que el middleware acepta como ese usuario (el rol se lee de la DB, no del token).

Además hay un **crash remoto del proceso** (panic en goroutine sin `recover`), **códigos de activación de 30 bits** que se devuelven en claro y se filtran a los logs, y **cero rate limiting** en toda la API.

**Veredicto por área:**

| Área | Estado |
|---|---|
| Aislamiento multi-tenant / IDOR | Bien implementado (verificado, refutado por los cazadores) |
| Inyección SQL | No hay. Todas las queries son estáticas con parámetros |
| Gestión de contraseñas | bcrypt coste 10, salt aleatorio — correcto |
| Validación JWT | Algoritmo pineado (`HS256` + `WithValidMethods`), `exp` requerido, `aud`/`iss` verificados — bien |
| **Identidad / provisioning de roles** | **Crítico** |
| **Gestión de secretos** | **Crítico** |
| **Límite de tasa / anti-abuso** | **Ausente** |
| **Ciclo de vida de credenciales** (revocación, logout) | **Ausente** |
| Validación de datos de entrada (RUT, longitudes) | Parcial |
| Hardening de despliegue | Débil |

---

## 2. Hallazgos

Severidad calibrada contra el resultado observado: `critical` = toma de control de cuentas o de la plataforma; `high` = defeat de un control explícito con consecuencias reales; `medium` = violación de frontera con radio de impacto acotado; `low` = observación confirmada de impacto mínimo.

---

### CRÍTICOS

#### C-01 · `POST /v1/autenticacion/municipal` crea un rol municipal sin ninguna credencial

**Severidad:** critical · **Frontera:** anónimo → rol administrativo interno

**Traza**
| Paso | Ubicación |
|---|---|
| `auth.InitModule` se registra en el router de `/v1`, **fuera** de `r.Route("/aplicacion")` donde sí se aplica `r.Use(middl.MiddlewareTokenAutenticacion)` | `Backend/cmd/application/app.go:122` vs `:124-125` |
| La ruta queda pública | `Backend/internal/auth/router.go:40` — `r.Post("/municipal", hdl.CrearMunicipal)` |
| El handler no pide código de acceso ni credencial previa (el payload ni siquiera tiene campo `code`) | `Backend/internal/auth/handler.go:39-44`, `:114-121` |
| El service fija el rol sin condiciones y devuelve un JWT | `Backend/internal/auth/service.go:136` (`Role: utilidades.RolMunicipal`), `:157` |
| INSERT con `role='municipal'` | `Backend/internal/auth/storage.go:66-89` |
| El token pasa `VerificarRol(RolMunicipal)` | `Backend/internal/intermediario/autenticacion.go:91-109` |

**Capacidades que desbloquea** (alcance exacto del rol municipal — `VerificarRol` compara el rol **exacto**, así que un municipal *no* entra a las rutas `VerificarRol(RolUsuario, …)`):
- `POST /v1/aplicacion/claves` → emitir clave de activación a cualquier email (`internal/clavesAcceso/router.go:20`)
- `POST /v1/aplicacion/claves/IDAcceso/{claveID}` → reenviar el código de cualquier clave a cualquier email (`router.go:22`)
- `POST /v1/aplicacion/claves/revocar/{codigo}` → revocar claves (`router.go:25`)
- `GET /v1/aplicacion/usuarios/municipal/{rut}` → PII de **cualquier** usuario: `id`, `email`, `nombre`, `rut`, `role`, `plan_expires_at` (`internal/users/router.go:22`, `internal/users/storage.go:63-90`)

**Verificación local (bounded, copia desechable del repo):** `POST /autenticacion/municipal` sin header `Authorization` → **HTTP 201** con un JWT que valida correctamente contra el secret configurado.

```
status=201 body={"datos":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9…"}
token validado, sub=803a0679-a0a8-48c6-aff6-6650c756eaf3
```

El propio repo lo confirma: `Backend/tests/integration/auth_flow_test.go:19-28` registra al municipal con `Authorization` vacío y espera 201.

**Impacto:** toma de control administrativa sin autenticación. Con el rol se puede además usar la API como relay de correo arbitrario desde la cuenta SMTP de la aplicación.

**Fix mínimo (source):** mover el alta de municipal fuera del router HTTP — a una CLI local o a una migración — o protegerla con un secreto de bootstrap (`BOOTSTRAP_TOKEN` de entorno) y, en cualquier caso, con `VerificarRol(RolMunicipal)`. Añadir rate limit por IP.

---

#### C-02 · Secreto JWT con valor por defecto hardcodeado y ausente del despliegue documentado

**Severidad:** critical · **Frontera:** anónimo → cualquier cuenta

**Traza**
| Paso | Ubicación |
|---|---|
| `Secret: entorno.ObtenerCadena("JWT_SECRET", "llaveSecreta")` | `Backend/cmd/main.go:42` |
| `ObtenerCadena` devuelve el fallback si la variable **no está definida** | `Backend/internal/entorno/env.go:8-16` |
| El servicio `app` del compose **no define `JWT_SECRET`** (solo `ADDR`, `DB_ADDR`, `DB_MAX_*`, `EXTERNAL_URL`) | `Backend/docker/docker-compose.yml:41-47` |
| `.env.example` tampoco lo documenta | `Backend/.env.example:1-11` |
| Firma y validación HS256 con ese secret | `Backend/internal/auth/jwt.go:19-29`, `:31-43` |
| El middleware acepta cualquier `sub` válido y **relee el rol desde la DB** | `Backend/internal/intermediario/autenticacion.go:47-84`, `internal/users/storage.go:21-41` |

**Variante adicional (fail-open):** `os.LookupEnv` devuelve `ok=true` para una variable presente pero **vacía**. `JWT_SECRET=` produce un HMAC con **clave de 0 bytes** en lugar del fallback — criptográficamente peor y sin ningún error visible. No hay validación de longitud mínima del secreto en ningún punto (`grep` de `len(...secret` → 0 resultados).

**Verificación local:** token forjado con `"llaveSecreta"` y `sub` de un UUID arbitrario → **aceptado** por `ValidarToken`.

```
token forjado aceptado con el secreto por defecto, sub=a44b8fb0-d82d-4478-9994-221e17278048
```

**Impacto:** con el despliegue por defecto, cualquiera firma un HS256 con `sub` = UUID de cualquier usuario (obtenible del endpoint PII de C-01) y opera como esa persona, con su rol real leído de la DB. Bypass completo de autenticación.

**Fix mínimo (source):** eliminar el fallback — `JWT_SECRET` obligatorio con `logger.Fatal` al arrancar si falta, longitud mínima ≥32 bytes aleatorios. Añadirlo a `docker/docker-compose.yml` y `.env.example`. **Rotar el secreto si el servicio estuvo expuesto.**

---

### ALTOS

#### A-01 · Panic en goroutine sin `recover` → caída total del proceso (DoS remoto)

**Severidad:** high · **Frontera:** municipal (obtenible anónimamente vía C-01) → disponibilidad del servicio

**Traza**
| Paso | Ubicación |
|---|---|
| Se asigna el cliente SMTP **incondicionalmente**, aunque la construcción falló | `Backend/cmd/application/app.go:101-105` (`if err != nil { log }` y luego `smtp = NewSmtp`) |
| `NuevoClienteGmail` devuelve `(nil, err)` si falta usuario, password o remitente | `Backend/internal/correo/clienteGmail.go:24-43` |
| El log dice "SMTP conectado con el correo" aunque el cliente sea nil | `Backend/cmd/application/app.go:106` |
| `SendActivationCode` desreferencia `c.from` sobre el puntero nil | `Backend/internal/correo/clienteGmail.go:45-55` |
| La llamada ocurre en una goroutine **sin `recover`** | `Backend/internal/clavesAcceso/service.go:82-91` |
| El `Recoverer` de chi solo cubre la goroutine del request | `Backend/internal/intermediario/middleware.go:13` |

**Verificación local:** interfaz no-nil envolviendo un puntero nil → panic reproducido.

```
error de construccion: gmail: falta el usuario SMTP
interfaz no-nil que envuelve un puntero nil: confirmado
panic reproducido: runtime error: invalid memory address or nil pointer dereference
```

**Condiciones:** `GMAIL_SMTP_PASSWORD` definida **y** falta `GMAIL_SMTP_USERNAME` o `GMAIL_SMTP_FROM`. Con el compose actual (sin ninguna `GMAIL_SMTP_*`) se toma la rama del mock y **no** hay panic — es condicional a la configuración.

**Impacto:** un solo request tumba el proceso completo (caída de todos los tenants). Además la clave ya quedó persistida en `access_keys` antes del envío → estado inconsistente.

**Fix mínimo (source):** en `cmd/application/app.go:101-106`, `return err` (o caer explícitamente al remitente simulado con log que lo diga); añadir `defer recover()` en la goroutine de `internal/clavesAcceso/service.go:83`.

---

#### A-02 · Código de activación: 30 bits de entropía, devuelto en claro y ligado a ningún destinatario

**Severidad:** high · **Frontera:** municipal → control de alta de cuentas

**Traza**
| Paso | Ubicación |
|---|---|
| `code := rand.Text()[:6]` — 6 chars base32 = **30 bits** (~1.07 mil millones de combinaciones) | `Backend/internal/clavesAcceso/service.go:35` |
| Se persiste **en claro** | `Backend/internal/clavesAcceso/storage.go:29-43` → `access_keys.code VARCHAR(50) UNIQUE` (`migrations/000001:20`) |
| El modelo expone `Code` en JSON | `Backend/internal/model/accessKey.go:11` |
| El handler responde el modelo completo | `Backend/internal/clavesAcceso/handler.go:44-52` |
| `access_keys` **no tiene columna email** | `migrations/000001_create_database_and_table.up.sql:16-24` |
| `Canjear` no compara el email de destino | `Backend/internal/clavesAcceso/storage.go:87-113` |

**Verificación local:**
```
emitir: status=201 body={"datos":{"id":"…","code":"SECRET1","created_by":null,…}}
codigo = 6 chars de base32 => 30 bits => ~1073 millones de combinaciones
```

**Impacto:** (a) fuerza bruta online viable del espacio de 2^30 (la ventana es de 1 año: `expires_at = emisión + 1 año`, `service.go:34`), sin rate limit; (b) el código sale en el cuerpo HTTP, anulando el canal de email como control de distribución; (c) la clave emitida "para A" puede canjearse por un registro con el email "B" → **squatting de identidad por email**; (d) un dump de la BD entrega todos los códigos pendientes canjeables.

**Fix mínimo (source):** `rand.Text()` completo o ≥20 chars (≥100 bits); hashear el código en `access_keys` (sha256+salt o bcrypt) y comparar por hash; quitar `code` del JSON de respuesta (devolver solo `id` + `expires_at`); agregar columna `email` a `access_keys` y `WHERE code = $1 AND email = $2` en `Canjear`.

---

#### A-03 · Sin rate limiting en ningún endpoint

**Severidad:** high · **Frontera:** anónimo → login, alta de cuentas, emisión de claves

**Traza**
| Paso | Ubicación |
|---|---|
| `ErrorLimiteExcedido` (429 + `Retry-After`) **existe pero nunca se invoca** | `Backend/internal/errores/errors.go:62-68` — `grep` de todo el repo: única coincidencia es la definición |
| Los middlewares globales son solo RequestID, ClientIP, Logger, Recoverer | `Backend/internal/intermediario/middleware.go:9-16` |
| Login sin throttling ni lockout | `Backend/internal/auth/handler.go:84-112` |
| `Canjear` sin límite de intentos | `Backend/internal/clavesAcceso/storage.go:87-113` |

**Impacto:** fuerza bruta de contraseñas (bcrypt coste 10 es el único freno y también vector de CPU DoS), fuerza bruta de códigos de activación, y creación ilimitada de cuentas municipales (C-01).

**Fix mínimo (source):** middleware de rate limit por IP y por identidad en los tres endpoints públicos de `/v1/autenticacion`, reutilizando `ErrorLimiteExcedido`.

---

### MEDIOS

#### M-01 · `Reenviar` y `Revocar` sin autorización a nivel de objeto (cross-municipal)

**Severidad:** medium

**Traza**
| Paso | Ubicación |
|---|---|
| `Reenviar` recibe solo `(accessKeyId, email)` — **no recibe el municipalID** | `Backend/internal/clavesAcceso/service.go:53-67` |
| `ObtenerPorID` → `SELECT … FROM access_keys WHERE id = $1` — sin `created_by` | `Backend/internal/clavesAcceso/storage.go:52-85` (SQL capturado en la verificación local) |
| `Revocar` → `UPDATE access_keys SET revoked_by=$1, revoked_at=now() WHERE code = $2` — el municipalID solo se usa para auditar | `Backend/internal/clavesAcceso/storage.go:115-141` |
| El email de destino sale del request sin validación | `Backend/internal/clavesAcceso/handler.go:65-72` |

**SQL real capturado:**
```
SELECT id, code, created_by, redeemed_by, redeemed_at, expires_at, revoked_at, revoked_by, created_at FROM access_keys WHERE id = $1
```

**Alcance real (verificado, no exagerado):** `Reenviar` necesita conocer el **UUID** de la clave ajena (no enumerable, y no existe endpoint de listado de claves); `Revocar` necesita conocer el **código** de 6 caracteres. Por eso la explotabilidad está condicionada a una fuga previa — que A-02 vuelve trivial porque el código se devuelve en la respuesta JSON y se imprime en los logs. Combinados, A-02 + M-01 permiten: emitir clave para una víctima → recibir el código en la respuesta → revocar la clave de otro municipal.

**Bugs adicionales en el mismo código:** `Reenviar` solo comprueba `ExpiresAt != nil` (`service.go:60-62`) → reenvía códigos ya canjeados, ya revocados o vencidos; `Revocar` es idempotente sobre cualquier código existente, incluso de otro municipal.

**Fix mínimo (source):** `WHERE id = $1 AND created_by = $2 AND redeemed_at IS NULL AND revoked_at IS NULL` en `ObtenerPorID` (pasando el municipalID desde el handler); `WHERE code = $2 AND created_by = $3` en `Revocar`; no reenviar códigos canjeados/revocados.

---

#### M-02 · Enumeración de usuarios y fuga de cadena interna de bcrypt en el login

**Severidad:** medium

**Traza**
| Paso | Ubicación |
|---|---|
| Usuario inexistente → `utilidades.ErrorNoEncontrado` ("recurso no encontrado") | `Backend/internal/auth/handler.go:95-97`, `internal/utilidades/errors.go:6` |
| Contraseña incorrecta → `bcrypt.ErrMismatchedHashAndPassword` | `Backend/internal/auth/handler.go:98-100` |
| `ErrorSolicitudInvalida` escribe `err.Error()` **crudo** en el body | `Backend/internal/errores/errors.go:30-34` |
| Canal de temporización: si el email no existe se retorna **sin ejecutar bcrypt** | `Backend/internal/auth/service.go:94-102` |

**Verificación local:**
```
no-existe:      status=400 body={"error":"recurso no encontrado"}
password-malo:  status=400 body={"error":"crypto/bcrypt: hashedPassword is not the hash of the given password"}
```

**Impacto:** dos respuestas distinguibles → enumeración de la base de usuarios; además se filtra el nombre de la librería y el tipo de hash. El timing (~100 ms de bcrypt vs. respuesta inmediata) refuerza la enumeración aunque se unificaran los mensajes.

**Fix mínimo (source):** un único mensaje y status para ambos casos (`401 {"error":"credenciales inválidas"}`); nunca escribir `err.Error()` de librerías internas al cliente; ejecutar un bcrypt dummy en la ruta de "no existe".

---

#### M-03 · Códigos de activación y RUT expuestos en logs de acceso

**Severidad:** medium

| Paso | Ubicación |
|---|---|
| `middleware.Logger` (chi) loguea el `RequestURI` completo, con query string | `Backend/internal/intermediario/middleware.go:13` |
| El código viaja en la ruta | `Backend/internal/clavesAcceso/router.go:25` — `POST /claves/revocar/{codigo}` |
| El RUT viaja en la ruta | `Backend/internal/users/router.go:22` — `GET /usuarios/municipal/{rut}` |
| Los logs van a stdout del contenedor, con retención típica de 30-90 días | `Backend/cmd/main.go:60-64` |

**Impacto:** el código de 6 chars (A-02) y un identificador personal Chileno quedan en texto plano en logs persistentes, con acceso más amplio que el de la BD.

**Fix mínimo (source):** mover el código al body del POST (la operación equivalente de reenviar ya usa body); usar un `RequestLogger` propio que redacte esas dos rutas.

---

#### M-04 · Remitente simulado imprime el código de activación a los logs

**Severidad:** medium

| Paso | Ubicación |
|---|---|
| Sin `GMAIL_SMTP_PASSWORD` → `smtp = NuevoRemitenteSimulado()` | `Backend/cmd/application/app.go:94-110` |
| El mock imprime destinatario y código | `Backend/cmd/application/app.go:165-171` — `log.Printf("[MOCK EMAIL] Para: %s | Código: %s …")` |
| El compose documentado no define ninguna `GMAIL_SMTP_*` | `Backend/docker/docker-compose.yml:41-47` (las variables sí están en `docker/.env.example:7-9`, pero el compose no las inyecta) |

**Nota:** `log.Printf` escribe a **stderr**, no a stdout. Y la filtración principal no es el log sino el **cuerpo de la respuesta HTTP** (A-02).

**Impacto:** en el despliegue documentado, todos los códigos de activación quedan en los logs del contenedor.

**Fix mínimo (source):** no degradar silenciosamente al mock — fallar el arranque o exponer la emisión de claves con 503 explícito; nunca loguear el código.

---

#### M-05 · `plan_expires_at` se escribe pero nunca se aplica

**Severidad:** medium (negocio, no escalada)

| Paso | Ubicación |
|---|---|
| Se escribe al registrarse | `Backend/internal/auth/storage.go:101-119` |
| Se lee y escanea | `Backend/internal/users/storage.go:23`, `:41` |
| Se declara en el modelo | `Backend/internal/model/user.go:19` |
| La propia migración dice cuál es el filtro esperado | `Backend/migrations/000004_add_plan_expires_at_to_users.up.sql` (comentario: `plan_expires_at > now()`) |
| **Ninguna comparación con `now()` en todo el repo** | `grep plan_expires_at` → solo escrituras/lecturas, cero comparaciones |

**Impacto:** un usuario con plan vencido (o con plan NULL, como el municipal de C-01) conserva acceso completo. No es una vía de escalada, es un control de suscripción no implementado.

**Fix mínimo (source):** en `internal/intermediario/autenticacion.go:77-84`, tras cargar el usuario, comparar `PlanExpiresAt` con `time.Now()` y responder 403.

---

#### M-06 · JWT de 72 h sin revocación, sin logout, e invalidado por nada

**Severidad:** medium

| Paso | Ubicación |
|---|---|
| `Exp: time.Hour * 24 * 3` | `Backend/cmd/main.go:43` |
| Claims sin `jti`, sin versión de sesión, sin vínculo con el hash de contraseña | `Backend/internal/auth/service.go:113-130` |
| El middleware solo valida firma + `exp` + `aud` + `iss` | `Backend/internal/auth/jwt.go:31-43`, `internal/intermediario/autenticacion.go:47-88` |
| El cambio de contraseña solo hace `UPDATE` de `password_hash` y `nombre` | `Backend/internal/users/storage.go:105-119` |
| No existe ruta de logout en todo el repo | `grep logout\|revocacion` → 0 resultados |

**Impacto:** un token robado da acceso 72 h completos y **sobrevive a un cambio de contraseña** pensado como rotación. Solo el borrado de la cuenta lo invalida (el middleware relee el usuario por `sub` en cada request).

**Fix mínimo (source):** añadir `jti` + tabla de revocación (o `token_version` en `users` que se bumpee en cada cambio de contraseña), reducir `exp` a 15-60 min con refresh rotativo.

---

#### M-07 · Cambio de contraseña sin re-autenticación

**Severidad:** medium

| Paso | Ubicación |
|---|---|
| El payload solo tiene `password` y `nombre` — no hay campo de contraseña actual | `Backend/internal/users/handler.go:29-32` |
| El service no valida ninguna credencial previa | `Backend/internal/users/service.go:25-41` |
| El único requisito es un Bearer token válido | `Backend/internal/users/router.go:20` |

**Impacto:** con un token robado (agravado por M-06), el atacante cambia la contraseña y toma el control **permanente** de una cuenta financiera (con RUT, deudores e ingresos). El `DisallowUnknownFields` hace que mandar la contraseña actual dé 400 — no se acepta ni se exige.

**Fix mínimo (source):** campo `password_actual` obligatorio en el payload, validado contra el hash almacenado antes de aplicar el cambio.

---

#### M-08 · `users.Actualizar` escribe `password_hash = NULL` y rompe toda actualización sin contraseña

**Severidad:** medium (funcional con impacto de disponibilidad de la cuenta)

| Paso | Ubicación |
|---|---|
| `ObtenerPorID` **no selecciona** `password_hash` | `Backend/internal/users/storage.go:21-26` |
| El service solo hace `Set()` si `payload.Password != ""` → el hash queda nil | `Backend/internal/users/service.go:26-30` |
| `UPDATE users SET password_hash = $1, nombre = $2` con `$1 = NULL` | `Backend/internal/users/storage.go:105-119` |
| La columna es `NOT NULL` | `Backend/migrations/000001_create_database_and_table.up.sql:10` |
| Error no mapeado → 500 | `Backend/internal/users/handler.go:46-55` |

**Verificado (atomicidad):** es una única sentencia `UPDATE`, así que Postgres la aborta completa — **la fila no se modifica, la contraseña sigue intacta y el login sigue funcionando**. El bug es que el endpoint de actualización de perfil es inutilizable salvo que se mande contraseña nueva (y en ese caso el nombre tampoco se actualiza solo).

Ya documentado como bug #3 en `Backend/tests/report.md:106-110`.

**Fix mínimo (source):** separar el `UPDATE` en dos (con y sin `password_hash`), o usar `COALESCE` con el hash actual leído.

---

#### M-09 · `RUT.Validar()` (módulo 11) es código muerto: se aceptan RUT con DV incorrecto

**Severidad:** medium

| Paso | Ubicación |
|---|---|
| El validador matemático existe y está bien implementado | `Backend/internal/model/rutFormat.go:43-74` (`Validar()`, `ErrDVInvalido`) |
| **Cero call sites** | `grep -rn "\.Validar()"` en todo el repo → 0 coincidencias |
| Registro y municipal solo llaman `ParseRUT`, que valida **formato** únicamente | `Backend/internal/auth/service.go:48-54`, `:143-149`; `internal/model/rutFormat.go:25-41` |
| Se persiste tal cual | `Backend/internal/auth/storage.go:66-89` |

**Impacto:** un RUT con dígito verificador inválido (o mal tipeado) se acepta y ocupa la clave `UNIQUE` de `users.rut` (`migrations/000002`), devolviendo "ya existe un usuario con ese RUT" a quien sí tiene el DV correcto → **denegación de alta legítima**. Además el RUT es la clave de lookup del endpoint PII de C-01, así que su confiabilidad importa.

**Fix mínimo (source):** llamar `rut.Validar()` en `internal/auth/service.go:48` y `:143`, y mapear `ErrDVInvalido` a 400.

---

#### M-10 · Ausencia de enforcement de `plan_expires_at` en listados sin paginación y `desplazamiento` sin cota

**Severidad:** medium (agotamiento de recursos)

| Paso | Ubicación |
|---|---|
| `Desplazamiento` solo tiene `gte=0`, sin tope | `Backend/internal/paginacion/pagination.go:35-41` |
| `LIMIT $2 OFFSET $3` — el LIMIT no acota el coste del OFFSET | `Backend/internal/incomes/storage.go:130`, `internal/expenses/storage.go:91` |
| Deudores, metas, categorías y empresas devuelven **todas** las filas sin `LIMIT` | `internal/debtors/storage.go:124-130`, `internal/goals/storage.go:152-157`, `internal/categories/storage.go:21-27`, `:57-63`, `internal/empresas/storage.go:50-55` |
| El store de gastos no clampea los límites (el de ingresos sí) | `internal/expenses/storage.go:83-97` vs `internal/incomes/storage.go:109-114` |

**Impacto:** un GET autenticado con `?desplazamiento=999999999999` fuerza a Postgres a recorrer el índice hasta esa posición; con deudores/metas masivos, la respuesta se materializa entera en memoria. No hay fuga entre empresas (siempre acotado por `empresa_id`).

**Fix mínimo (source):** `lte=1000` en el tag de `Desplazamiento`; replicar el clamp defensivo de ingresos en gastos; paginar los cuatro listados sin `LIMIT`.

---

### BAJOS

| ID | Hallazgo | Evidencia | Fix mínimo |
|---|---|---|---|
| L-01 | Límite de contraseña en runes vs. bytes de bcrypt: una contraseña de 72 runes multi-byte (>72 bytes) pasa la validación y bcrypt la rechaza → **500** en vez de 400 | `internal/auth/handler.go:31,41` (`max=72` cuenta runes) → `internal/model/user.go:28` (`bcrypt` rechaza >72 **bytes**) → `internal/auth/handler.go:66-69` (default → 500) | Validar en bytes; mapear `bcrypt.ErrPasswordTooLong` a 400 |
| L-02 | Contraseña en claro retenida en memoria: el tipo `password` guarda el texto en `p.text` para siempre, sin uso | `internal/model/user.go:22-25`, `:33` | Eliminar el campo `text` |
| L-03 | `X-Real-IP` del cliente se acepta sin proxy de confianza → IP falsificable en logs. **No** se usa en decisiones de autorización (verificado). Corrección: chi v5.4.0 guarda la IP en el contexto, no sobrescribe `RemoteAddr` | `internal/intermediario/middleware.go:12` | Configurar CIDRs de proxies de confianza o usar `r.RemoteAddr` |
| L-04 | Swagger UI y `doc.json` servidos sin autenticación, publicando el contrato completo. La URL del doc usa `Addr` (`:8080`) en vez de `EXTERNAL_URL` — fea pero funcional (el comodín `/v1/swagger/*` la sirve igual) | `cmd/application/app.go:119-121`, `:120` | Montar Swagger detrás de auth o tras un flag de entorno |
| L-05 | `mailer` de Resend construye HTML con `fmt.Sprintf` sin escapar — sink latente, **no cableado** (el cableado usa `html/template` correctamente) | `internal/correo/cliente.go:29-35` vs `internal/correo/clienteGmail.go:64-92` | Borrar `cliente.go` o migrarlo a `html/template` |
| L-06 | Unicidad de categorías solo en aplicación (TOCTOU): sin `UNIQUE (empresa_id, nombre)` ni advisory lock | `internal/categories/service.go:92-110`, `:34-42`; `migrations/000001:29-33`, `000007` | Índice único en `(empresa_id, lower(nombre))` + manejar 23505 |
| L-07 | `ErrorSolicitudInvalida` refleja input crudo del usuario (query params de paginación) en el body y en los logs | `internal/errores/errors.go:31-33`; `internal/paginacion/pagination.go:58,66,74,82,89` | Mensajes propios por código de error |
| L-08 | `LeerJSON` decodifica solo el primer valor JSON: un segundo documento o basura trailing se ignora en silencio; sin check de `Content-Type` | `internal/utilidades/json.go:22-30` | Exigir EOF tras el decode; exigir `application/json` |
| L-09 | Detección de duplicados por comparación de texto exacto del error de `lib/pq` → nunca coincide (pq añade ` (23505)`) → duplicados devuelven 500 en vez de 400/409 | `internal/auth/storage.go:91-95` | `errors.As(&pq.Error{})` + `Code == "23505"` |
| L-10 | Log de nivel `Debug` con encoder de colores en producción | `cmd/main.go:60-64` | `InfoLevel` + encoder JSON |
| L-11 | `ObtenerEntero` acepta negativos → `SetMaxOpenConns(-1)` = sin límite (fail-open) | `internal/entorno/env.go:18-30`; `internal/bd/db.go` | Validar `>= 0` |
| L-12 | Patron inconsistente de acceso al contexto: `ObtenerEmpresaDelContexto(r).ID` sin nil-check en ingresos/gastos/deudores/metas (12 call sites), mientras categorías y `goals.Crear` sí lo validan | `internal/incomes/handler.go:30-32`, `internal/expenses/handler.go:30-32`, `internal/debtors/handler.go:47,83,109,128`, `internal/goals/handler.go:80,107,136,159` | Helper único `EmpresaIDDelContexto(r) (uuid.UUID, bool)` |
| L-13 | `EmpresaDelUsuario` mapea **cualquier** error de infra (timeout, DB caída) a **401** en vez de 500 | `internal/intermediario/empresa.go:39-50` | Separar `ErrorNoEncontrado` (404) del resto (500) |
| L-14 | La contraseña en claro nunca se borra del payload tras el hash; el middleware de auth registra el `err` de validación crudo | `internal/auth/handler.go:48`, `internal/intermediario/autenticacion.go:50` | Limpiar el buffer y no registrar el error crudo |
| L-15 | `PATCH /empresas/{id}/{nombre}` toma el nombre de la ruta **sin validación de longitud ni charset** (la creación valida `max=30`; la columna es `VARCHAR(150)`) → un nombre largo produce 500 y se guarda sin sanear | `internal/empresas/handler.go:92-123` vs `:32` | Validar longitud y charset en el handler |
| L-16 | `aud` y `iss` son el mismo valor (`"Tally"`), así que la verificación de audiencia no aporta restricción adicional | `cmd/application/app.go:84-88`; `internal/auth/jwt.go:40-41`; `internal/auth/router.go:23-27` | `aud` distinto y validado |
| L-17 | `internal/correo/cliente.go` (Resend) y la dependencia `resend-go` están sin uso | `grep correo\.` → solo `NuevoClienteGmail` | Eliminar código muerto |

---

## 3. Lo que se revisó y **resultó seguro** (hallazgos refutados)

Esta sección importa tanto como los hallazgos: acota dónde **no** hay problema y justifica la calibración de severidad.

| Control | Resultado |
|---|---|
| **Inyección SQL** | **No existe.** Todas las queries de producción son strings estáticos con `$n` y `database/sql`. Cero `fmt.Sprintf`/concatenación en SQL. El único fragmento dinámico (`goals/storage.go` `date_trunc`) es un allowlist hardcodeado (`day`/`week`/`month`) bound como parámetro. |
| **IDOR cross-tenant** | **No existe.** Doble barrera en todos los módulos: middleware `EmpresaDelUsuario` (`WHERE id=$1 AND user_id=$2` → 404) + predicado `empresa_id` en cada `WHERE` de ingresos/gastos/categorías/deudores/metas/empresas. `empresa_id` **siempre** viene del contexto, nunca del body (el `DisallowUnknownFields` impide smuggle). Cubierto por `tests/integration/tenant_isolation_test.go`. |
| **Categorías globales** | No se pueden modificar ni borrar: `WHERE id=$1 AND empresa_id=$2` nunca matchea `NULL`. Solo lectura y uso por diseño. |
| **Mass assignment de `role`** | No existe: `PayloadCrearUsuario` no tiene campo `role`, el service lo fija explícitamente, `DisallowUnknownFields` rechaza el campo. Único punto de elevación: C-01. |
| **Confusión de algoritmo JWT** | No existe: se exige `*jwt.SigningMethodHMAC` **y** `WithValidMethods(["HS256"])`. `alg:none` y RS→HS están bloqueados. |
| **Rol por claim del token** | El rol **nunca** viene del token: el middleware relee el usuario de la DB por `sub` en cada request. No hay ventana de rol obsoleto. |
| **Hash de contraseñas** | bcrypt `DefaultCost` (10) con salt aleatorio de 16 bytes por hash. Correcto. (Ver L-01 por el límite runes/bytes, y L-02 por la retención en claro.) |
| **Truncamiento de 72 bytes de bcrypt** | No exploitable en Go: `CompareHashAndPassword` usa la key completa; no existen dos contraseñas distintas que comparen igual. |
| **Canje de código transaccional y de un solo uso** | Correcto: `UPDATE … WHERE code=$2 AND redeemed_at IS NULL AND expires_at>now() AND revoked_at IS NULL` dentro de la misma transacción que crea el usuario. Un fallo de canje revierte el INSERT. Un código no se puede canjear dos veces. |
| **Fuga de `password_hash` en respuestas** | No: `json:"-"` y los `SELECT` no incluyen esa columna. |
| **Randomness débil** | No hay `math/rand` en producción. `crypto/rand` es la fuente correcta; el defecto es la longitud (A-02). |
| **SMTP sin TLS / `InsecureSkipVerify`** | No: `mail.WithTLSPolicy(mail.TLSMandatory)` en `smtp.gmail.com:587`. Cero `InsecureSkipVerify` en el repo. |
| **Inyección de cabeceras de correo** | No: el tag `email` del validator rechaza CRLF, y go-mail valida el destinatario. |
| **CORS permisivo / `InsecureSkipVerify`** | No hay CORS en el repo (correcto por defecto), ni `InsecureSkipVerify`. |
| **Tags `validate` rotos (panic)** | No hay ninguno: los 31 tags del repo están bien formados, sin espacios tras la coma. El riesgo documentado en `AGENTS.md` no está presente. |
| **Montos negativos** | No: todos los montos llevan `required,gt=0`. |
| **RLS / defaults con privilegio en la BD** | No hay RLS ni `GRANT`/`REVOKE` (todo el aislamiento es de aplicación). El default del ENUM `role` es `'usuario'` (menor privilegio). |
| **Sinks de archivo / CSV / S3** | No existen: `excel`, `informe` y `feed` son esqueletos sin rutas montadas. |
| **Panic de handler no cubierto** | Cubierto: `middleware.Recoverer` global (salvo goroutines → A-01). |
| **Comparación de hash no constante** | bcrypt usa `subtle.ConstantTimeCompare`. El canal real es la ausencia de bcrypt (M-02). |

---

## 4. Hardening recomendado (no son hallazgos)

1. **Base de datos**: la app se conecta como **superusuario** `postgres` (`docker/docker-compose.yml:43`, `cmd/main.go:35`). Crear un rol de aplicación con DML mínimo y un rol de migraciones separado. Añadir RLS por `empresa_id` como segunda línea de defensa.
2. **Transporte DB**: `sslmode=disable` en todos los defaults y en el compose. Usar `require`/`verify-full` fuera de localhost.
3. **Credenciales en argv**: `docker/entrypoint.sh:5` pasa el DSN (con password) en la línea de comandos → visible en `ps` y `docker inspect`. Usar `.pgpass` o un archivo de secretos.
4. **Secretos por defecto en el código**: `DB_ADDR` con usuario y password hardcodeados (`cmd/main.go:35`). Sin valor por defecto.
5. **`.envrc` con credenciales reales**: `Backend/.envrc` (app-password de Gmail real) y `Backend/docker/.envrc` (`POSTGRES_PASSWORD="admin"`) existen en disco. **No están trackeados por git** (verificado con `git ls-files` y `git log -S`), pero `.gitignore:6` usa el patrón `.envrc` sin slash, que en git matchea cualquier nivel — funciona; en `.dockerignore` el mismo patrón **no** excluye `docker/.envrc` (Docker requiere `**/.envrc`). Usar `**/.envrc` y `**/.env`.
6. **Rotar el app-password de Gmail** presente en `Backend/.envrc` si se(火) usó en un entorno real.
7. **HTTP server**: falta `ReadHeaderTimeout` y `MaxHeaderBytes`; no hay cierre ordenado (SIGTERM → `srv.Shutdown`); las goroutines de correo quedan huérfanas (`internal/clavesAcceso/service.go:84` usa `context.Background()`).
8. **Health check**: no hay `HEALTHCHECK` en el Dockerfile ni endpoint `/health`; el compose solo espera al Postgres.
9. **Cabeceras de seguridad**: no hay `X-Content-Type-Options`, `X-Frame-Options`, `CSP`, `Referrer-Policy`. Añadir `nosniff` y `X-Frame-Options: DENY` (Swagger es embebido y vulnerable a clickjacking).
10. **Auditoría**: no hay registro de quién emitió/reenvió/revocó una clave ni a qué email. `created_by`/`revoked_by` se persisten pero no hay vista de auditoría.
11. **Plan de recuperación de contraseña**: no existe en ninguna parte del repo. Combinado con C-01 (municipal auto-creado), un municipal **no puede** cambiar su propia contraseña (`PATCH /usuarios` exige `VerificarRol(RolUsuario)`) → su credencial es irrecuperable sin tocar la BD.
12. **CI**: las acciones están pineadas por tag, no por SHA (`actions/checkout@v4`, `setup-go@v5`, `codecov-action@v5`). Añadir `govulncheck`/`gosec` y Dependabot.
13. **`go.mod`**: ~200 dependencias indirectas no usadas (árboles de AWS/GCP/Azure/Mongo/Kafka arrastrados por `golang-migrate` y `swag`). `go mod tidy` reduce superficie de supply chain (requiere reescribir `go.mod`/`go.sum`).
14. **Límite de 1 MB en `MaxBytesReader`**: holgado para estos payloads; 64 KB basta.
15. **Duplicación de la normalización de nombres**: `internal/utilidades/normalizarNombre.go` y `internal/categories/service.go:73-87` implementan la misma regla en dos sitios, y solo una se usa.

---

## 5. Lo que requiere validación contra el despliegue real

Estos puntos no se pueden resolver leyendo el repo. Cada uno lista el hecho exacto que falta.

| # | Hecho que falta | Por qué decide |
|---|---|---|
| 1 | Si `JWT_SECRET` está efectivamente definida en el entorno de producción y con qué entropía | Decide si C-02 es explotable tal cual o solo en el despliegue documentado |
| 2 | Si existe un proxy/WAF/IP-allowlist delante de la API que restrinja `POST /v1/autenticacion/municipal` | Decide si C-01 está mitigado en perímetro (no hay control en el repo) |
| 3 | Si hay rate limiting perimetral (ingress, API gateway, CDN) | Decide la viabilidad de A-03 y de la fuerza bruta de A-02 |
| 4 | Si termina TLS en un proxy y qué política de cabeceras aplica | Afecta M-03, L-03, L-04 |
| 5 | Si el despliegue real define `GMAIL_SMTP_*` completos | Decide A-01 (panic) vs M-04 (mock en logs) |
| 6 | Quién accede a los logs y por cuánto tiempo | Amplifica el impacto de A-02 + M-03 + M-04 |
| 7 | Configuración del servidor Postgres en producción (`pg_hba.conf`, backups, cifrado) y si el rol de la app es superusuario | Amplifica cualquier futura inyección |
| 8 | Política de quotas/abuso del proveedor SMTP | Si el relay arbitrario de C-01 se mantiene hasta el baneo de la cuenta |
| 9 | Si el `Frontend/` (hoy vacío) introduce consumo por cookie | Si aparece CSRF al agregar sesión por cookie (hoy el token va en el body, lo cual lo evita) |

---

## 6. Plan de remediación

**Bloque 1 — inmediata (rompe la toma de control)**
1. Cerrar `POST /v1/autenticacion/municipal` → proteger con secreto de bootstrap o mover a CLI/migración. *(C-01)*
2. `JWT_SECRET` obligatorio, ≥32 bytes, sin fallback; añadirlo al compose y `.env.example`; rotar si estuvo expuesto. *(C-02)*

**Bloque 2 — corto plazo (credenciales)**
3. Subir la entropía del código a ≥100 bits, hashearlo en `access_keys`, sacarlo del JSON de respuesta, atarlo al email destinatario. *(A-02)*
4. Rate limiting por IP en los tres endpoints públicos, reutilizando `ErrorLimiteExcedido`. *(A-03)*
5. `WHERE created_by = $2` en `ObtenerPorID` y `Revocar`; no reenviar códigos canjeados/revocados. *(M-01)*
6. Unificar el mensaje de login + bcrypt dummy; no filtrar `err.Error()` de librerías. *(M-02)*
7. Redactar `/claves/revocar/` y `/usuarios/municipal/` del log de acceso; no loguear códigos ni destinatarios. *(M-03, M-04)*

**Bloque 3 — medio plazo (ciclo de vida de sesión)**
8. `jti` + revocación, o `token_version` bumpeada en cada cambio de contraseña; reducir `exp`; logout. *(M-06)*
9. Exigir contraseña actual para cambiar la contraseña. *(M-07)*
10. `recover()` en la goroutine de correo; `return err` en la construcción del cliente SMTP. *(A-01)*
11. Aplicar `plan_expires_at` en el middleware. *(M-05)*

**Bloque 4 — datos y robustez**
12. Separar el `UPDATE` de `password_hash`. *(M-08)*
13. Validar el módulo 11 del RUT en el alta. *(M-09)*
14. Paginar los listados sin `LIMIT`; acotar `desplazamiento`. *(M-10)*
15. Rol de BD dedicado, RLS, `sslmode=require`, credenciales fuera del argv. *(hardening 1-4)*

**Regresión:** añadir a `tests/integration/` los casos que hoy fallarían — municipal sin token debe dar 401/403; login con email inexistente y con contraseña incorrecta deben dar body idéntico; `POST /claves` no debe devolver `code`; `Reenviar`/`Revocar` de una clave ajena debe dar 404.

---

## 7. Método y límites de esta auditoría

**Qué se hizo**
- Reconocimiento del producto, la pila, las 34 rutas (4 públicas, 30 con JWT), los principals, los controles y los sinks.
- Caza por subsistema en paralelo: identidad/JWT, claves y correo, aislamiento multi-tenant, transversal y despliegue.
- Critic de cobertura: armó un mapa de superficies no cubiertas (módulos no montados, migraciones, Docker, CI, arnés de tests, `internal/utilidades`, `internal/entorno`, `internal/bdtx`).
- Verificación local acotada sobre **copia desechable** del repo (`/home/pataparapum/opencode-audit-scratch`), con `GOPROXY=off`: 7 checks que confirman C-01, C-02, A-02, M-01, M-02 y A-01.
- Verificación independiente de 20 afirmaciones por dos verificadores frescos, que confirmaron 18,标记aron 2 como parciales y corrigieron 4 imprecisiones (L-03 sobre `RemoteAddr`, L-04 sobre la UI de Swagger, A-01/M-01 sobre alcance, L-04 sobre stdout/stderr).

**Lo que NO se hizo y sus límites**
- **No se ejecutó la suite de integración contra Postgres.** Requiere `CREATE/DROP DATABASE` en una instancia compartida. Los hallazgos que dependen de comportamiento en DB son: el canje transaccional y de un solo uso, las cascadas, y el aislamiento cross-tenant — los tres están **verificados por source**, no por ejecución.
- **No se probó ningún endpoint desplegado.** No hay contacto con ningún servicio real.
- **No se enviaron correos.** `GMAIL_SMTP_PASSWORD` nunca se exportó.
- **No se modificaron archivos del repo.** Todo el trabajo de verificación local ocurrió sobre una copia fuera del árbol de trabajo; `Backend/` está intacto.
- Los módulos `excel`, `informe` y `feed` no tienen lógica ni rutas: sin superficie de ataque activa, pero sus interfaces (`informe.obtenerTodo(ctx, userID)`, "guardar en S3 por usuario y empresa") fijan un contrato que, si se implementa sin namespacing por empresa, replicaría el aislamiento por `WHERE`. Vale la pena fijar ese contrato antes de que existan endpoints.

**Sobre la cobertura:** ninguna pasada es exhaustiva. El aislamiento de datos de este repo está bien construido y eso reduce el radio de impacto de lo que sí falla — pero los dos hallazgos críticos están en la capa de identidad, que es exactamente donde una sola pasada puede missar el punto: las tres rutas bajo `/v1/autenticacion` se leen como "públicas por diseño" en `internal/auth/router.go:37-41`, y el comentario de `internal/auth/handler.go:37-38` ("crear un municipal no implica canjear una llave de acceso") sugiere que la ausencia de un código de acceso fue una decisión, no un descuido. Lo que no aparece en ninguna decisión: que la creación de un rol administrativo debería estar autenticada.

---

*Auditoría generada con la skill `security-audit`. Ningún archivo del repositorio fue modificado.*
