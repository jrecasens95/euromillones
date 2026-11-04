# Euromillones

Aplicación web para consultar, mantener y analizar históricos de sorteos de Euromillones. El proyecto combina una API en Go con una interfaz en React para visualizar estadísticas, explorar sorteos guardados y generar combinaciones con distintas estrategias.

> Este proyecto tiene fines educativos, estadísticos e informativos. No garantiza resultados ni debe interpretarse como recomendación de juego, inversión o participación en sorteos.

## Características

- Dashboard con resumen del histórico, último sorteo, números frecuentes y números retrasados.
- Consulta pública y CRUD administrativo autenticado de sorteos.
- Estadísticas de frecuencias, posiciones, retrasos y pares frecuentes.
- Generador de combinaciones con estrategias configurables.
- Frontend SPA con React, Vite, React Query, React Router, Tailwind CSS y Radix UI.
- Backend REST con Go y Fiber.
- Persistencia en PostgreSQL con importación idempotente del histórico JSON.

## Stack

| Capa | Tecnología |
| --- | --- |
| Frontend | React 18, Vite, TypeScript, Tailwind CSS, Radix UI |
| Estado remoto | TanStack React Query |
| Backend | Go, Fiber |
| Persistencia | PostgreSQL |
| Monorepo | npm workspaces/scripts por aplicación |

## Estructura

```text
.
├── apps
│   ├── api
│   │   ├── cmd/server
│   │   ├── data
│   │   └── internal
│   └── web
│       └── src
├── packages
├── package.json
└── README.md
```

## Requisitos

- Go 1.23 o superior.
- Node.js 18 o superior.
- npm.
- PostgreSQL 15 o superior, instalado localmente o como servicio externo.

## Puesta En Marcha

API y frontend se ejecutan de forma independiente desde el `Makefile` de la raíz. En una terminal prepara y arranca la API:

```bash
make backend-env
make backend-deps
make backend-migrate
make backend-dev
```

Antes de migrar, configura en `apps/api/.env` una instancia PostgreSQL ya disponible, las credenciales administrativas y `LOTERIAS_API_KEY`.

En otra terminal prepara y arranca el frontend:

```bash
make frontend-env
make frontend-deps
make frontend-dev
```

Puedes consultar todos los comandos desde la raíz:

```bash
make help
```

Por defecto, la API escucha en `http://localhost:4000` y el frontend de Vite en `http://localhost:5173`.

## Comandos De Desarrollo

### Backend

| Comando | Descripción |
| --- | --- |
| `make backend-env` | Crea `apps/api/.env` desde el ejemplo. |
| `make backend-deps` | Descarga las dependencias Go. |
| `make backend-dev` | Arranca únicamente la API. |
| `make backend-migrate` | Migra el esquema, importa el histórico y asegura el administrador. |
| `make backend-lint` / `make backend-format` | Comprueba o aplica formato y ejecuta `go vet`. |
| `make backend-test` / `make backend-build` | Ejecuta tests o compila la API. |
| `make backend-check` | Ejecuta todas las comprobaciones del backend. |

### Frontend

| Comando | Descripción |
| --- | --- |
| `make frontend-env` | Crea `apps/web/.env` desde el ejemplo. |
| `make frontend-deps` | Instala las dependencias npm. |
| `make frontend-dev` | Arranca únicamente Vite. |
| `make frontend-lint` / `make frontend-build` | Comprueba TypeScript o compila el frontend. |
| `make frontend-check` | Ejecuta todas las comprobaciones del frontend. |

Los agregados `make deps`, `make lint`, `make build` y `make check` operan sobre ambos proyectos sin arrancarlos juntos.

## Variables De Entorno

### API

| Variable | Valor por defecto | Descripción |
| --- | --- | --- |
| `PORT` | `4000` | Puerto del servidor HTTP. |
| `DATABASE_URL` | — | Conexión PostgreSQL. Obligatoria. |
| `DRAWS_DATA_DIR` | `data` | Directorio con los archivos JSON de sorteos. |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | Orígenes permitidos para llamadas desde navegador, separados por comas. También se aceptan `FRONTEND_URL`, `PUBLIC_FRONTEND_URL` o `VERCEL_URL` como alias. |
| `ADMIN_EMAIL` | — | Correo del administrador inicial. |
| `ADMIN_PASSWORD` | — | Contraseña inicial, con un mínimo de 12 caracteres. |
| `COOKIE_SECURE` | `true` | Usa cookies HTTPS y `SameSite=None`; debe ser `false` solo en desarrollo HTTP local. |
| `LOTERIAS_API_KEY` | — | Clave privada para consultar Loterías API desde el backend. |
| `LOTERIAS_API_URL` | `https://api.loteriasapi.com/api/v1` | URL base del proveedor de resultados. |

Ejemplo:

```bash
cd apps/api
DATABASE_URL=postgres://... ADMIN_EMAIL=admin@example.com ADMIN_PASSWORD='...' CORS_ALLOWED_ORIGINS=https://euromillones-pied.vercel.app PORT=4000 go run ./cmd/server
```

En Railway, define `CORS_ALLOWED_ORIGINS=https://euromillones-pied.vercel.app` en el servicio de la API y redepliega. Si usas solo el dominio sin protocolo, por ejemplo `euromillones-pied.vercel.app`, la API lo normaliza a `https://euromillones-pied.vercel.app`.

### Frontend

| Variable | Valor por defecto | Descripción |
| --- | --- | --- |
| `VITE_API_URL` | `http://localhost:4000` | URL base de la API. |

Ejemplo:

```bash
cd apps/web
VITE_API_URL=http://localhost:4000 npm run dev
```

## Datos Y Administración

PostgreSQL es la fuente de verdad. Al arrancar, la API crea las tablas necesarias, crea el administrador inicial si no existe e importa los sorteos ausentes desde `apps/api/data`. Esta importación es idempotente y conserva los cambios hechos desde el backoffice.

El backoffice está disponible en `/admin`. La contraseña solo se valida en el backend y la sesión se guarda en una cookie `HttpOnly`; nunca debe exponerse en variables `VITE_*`.

El botón **Sincronizar sorteos** consulta desde el último sorteo almacenado hasta la fecha actual, pagina los resultados y añade únicamente los ausentes. La clave de Loterías API permanece en el backend y esta operación usa las mismas protecciones administrativas que crear, editar y borrar.

La profundidad histórica disponible depende del plan contratado en Loterías API. Si el último sorteo local queda fuera de ese periodo, el proveedor rechazará el rango y el backoffice mostrará el error sin modificar la base de datos.

En producción, sirve frontend y API bajo el mismo sitio (por ejemplo, `app.example.com` y `api.example.com`) para que los navegadores no bloqueen la cookie administrativa como cookie de terceros.

Los archivos JSON anuales siguen siendo la fuente del histórico inicial. Cada archivo se nombra con el año correspondiente, por ejemplo `2024.json`.

Formato base:

```json
[
  {
    "sorteo": 1,
    "fecha": "2-ene",
    "numeros": [10, 18, 21, 33, 45],
    "estrellas": [3, 8]
  }
]
```

El cargador acepta fechas con mes numérico o abreviaturas en español, con o sin año explícito. Algunos históricos incluyen sorteos de frontera de año, por ejemplo `"sorteo": "2016/001"`.

### Actualización Automática

El repositorio incluye una GitHub Action que puede añadir el último sorteo automáticamente los martes y viernes por la noche. La action ejecuta el comando Go `apps/api/cmd/update-draws`, consulta el último resultado de Euromillones y, si todavía no existe en `apps/api/data/<año>.json`, lo añade y crea un commit.

Para activarla en GitHub, crea el secret `LOTERIAS_API_KEY` en `Settings > Secrets and variables > Actions`. El endpoint usado por defecto es `https://api.loteriasapi.com/api/v1/results/euromillones/latest`.

También puedes probar el script en local desde `apps/api`:

```bash
LOTERIAS_API_KEY=tu_api_key go run ./cmd/update-draws
```

Para validar el flujo sin llamar a la API externa, usa un fixture local:

```bash
go run ./cmd/update-draws -fixture ./latest-example.json -dry-run
```

## API REST

Todas las rutas cuelgan de `/api`.

| Método | Ruta | Descripción |
| --- | --- | --- |
| `GET` | `/draws` | Lista sorteos paginados. |
| `GET` | `/draws/:id` | Obtiene un sorteo por ID. |
| `POST` | `/auth/login` | Inicia una sesión administrativa. |
| `GET` | `/auth/me` | Devuelve el usuario autenticado. |
| `POST` | `/admin/draws` | Crea un sorteo (solo administrador). |
| `PUT` | `/admin/draws/:id` | Actualiza un sorteo (solo administrador). |
| `DELETE` | `/admin/draws/:id` | Elimina un sorteo (solo administrador). |
| `POST` | `/admin/draws/sync` | Sincroniza sorteos ausentes desde Loterías API (solo administrador). |
| `POST` | `/admin/logout` | Cierra la sesión administrativa. |
| `GET` | `/stats/dashboard` | Resumen general del histórico. |
| `GET` | `/stats/frequencies` | Frecuencias de números y estrellas. |
| `GET` | `/stats/positions` | Frecuencia por posición. |
| `GET` | `/stats/hot-cold` | Números calientes y fríos. |
| `GET` | `/stats/delays` | Retrasos por número. |
| `GET` | `/stats/pairs` | Pares frecuentes. |
| `POST` | `/generate` | Genera combinaciones. |

## Aviso Legal

Este proyecto se publica únicamente con fines educativos, estadísticos e informativos. Los datos, análisis, estadísticas y combinaciones generadas se ofrecen a título orientativo y no constituyen asesoramiento, recomendación de juego ni garantía de acierto o beneficio.

El uso de esta aplicación y de la información que contiene queda bajo la exclusiva responsabilidad de cada usuario. El autor no se hace responsable de decisiones tomadas a partir del proyecto, de pérdidas económicas, errores en los datos, resultados no obtenidos ni de cualquier otro daño directo o indirecto derivado de su uso.

La participación en juegos de azar debe realizarse siempre de forma responsable y conforme a la normativa aplicable en cada jurisdicción.

## Desarrollo

Ejecuta todas las comprobaciones de la API desde la raíz:

```bash
make backend-check
```

Y las del frontend:

```bash
make frontend-check
```

## Licencia

Este proyecto se distribuye bajo la licencia MIT. Consulta el archivo [LICENSE](LICENSE) para más detalles.
