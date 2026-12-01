# Tally — Frontend

App móvil de Tally para emprendedores informales y para el personal municipal. Está construida con **React Native + Expo** (Expo Router) y **TypeScript**, y se conecta a la API REST del backend (Go) mediante HTTP + JSON con token JWT.

## Funcionalidades

| Historia | Funcionalidad | Módulo del frontend |
| 001, 002 | Crear cuenta en 2 pasos (datos + activación con clave municipal de un solo uso) y registro del emprendimiento | `features/auth`, `features/empresa` |
| 010 | Inicio de sesión con sesión persistente y cifrada | `features/auth` |
| 011 | Recuperación de contraseña por código enviado al correo | `features/auth` |
| 003 | Categorías predeterminadas y personalizadas (crear, editar, ordenar), separadas por ingreso y egreso | `features/categorias` |
| 004, 012 | Registro rápido de ingresos y egresos (monto, categoría, método de pago), edición y eliminación | `features/movimientos` |
| 005 | Historial con filtros por semana, mes y año, y exportación a Excel (.xlsx) | `features/movimientos`, `features/registros` |
| 006 | Dashboard con gráficos de torta y barras, por categoría o por fecha, con comparación con el período anterior | `features/dashboard` |
| 007 | Meta de venta con barra de progreso | `features/metas` |
| 008 | Pagos pendientes con fecha de compromiso, cambio a "pagado" y recordatorios | `features/pendientes`, `features/notificaciones` |
| 009 | Panel municipal: emitir, reenviar y revocar claves de activación, sin acceso a datos financieros | `features/municipal` |

## Requisitos

- Node.js (versión LTS) y npm.
- La app **Expo Go** en el celular, o un emulador de Android o iOS.
- El **backend en ejecución** (ver el `README.md` de la raíz del repositorio para levantarlo con Docker).
- El celular y el computador deben estar en la misma red WiFi.

## Cómo ejecutar

1. Entrar a la carpeta del frontend e instalar las dependencias:

```bash
cd Frontend
npm install
```

2. Crear el archivo `.env.local` dentro de `Frontend/` con la dirección del backend. Se debe usar la **IP local del computador** (no `localhost`, porque el celular no la entiende):

```
EXPO_PUBLIC_API_URL=http://<IP-DEL-COMPUTADOR>:8080/v1
```

   En Windows, la IP se obtiene con `ipconfig` (dirección IPv4 del adaptador WiFi). El puerto debe coincidir con el definido en el `.env` del backend. Este archivo no se sube al repositorio.

3. Iniciar la app:

```bash
npx expo start
```

4. Escanear el código QR con **Expo Go**.

Otros comandos disponibles: `npm run android`, `npm run ios`, `npm run web`, `npm run lint` y `npx tsc --noEmit` (verificación de tipos).

> **Notificaciones:** los recordatorios son notificaciones locales programadas por el propio celular. En **Expo Go** esta función no está disponible (el resto de la app funciona con normalidad); requiere una app instalada (development build o APK).

## Arquitectura

El frontend usa una **arquitectura modular por funcionalidad**, con la misma idea que el backend (`Backend/internal/`): cada módulo de negocio tiene su propia carpeta.

```
src/
├── app/          Rutas (pantallas). Cada archivo es una pantalla (Expo Router).
│   └── (tabs)/       Pestañas: inicio, dashboard, registros y configuración
├── features/     Módulos de negocio
│   ├── auth/            Registro, login, activación con clave municipal, recuperar contraseña y sesión
│   ├── empresa/         Emprendimiento del usuario
│   ├── categorias/      Categorías de movimientos
│   ├── movimientos/     Ingresos y egresos, historial y exportación a Excel
│   ├── dashboard/       Gráficos y resumen por período
│   ├── metas/           Meta de venta mensual
│   ├── pendientes/      Pagos pendientes
│   ├── notificaciones/  Recordatorios locales
│   ├── municipal/       Panel de claves de activación
│   └── registros/       Pantalla de registros (movimientos y pendientes)
└── shared/       Código compartido por todos los módulos
    ├── api/          Cliente HTTP (cliente.ts) y todas las rutas de la API (rutas.ts)
    ├── components/   Componentes de interfaz reutilizables (Boton, CampoTexto, ModalFlotante…)
    ├── theme/        Colores, fuentes y sombras
    ├── utils/        Funciones de apoyo (RUT, fechas, formato, Excel, almacenamiento local)
    └── mocks/        Datos de prueba (solo se usan en desarrollo)
```

**Flujo de una petición:** pantalla → servicio del módulo (por ejemplo `movimientos.service.ts`) → `shared/api/cliente.ts`, que agrega el token JWT, aplica un tiempo máximo de espera de 15 segundos y traduce los errores del backend a mensajes en español.

**Seguridad en el dispositivo:** el token y el rol de la sesión se guardan cifrados con `expo-secure-store`. Las pantallas privadas quedan bloqueadas sin sesión.

**Regla para ubicar un archivo nuevo:**
- ¿Es una pantalla? → `app/`
- ¿Pertenece a un módulo de negocio? → `features/<modulo>/`
- ¿Lo usan varios módulos? → `shared/`

### Relación con los módulos del backend

| Frontend | Backend (`Backend/internal/`) | Historias |
|---|---|---|
| `features/auth` | `auth`, `users`, `clavesAcceso` | 001, 002, 010, 011 |
| `features/empresa` | `empresas` | 002 |
| `features/categorias` | `categories` | 003 |
| `features/movimientos` | `incomes`, `expenses` | 004, 005, 012 |
| `features/dashboard` | `incomes`, `expenses`, `categories` | 006 |
| `features/metas` | `goals` | 007 |
| `features/pendientes` | `debtors` | 008 |
| `features/municipal` | `clavesAcceso`, `users` | 009 |

## Convenciones

- **Colores, fuentes y sombras** se toman siempre de `shared/theme`. No se escriben códigos de color directamente en las pantallas.
- **Rutas de la API:** todas se definen en `shared/api/rutas.ts`. Si el backend cambia una ruta, solo se edita ese archivo.
- **Montos de dinero:** números enteros en pesos chilenos (CLP no usa decimales), igual que el backend.
- **Validaciones:** el RUT, el correo y la contraseña se validan en la app y también en la API, con los mismos límites.
- **Datos de prueba:** `shared/mocks/datosPrueba.ts` usa `__DEV__`, por lo que en la app final los formularios aparecen vacíos.
- **Preferencias locales** (orden y colores de categorías, avisos) se guardan en archivos JSON de la carpeta privada de la app (`shared/utils/almacen.ts`).

## Tecnologías

React Native 0.86, Expo SDK 57, Expo Router, TypeScript, `expo-secure-store`, `expo-notifications`, `expo-file-system`, `expo-sharing`, `react-native-svg` (gráficos) y `xlsx-js-style` (exportación a Excel).
