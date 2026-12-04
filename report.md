# Reporte de normalización de idioma — Backend Tally

**Fecha:** 2026-11-11
**Alcance:** `Backend/` (Go 1.27 + chi + Postgres 16)
**Objetivo:** llevar todo el código, los nombres, los mensajes y el contrato HTTP al español.

---

## 1. Resumen ejecutivo

Se normalizó el backend completo al español: identificadores, mensajes, logs, comentarios, rutas HTTP, query params y documentación Swagger.

| Métrica | Valor |
|---|---|
| Archivos Go modificados | 136 |
| Archivos renombrados (directorios/archivos) | 39 |
| Líneas cambiadas | 5.621 agregadas / 5.587 eliminadas |
| Renombres de identificadores | ~290 |
| Mensajes traducidos | ~60 |
| Aserciones de test actualizadas | ~130 |
| Migraciones modificadas | **0** |
| Archivos en `internal/model` modificados | **0** |
| Líneas de lógica de negocio modificadas | **0** |

**Verificación:** `go vet ./...` limpio, `go test ./...` en verde (12 paquetes + 10 flujos de integración contra PostgreSQL real), `gofmt -l` sin hallazgos.

---

## 2. Reglas aplicadas

### 2.1 Congelado (no se tocó)

| Elemento | Motivo |
|---|---|
| `internal/model/**` (completo: structs, campos y tags JSON) | Es el modelo de la base de datos. Decisión explícita del usuario. |
| `migrations/**` (esquema de BD) | El esquema no se renombra. |
| Tags JSON de los payloads que **crean** un modelo | `PayloadCrearUsuario`, `PayloadCrearMunicipal`, `PayloadEmpresa`, `PayloadCategoria`, `PayloadIngreso`, `PayloadGasto`, `PayloadDeudor`, `PayloadActualizacionDeudor`, `PayloadCrearMeta`, `PayloadActualizarUsuario`, `PayloadCorreo`. |
| Comportamiento, SQL, status codes y estructura de rutas | Solo cambió el *nombre* de los segmentos, nunca su orden ni su cantidad. |

> **Consecuencia aceptada:** el JSON de los modelos sigue mezclando idiomas porque está congelado. `model.Expense` expone `category_id` (inglés) junto a `empresa_id` (español); `model.Income` expone `payment_method` (inglés) junto a `monto`/`descripcion`/`fecha` (español). Para cambiarlos habría que tocar `internal/model`, que quedó fuera de alcance.

### 2.2 Convenciones aplicadas en todo el código

| Rol | Antes (variado) | Ahora (uniforme) |
|---|---|---|
| Interfaz de repositorio | `StoreIncomes`, `CategoriaStore`, `DebtorStorage`, `GoalStorage` | `Repositorio<Entidad>` |
| Struct de persistencia | `StoreIncome`, `StoreCategorie`, `UserStore` | `Almacen<Entidad>` |
| Interfaz de servicio | `ServiceIncomes`, `ServiceCategories` | `IService<Entidad>` |
| Struct de servicio | `IncomeService`, `EntrepriseService` | `Servicio<Entidad>` |
| Handler | `IncomesHandler`, `EmpresasHandler` | `Handler<Entidad>` |
| Constructor | `NewIncomeService`, `NewStoreCategorie` | `Nuevo<Algo>` |
| Verbo de creación | `Create`, `AddIncome` | `Crear` / `Agregar<Entidad>` |
| Verbo de borrado | `Delete`, `BorrarCategoria` | `Eliminar` |
| Verbo de lectura | `Get`, `GetAllIncomes` | `Obtener<Algo>` |
| Verbo de actualización | `Update` | `Actualizar` |
| Error de dominio | `ErrNotFound`, `AlreadyExistError` | `Error<Descripcion>` |

---

## 3. Cambios por módulo

### 3.1 `internal/utilidades` (antes `internal/util`)

Paquete renombrado de `util` a `utilidades`. Archivos renombrados: `contextKey.go` → `claveContexto.go`, `varUtil.go` → `variablesUtil.go`, `goalPeriod.go` → `periodoMeta.go`, `paymentMethod.go` → `metodoPago.go`, `userRole.go` → `rolUsuario.go`, `rutFormat.go` → `formatoRUT.go`.

| Antes | Ahora |
|---|---|
| `GetUserFromContext` | `ObtenerUsuarioDelContexto` |
| `GetEmpresaFromContext` | `ObtenerEmpresaDelContexto` |
| `UserCtx` / `EmpresaCtx` | `ContextoUsuario` / `ContextoEmpresa` |
| `userKey` / `empresaKey` | `claveUsuario` / `claveEmpresa` |
| `ErrNotFound` | `ErrorNoEncontrado` |
| `ErrConflict` | `ErrorConflicto` |
| `ErrUnauthorized` | `ErrorNoAutorizado` |
| `WriteJson` / `WriteJSONError` | `EscribirJSON` / `EscribirErrorJSON` |
| `ReadJSON` / `ReadJSONAndValidate` | `LeerJSON` / `LeerJSONYValidar` |
| `JsonResponse` | `RespuestaJSON` |
| `Validate` | `Validador` |
| `QueryTimeoutDuration` | `DuracionTimeoutConsulta` |
| `MiddlewareAuth` | `MiddlewareAutenticacion` |
| `UserRole` / `UserRoleUsuario` / `UserRoleMunicipal` | `RolUsuarioTipo` / `RolUsuario` / `RolMunicipal` |
| `GoalPeriod` / `GoalPeriodDia` / … | `PeriodoMeta` / `PeriodoMetaDia` / … |
| `PaymentMethod` / `PaymentMethodDebito` / … | `MetodoPago` / `MetodoPagoDebito` / … |

**Mensajes:**
- `"resource not found"` → `"recurso no encontrado"`
- `"resources already exists"` → `"el recurso ya existe"`
- `"Credenciales invalidas o inexistentes"` → `"credenciales inválidas o inexistentes"`

**Envelope de respuesta:** `{"data": ...}` → **`{"datos": ...}`** (el error sigue siendo `{"error": ...}`, idéntico en español).

---

### 3.2 `internal/errores` (antes `internal/error`, paquete `errorhandler`)

| Antes | Ahora |
|---|---|
| `ErrorsResponse` | `RespuestaErrores` |
| `NewErrorResponse` | `NuevaRespuestaErrores` |
| `InternalServerError` | `ErrorInterno` |
| `BadRequestResponse` | `ErrorSolicitudInvalida` |
| `NotFoundResponse` | `ErrorNoEncontrado` |
| `UnauthorizedErrorResponse` | `ErrorNoAutorizado` |
| `ForbiddenResponse` | `ErrorProhibido` |
| `ConflictResponse` | `ErrorConflicto` |
| `UnauthorizedBasicErrorResponse` | `ErrorNoAutorizadoBasico` |
| `RateLimitExceededResponse` | `ErrorLimiteExcedido` |

**Mensajes (ahora todos en español, antes todos en inglés):**
- `"the server encountered a problem"` → `"el servidor encontró un problema"`
- `"forbidden"` → `"prohibido"`
- `"not found"` → `"no encontrado"`
- `"unauthorized"` → `"no autorizado"`
- `"rate limit exceeded, retry after: "` → `"límite de peticiones excedido, reintentar después de: "`

> **Impacto en el cliente:** antes un 404 devolvía `{"error":"not found"}` y un 400 devolvía `{"error":"La categoría ya existe"}`. Ahora ambos son en español.

---

### 3.3 `internal/categories`

| Antes | Ahora |
|---|---|
| `CategoriaStore` | `RepositorioCategorias` |
| `CategorieService` | `ServicioCategorias` |
| `StoreCategorie` | `AlmacenCategorias` |
| `CategoriesHandler` | `HandlerCategorias` |
| `ServiceCategories` | `IServiceCategorias` |
| `NewStoreCategorie` | `NuevoAlmacenCategorias` |
| `NewCategorieService` | `NuevoServicioCategorias` |
| `NewCategoriesHandler` | `NuevoHandlerCategorias` |
| `GetCategorias` | `ObtenerCategorias` |
| `GetCategoriasPorEmpresa` | `ObtenerCategoriasPorEmpresa` |
| `GetCategoriasVisibles` | `ObtenerCategoriasVisibles` |
| `Create` | `Crear` |
| `CategoriaPayload` | `PayloadCategoria` |
| `AlreadyExistError` | `ErrorCategoriaDuplicada` |

**Mensajes:** `"Categoria %v eliminada"` → `"Categoría %v eliminada"` (acentuación).

**Tags JSON:** `json:"nombre"` intacto (payload de creación). Rutas: `/categorias`.

---

### 3.4 `internal/incomes`

| Antes | Ahora |
|---|---|
| `StoreIncomes` | `RepositorioIngresos` |
| `IncomeService` | `ServicioIngresos` |
| `StoreIncome` | `AlmacenIngresos` |
| `IncomesHandler` | `HandlerIngresos` |
| `ServiceIncomes` | `IServiceIngresos` |
| `AddIncome` | `AgregarIngreso` |
| `DeleteIncome` | `EliminarIngreso` |
| `GetAllIncomesOfEmpresa` | `ObtenerIngresosDeEmpresa` |
| `GetIncomesOfUser` | `ObtenerIngresosDeEmpresa` |
| `CategoryExists` | `CategoriaExiste` |
| `IncomePayload` | `PayloadIngreso` |
| `NewStorage` | `NuevoAlmacenIngresos` |

**Mensajes:** `"income eliminado"` → `"ingreso eliminado"`.

**Corrección de nombre engañoso:** `GetIncomesOfUser` sugería datos de usuario, pero devuelve datos de empresa. Ahora se llama igual que su equivalente en gastos.

**Comentario:** `"Añade un nuveo income"` → `"Añade un nuevo ingreso"` (typo + término inglés).

**Tags JSON:** `json:"monto"`, `json:"descripcion"`, `json:"payment_method"`, `json:"category_id"` intactos. Ruta: `/ingresos`, path param `{ingresoID}`.

---

### 3.5 `internal/expenses`

| Antes | Ahora |
|---|---|
| `StoreExpenses` | `RepositorioGastos` |
| `ExpenseService` | `ServicioGastos` |
| `StoreExpense` | `AlmacenGastos` |
| `ExpensesHandler` | `HandlerGastos` |
| `ServiceExpenses` | `IServiceGastos` |
| `AddExpense` | `AgregarGasto` |
| `DeleteExpense` | `EliminarGasto` |
| `GetAllExpensesOfEmpresa` / `GetExpensesOfEmpresa` | `ObtenerGastosDeEmpresa` |
| `CategoryExists` | `CategoriaExiste` |
| `ExpensePayload` | `PayloadGasto` |
| `Create` | `Crear` |

**Mensajes:** `"expense eliminado"` → `"gasto eliminado"`. Ruta: `/gastos`, path param `{gastoID}`.

---

### 3.6 `internal/debtors`

| Antes | Ahora |
|---|---|
| `DebtorStorage` | `RepositorioDeudores` |
| `DebtorService` | `ServicioDeudores` |
| `StoreDebtor` | `AlmacenDeudores` |
| `DebtorsHandler` | `HandlerDeudores` |
| `ServiceDebtors` | `IServiceDeudores` |
| `PaidDebtor` | `MarcarDeudorPagado` |
| `GetDebtorsOfEmpresa` | `ObtenerDeudoresDeEmpresa` |
| `GetDebtors` / `GetDebtor` | `ObtenerDeudores` / `ObtenerDeudor` |
| `DebtorPayload` | `PayloadDeudor` |
| `UpdatePayload` | `PayloadActualizacionDeudor` |
| `Create` / `Update` | `Crear` / `Actualizar` |

**Mensajes:** `"debtorID invalido"` → `"deudorID inválido"`. Rutas: `/deudas`, path param `{deudorID}`, sufijo `/pagada`.

---

### 3.7 `internal/goals`

| Antes | Ahora |
|---|---|
| `GoalStorage` | `RepositorioMetas` |
| `GoalService` | `ServicioMetas` |
| `StoreGoal` | `AlmacenMetas` |
| `GoalsHandler` | `HandlerMetas` |
| `ServiceGoals` | `IServiceMetas` |
| `CreateGoal` / `createGoal` | `CrearMeta` |
| `DeleteGoal` | `EliminarMeta` |
| `GetGoalState` | `ObtenerEstadoMeta` |
| `GetGoal` / `getGoal` | `ObtenerMeta` |
| `GetGoals` / `getGoals` | `ObtenerMetas` |
| `GetIncomesTotalByPeriod` | `ObtenerTotalIngresosPorPeriodo` |
| `dateTruncUnit` | `unidadDateTrunc` |
| `CreateGoalPayload` | `PayloadCrearMeta` |
| `GoalState` | `EstadoMeta` |
| `Monto_meta` (campo Go) | `MontoMeta` |

**Mensajes:**
- `"Objetivo eliminado"` → `"Meta eliminada"` (el dominio es "meta", no "objetivo")
- `"not Empresa ID in the request"` → `"no hay ID de empresa en la solicitud"`
- `"el goal %s tiene monto_meta inválido"` → `"la meta %s tiene un monto_meta inválido"`
- `"goalID invalido"` → `"metaID inválido"`

**Rutas:** `/metas`, path param `{metaID}`, sufijo `/estado`.

---

### 3.8 `internal/users`

| Antes | Ahora |
|---|---|
| `StoreUser` | `RepositorioUsuarios` |
| `UserService` | `ServicioUsuarios` |
| `UserStore` | `AlmacenUsuarios` |
| `UsersHandler` | `HandlerUsuarios` |
| `ServiceUsers` | `IServiceUsuarios` |
| `GetByRut` | `ObtenerPorRUT` |
| `GetByID` | `ObtenerPorID` |
| `UpdateUserPayload` | `PayloadActualizarUsuario` |
| `Name` (campo Go) | `Nombre` |
| `Update` / `Delete` | `Actualizar` / `Eliminar` |

**Mensajes:**
- `"a user with that email already exists"` → `"ya existe un usuario con ese correo"`
- `"a user with that username already exists"` → `"ya existe un usuario con ese nombre de usuario"`
- `"a user with that rut already exists"` → `"ya existe un usuario con ese RUT"`
- `"Usuario actualizado con exito"` → `"Usuario actualizado con éxito"`

**Nota:** el tag JSON `json:"nombre"` se mantiene. El mensaje de error del validador ahora dice `'PayloadActualizarUsuario.Nombre'` en vez de `'UpdateUserPayload.Name'` — se actualizaron los asserts correspondientes.

**Ruta:** `/usuarios`.

---

### 3.9 `internal/empresas`

| Antes | Ahora |
|---|---|
| `StoreEmpresas` | `RepositorioEmpresas` |
| `EmpresaService` | `ServicioEmpresas` |
| `StoreEmpresa` | `AlmacenEmpresas` |
| `EmpresasHandler` | `HandlerEmpresas` |
| `ServiceEmpresas` | `IServiceEmpresas` |
| `empresaPayload` | `PayloadEmpresa` |
| `Nombre_empresa` (campo Go) | `NombreEmpresa` |
| `user_id` (campo Go) | `userID` |
| `GetEmpresas` | `ObtenerEmpresas` |
| `Create` | `Crear` |

**Mensajes:** `"Nombre acualizado"` → `"Nombre actualizado"` (typo).

**Cuidado aplicado:** el campo Go `user_id` se renombró, pero la **columna SQL `user_id` no se tocó** (verificado con `git diff` sobre el SQL: 0 diferencias).

---

### 3.10 `internal/auth`

| Antes | Ahora |
|---|---|
| `AuthStore` | `RepositorioAuth` |
| `AuthService` | `ServicioAuth` |
| `StoreAuth` | `AlmacenAuth` |
| `AuthHandler` | `HandlerAuth` |
| `ServiceAuth` | `IServiceAuth` |
| `Redeemer` | `Canjeador` |
| `RegisterUser` | `RegistrarUsuario` |
| `RegisterHandler` | `Registrar` |
| `CreateMunicipal` | `CrearMunicipal` |
| `CreateUserPayload` | `PayloadCrearUsuario` |
| `CreateMunicipalPayload` | `PayloadCrearMunicipal` |
| `LoginUserPayload` | `PayloadInicioSesion` |
| `createToken` | `crearToken` |
| `setExpire` | `establecerVencimiento` |
| `GetByEmail` / `GetByID` | `ObtenerPorEmail` / `ObtenerPorID` |
| `GenerateToken` / `ValidateToken` | `GenerarToken` / `ValidarToken` |
| `Name` (campo Go) | `Nombre` |

**Mensajes:**
- `"error al general el token"` → `"error al generar el token"` (typo)
- `"unexpected signing method %v"` → `"método de firma inesperado %v"`

**Rutas:** `/autenticacion`, `/autenticacion/inicio-sesion`, `/autenticacion/municipal`.

---

### 3.11 `internal/clavesAcceso` (antes `internal/accessKeys`, paquete `accesskeys`)

| Antes | Ahora |
|---|---|
| `AccessKeyStore` | `RepositorioClavesAcceso` |
| `AccessKeyService` | `ServicioClavesAcceso` |
| `StoreAccessKey` | `AlmacenClavesAcceso` |
| `AccessKeysHandler` | `HandlerClavesAcceso` |
| `ServiceAccessKey` | `IServiceClavesAcceso` |
| `IssueForUser` | `EmitirParaUsuario` |
| `Resend` | `Reenviar` |
| `RevokePremature` / `Revoke` | `Revocar` |
| `Redeem` | `Canjear` |
| `RevokeCodeData` / `RevokeBy` | `DatosCodigoRevocacion` / `RevocadoPor` |
| `EmailPayload` | `PayloadCorreo` |
| `ErrNotRedeemable` | `ErrorCodigoNoCanjeable` |

**Mensajes:**
- `"The code can't be Redeemed"` → `"El código no se puede canjear"`
- `"Codigo desabilitado"` → `"Código deshabilitado"`
- `"have to be a code"` → `"debe ser un código"`
- `"canjeando access key: %w"` → `"canjeando la clave de acceso: %w"`
- `"error enviando correo de actvación"` → `"error enviando correo de activación"` (typo)

**Rutas:** `/claves`, `/claves/IDAcceso/{claveID}`, `/claves/revocar/{codigo}`.

---

### 3.12 `internal/intermediario` (antes `internal/middleware`)

| Antes | Ahora |
|---|---|
| `AuthMiddleware` | `MiddlewareAutenticacion` |
| `NewAuthMiddleware` | `NuevoMiddlewareAutenticacion` |
| `AuthTokenMiddleware` | `MiddlewareTokenAutenticacion` |
| `CheckOwnership` | `VerificarRol` |
| `UserFinder` / `EmpresaFinder` | `BuscadorUsuario` / `BuscadorEmpresa` |
| `EmpresaMiddleware` | `MiddlewareEmpresa` |
| `NewEmpresaMiddleware` | `NuevoMiddlewareEmpresa` |
| `EmpresaOfUser` | `EmpresaDelUsuario` |
| `GlobalMiddlewares` | `MiddlewaresGlobales` |
| `authMiddleware.go` / `empresaMiddleware.go` | `autenticacion.go` / `empresa.go` |

**Mensajes:**
- `"Authorization header is missing"` → `"falta el encabezado Authorization"`
- `"authorization header is malformed"` → `"el encabezado Authorization está mal formado"`
- `"invalid token claims"` → `"claims del token inválidos"`
- `"sub claim missing or invalid"` → `"falta el claim sub o es inválido"`

---

### 3.13 `internal/correo` (antes `internal/email`)

| Antes | Ahora |
|---|---|
| `Newclient` | `NuevoCliente` |
| `NewGmailClient` / `GmailClient` | `NuevoClienteGmail` / `ClienteGmail` |
| `client.go` / `gmailClient.go` | `cliente.go` / `clienteGmail.go` |

**Comentario:** `"una alternativa parece posbible"` → `"posible"` (typo).

---

### 3.14 `internal/paginacion` (antes `internal/pagination`)

| Antes | Ahora |
|---|---|
| `IncomePaginationQuery` | `ConsultaPaginacionIngresos` |
| `NewIncomePaginationQuery` | `NuevaConsultaPaginacionIngresos` |
| `DefaultLimit` / `MaxLimit` | `LimitePorDefecto` / `LimiteMaximo` |
| `Limit` / `Offset` (campos) | `Limite` / `Desplazamiento` |
| `Since` / `Until` (campos) | `Desde` / `Hasta` |

**Query params (contrato HTTP):**

| Antes | Ahora |
|---|---|
| `?limit=` | `?limite=` |
| `?offset=` | `?desplazamiento=` |
| `?since=` | `?desde=` |
| `?until=` | `?hasta=` |
| `?category_id=` | `?categoria_id=` |

**Mensajes:** `"limit inválido"` → `"limite inválido"`, `"offset inválido"` → `"desplazamiento inválido"`, `"since inválido"` → `"desde inválido"`, `"until inválido"` → `"hasta inválido"`, `"category_id inválido"` → `"categoria_id inválido"`.

**Comentario:** `"Also es el tope"` → `"Además es el tope"` (palabra en inglés incrustada).

---

### 3.15 `internal/bd`, `internal/bdtx`, `internal/entorno`

| Antes | Ahora |
|---|---|
| `internal/db` (paquete `db`) | `internal/bd` (paquete `bd`) |
| `db.New` | `bd.Nuevo` |
| `internal/dbtx` (paquete `dbtx`) | `internal/bdtx` (paquete `bdtx`) |
| `internal/env` (paquete `env`) | `internal/entorno` (paquete `entorno`) |
| `env.GetString` / `GetInt` / `GetBool` | `entorno.ObtenerCadena` / `ObtenerEntero` / `ObtenerBooleano` |

---

### 3.16 `internal/informe` (antes `internal/feed`)

| Antes | Ahora |
|---|---|
| `ServiceFeed` | `IServiceInforme` |
| `FeedHandler` | `HandlerInforme` |
| `NewServiceHandler` | `NuevoHandlerInforme` |
| `getAll` | `obtenerTodo` |
| `getAllOfOneEmpress` | `obtenerTodoDeUnaEmpresa` |

> Este módulo tenía cambios sin commitear del usuario. Se conservaron tal cual (solo se renombraron los identificadores; la lógica y los TODOs no se tocaron).

---

### 3.17 `cmd/`

| Antes | Ahora |
|---|---|
| `Config.Db` | `Config.BD` |
| `DbConfig` | `ConfigBD` |
| `JwtConfig` | `ConfigJWT` |
| `EmailConfig` | `ConfigCorreo` |
| `Config.ApiURL` | `Config.URLAPI` |
| `emailMock` / `NewMockSender` | `remitenteSimulado` / `NuevoRemitenteSimulado` |

**Logs:**
- `"Server has started at http://localhost/"` → `"El servidor se inició en http://localhost/"`
- `"SMTP conectado con email"` → `"SMTP conectado con el correo"`
- `"Api key no configurada - usando mock de envío de correos"` → `"Clave de API no configurada - se usará el mock de envío de correos"`

---

## 4. Contrato HTTP: tabla de rutas

### Antes → Después

| Antes | Después |
|---|---|
| `POST /v1/auth` | `POST /v1/autenticacion` |
| `POST /v1/auth/login` | `POST /v1/autenticacion/inicio-sesion` |
| `POST /v1/auth/municipal` | `POST /v1/autenticacion/municipal` |
| `/v1/app/*` | `/v1/aplicacion/*` |
| `PATCH,DELETE /v1/app/users` | `PATCH,DELETE /v1/aplicacion/usuarios` |
| `GET /v1/app/users/municipal/{rut}` | `GET /v1/aplicacion/usuarios/municipal/{rut}` |
| `POST /v1/app/key` | `POST /v1/aplicacion/claves` |
| `POST /v1/app/key/AccessID/{keyID}` | `POST /v1/aplicacion/claves/IDAcceso/{claveID}` |
| `POST /v1/app/key/revoke/{code}` | `POST /v1/aplicacion/claves/revocar/{codigo}` |
| `/v1/app/empresas` | `/v1/aplicacion/empresas` |
| `…/empresas/{empresaID}/incomes` | `…/empresas/{empresaID}/ingresos` |
| `…/empresas/{empresaID}/expenses` | `…/empresas/{empresaID}/gastos` |
| `…/empresas/{empresaID}/categories` | `…/empresas/{empresaID}/categorias` |
| `…/empresas/{empresaID}/goal` | `…/empresas/{empresaID}/metas` |
| `…/empresas/{empresaID}/debtors` | `…/empresas/{empresaID}/deudas` |
| `…/empresas/{empresaID}/debtors/{deudorID}/paid` | `…/empresas/{empresaID}/deudas/{deudorID}/pagada` |
| `…/empresas/{empresaID}/goal/{metaID}/state` | `…/empresas/{empresaID}/metas/{metaID}/estado` |

**Path params renombrados:** `incomeID`→`ingresoID`, `expenseID`→`gastoID`, `debtorID`→`deudorID`, `goalID`→`metaID`, `keyID`→`claveID`, `code`→`codigo`. `empresaID`, `categoriaID`, `nombre` y `rut` ya estaban en español.

**Body de respuesta:** `{"data": ...}` → `{"datos": ...}`. Errores: `{"error": ...}` (sin cambios).

---

## 5. Swagger

Regenerado con `go tool task gen-docs` (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`).

**Tags:** `AccessKeys`→`ClavesAcceso`, `Auth`→`Autenticacion`, `Categories`→`Categorias`, `Debtors`→`Deudas`, `Empresas`→`Empresas`, `Expenses`→`Gastos`, `Goals`→`Metas`, `Incomes`→`Ingresos`, `Users`→`Usuarios`.

**Correcciones de documentación rotas (no son lógica, solo docs):**

| # | Corrección |
|---|---|
| 1 | `{object} error` (tipo inexistente → schema vacío `{}`) reemplazado por `{object} map[string]string` en `auth` y `users`. |
| 2 | `POST /aplicacion/empresas` declaraba `@Success 200`; el handler devuelve `201`. Corregido a `201`. |
| 3 | Eliminada la anotación `POST /aplicacion/usuarios/exchange/{code}`: **la ruta no existe en ningún router**. |
| 4 | Descripciones actualizadas: `{"data": ...}` → `{"datos": ...}`, vocabulario de "objetivo" → "meta", acentos corregidos (`erróneo`, `inválido`, `código`). |
| 5 | Query params de paginación documentados con los nombres nuevos (`limite`, `desplazamiento`, `desde`, `hasta`, `categoria_id`). |

---

## 6. Tests

### 6.1 Actualizados por renombre

| Motivo | Alcance |
|---|---|
| Nombres de métodos del mock (`.On("Create")` → `.On("Crear")`, etc.) | 9 paquetes |
| Nombres de tipos de mock (`StoreIncomesMock` → `RepositorioIngresosMock`) | 9 paquetes |
| Nombres de struct de test (`ServiceUsersMock` → `IServiceUsuariosMock`) | `users`, `debtors`, `empresas`, `clavesAcceso` |
| Mensajes esperados en español | ~130 asserts |
| Nombres de payload embebidos en el mensaje del validador (`'UpdateUserPayload.Name'` → `'PayloadActualizarUsuario.Nombre'`) | `auth`, `users`, `categories`, `debtors`, `goals`, `empresas`, `accesskeys` |
| URLs de las rutas renombradas | 10 flujos de integración + `testutil` |
| Envelope `{"data"}` → `{"datos"}` | 32 constantes + `testutil/client.go` + `testutil/fixtures.go` |

### 6.2 `testutil`

- `DecodeData` ahora parsea `{"datos": ...}`.
- El router de `testutil/env.go` replica el de producción: se actualizó `/app` → `/aplicacion`.
- `EmpresaPath` se mantiene (ya era español).

### 6.3 Resultado

```
ok  internal/auth          ok  internal/expenses      ok  internal/utilidades
ok  internal/categories    ok  internal/goals         ok  tests/integration
ok  internal/clavesAcceso  ok  internal/incomes
ok  internal/debtors       ok  internal/paginacion
ok  internal/empresas      ok  internal/users
```

**10 flujos de integración, 189 subtests, todos en verde contra PostgreSQL real.**

---

## 7. Documentación

| Archivo | Cambio |
|---|---|
| `Backend/AGENTS.md` | Nombres de paquetes, símbolos, rutas, query params y mensajes actualizados. Se eliminó la nota obsoleta que decía que `internal/auth/swagger.go` no estaba formateado (ya lo estaba). |
| `Backend/tests/report.md` | Rutas, mensajes esperados y referencias a bugs/discrepancias actualizados. La fila de la discrepancia #4 (`POST /app/users/exchange/{code}`) se actualizó a "Ya no documentado". |
| `Backend/docs/*` | Regenerado con `go tool task gen-docs`. |

---

## 8. Verificaciones realizadas

| Verificación | Resultado |
|---|---|
| `go build ./...` | OK |
| `go vet ./...` | Sin hallazgos |
| `go test ./...` (con PostgreSQL) | Todo en verde |
| `gofmt -l .` | Sin hallazgos |
| `git diff` sobre el SQL de los 9 stores | **0 diferencias** en las sentencias SQL |
| `git diff --stat -- internal/model/` | **0 archivos** (congelado) |
| `git diff --stat -- migrations/` | **0 archivos** (congelado) |
| `git diff --stat -- internal/model/` | **0 archivos** (congelado) |

### 8.1 Verificación específica del SQL congelado

Como el sed de renombres tocó en un momento las columnas `user_id` dentro de las queries de `internal/empresas/storage.go`, se comparó el SQL de los 9 stores contra `HEAD` con normalización de mayúsculas y espacios:

```
OK  internal/clavesAcceso/storage.go
OK  internal/categories/storage.go
OK  internal/empresas/storage.go
```

Los 6 stores restantes (`incomes`, `expenses`, `debtors`, `goals`, `users`, `auth`) mostraron diferencias **únicamente en nombres de funciones Go** (`DeleteIncome` → `EliminarIngreso`, `setExpire` → `establecerVencimiento`, etc.), nunca en el SQL. Verificado con `git diff` sobre las líneas `SELECT`/`INSERT`/`UPDATE`/`DELETE`/`WHERE`/`SET`: sin cambios.

---

## 9. Lo que quedó en inglés (y por qué)

| Elemento | Motivo |
|---|---|
| `json:"payment_method"`, `json:"category_id"`, `json:"user_id"`, `json:"empresa_id"`, `json:"nombre_empresa"`, `json:"plan_expires_at"`, `json:"created_at"`… | Tags JSON de `internal/model`: **congelados**. |
| Tablas `users`, `categories`, `incomes`, `expenses`, `debtors`, `goals`, `access_keys` y columnas `email`, `password_hash`, `role`, `created_at`… | Esquema de base de datos: **congelado**. |
| Tipos de `internal/model`: `User`, `Income`, `Expense`, `Debtor`, `Goal`, `AccessKey`, `PaymentMethod`, `GoalPeriod`, `UserRole`, `Categorie` | Paquete `internal/model`: **congelado**. |
| `payment_method`, `user_role`, `goal_period` (nombres de ENUM) | Esquema de BD: **congelado**. Sus *valores* sí están en español (`debito`, `usuario`, `dia`…). |
| `store`, `service`, `handler`, `payload`, `swagger`, `mocks` | Términos técnicosaccepted en el argot de Go; se conservaron en comentarios. |
| `Bearer`, `Authorization`, `sub`, `exp`, `nbf`, `iss`, `aud`, `Content-Type`, `Retry-After`, `WWW-Authenticate` | Cabeceras y claims de JWT: son literales de protocolo. |
| `email`, `password`, `code`, `rut` (valores JSON de `PayloadCorreo`, `PayloadCrearUsuario`) | Tags JSON de payloads de creación: **congelados**. |

---

## 10. Breaking changes para el consumidor

El frontend (`Frontend/`) está vacío, así que no hay consumidor que romper. Si existiera, tendría que actualizar:

1. **Prefijo de rutas**: `/v1/app` → `/v1/aplicacion`, `/v1/auth` → `/v1/autenticacion`.
2. **Segmentos de recurso**: `/incomes`→`/ingresos`, `/expenses`→`/gastos`, `/categories`→`/categorias`, `/debtors`→`/deudas`, `/goal`→`/metas`, `/users`→`/usuarios`, `/key`→`/claves`.
3. **Envelope de respuesta**: `{"data": ...}` → `{"datos": ...}`.
4. **Query params de paginación**: `limit`→`limite`, `offset`→`desplazamiento`, `since`→`desde`, `until`→`hasta`, `category_id`→`categoria_id`.
5. **Path params**: `incomeID`→`ingresoID`, `expenseID`→`gastoID`, `debtorID`→`deudorID`, `goalID`→`metaID`, `keyID`→`claveID`.
6. **Mensajes de error**: ahora todos en español.

---

## 11. Módulo por módulo: orden de ejecución

El trabajo se hizo en 5 fases, verificando `go build` + `go test ./...` al cierre de cada una, y **sin avanzar de módulo hasta que el anterior quedaba en verde**.

| Fase | Contenido | Estado al cierre |
|---|---|---|
| 0 | `internal/utilidades`, `internal/errores` | Verde |
| 1 | `categories`, `incomes`, `expenses`, `debtors`, `goals`, `users`, `empresas`, `auth`, `clavesAcceso` | Verde |
| 2 | `bd`, `bdtx`, `entorno`, `intermediario`, `correo`, `paginacion`, `informe`, `cmd/` | Verde |
| 3 | Contrato HTTP: rutas, path params, envelopes, query params | Verde |
| 4 | `AGENTS.md`, `tests/report.md`, Swagger | Verde |
| 5 | Este `report.md` | Verde |

---

## 12. Comandos de verificación

```bash
cd Backend

go build ./...
go vet ./...
go tool task test                 # vet + go test -race -cover ./...
go tool task test-cover
gofmt -l .                        # sin salida
GOPROXY=off go test -v ./tests/integration/...
```

Requiere PostgreSQL para los tests de integración. Sin `TEST_DB_ADDR`, la suite crea y dropea su propia base efímera.
