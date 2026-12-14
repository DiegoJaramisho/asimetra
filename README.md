# Asimetra

Portafolio fotográfico administrable (Laravel for Go + Inertia + React). Landing pública + panel admin para perfil, experiencia, enfoques y mensajes.

## Desarrollo local

```bash
cp .env.example .env
# Genera APP_KEY si hace falta: laravel key:generate  (o go run . key:generate)
# Ajusta DATABASE_URL a tu Postgres local

laravel migrate
laravel db:seed
npm install
npm run build   # o npm run dev en otra terminal
go run .        # o laravel serve / air
```

| Recurso | URL |
| --- | --- |
| Landing | http://localhost:8000 |
| Login / admin | http://localhost:8000/login → http://localhost:8000/admin |
| Cambiar contraseña | http://localhost:8000/admin/password (menú **Contraseña**) |

Credenciales del seeder (cámbialas en producción):

- Correo: `admin@example.com`
- Contraseña: `password`

En local las fotos van a `storage/app/public` (disco). No configures `SUPABASE_*` a menos que quieras probar Storage.

Tipografía: **Otto Attack** (`resources/fonts/otto-attack/`) + **Cormorant Garamond**.

---

## Despliegue gratis: Render + Supabase

El disco de Render free es efímero: las fotos **no** se guardan en el contenedor. En producción usa **Supabase Postgres** + **Supabase Storage** (bucket público).

### 1) Crear proyecto en Supabase

1. Entra en [https://supabase.com](https://supabase.com) y crea un proyecto.
2. Guarda la contraseña de la base de datos.

### 2) Connection string (Postgres + SSL)

1. En Supabase: **Project Settings → Database → Connection string**.
2. Elige el **pooler** (Transaction, puerto **6543**), modo URI.
3. Sustituye la contraseña y asegúrate de tener `sslmode=require`, por ejemplo:

```text
postgres://postgres.XXXX:TU_PASSWORD@aws-0-REGION.pooler.supabase.com:6543/postgres?sslmode=require
```

Ese valor es `DATABASE_URL` en Render.

### 3) Bucket de Storage (fotos)

1. En Supabase: **Storage → New bucket**.
2. Nombre: `portfolio` (o el que pongas en `SUPABASE_STORAGE_BUCKET`).
3. Márcalo como **Public** (las URLs públicas sirven la landing).
4. En **Project Settings → API**:
   - `SUPABASE_URL` = Project URL (`https://XXXX.supabase.co`)
   - `SUPABASE_SERVICE_KEY` = **service_role** (solo servidor; nunca en el frontend ni en commits)

### 4) Repositorio en GitHub

Repo: [https://github.com/DiegoJaramisho/asimetra](https://github.com/DiegoJaramisho/asimetra)

El proyecto incluye `Dockerfile` y `render.yaml`. El build hace `npm ci` + `npm run build` y compila el binario Go.

### 5) Web Service en Render

1. Entra en [https://render.com](https://render.com), conecta tu cuenta de GitHub.
2. **New → Web Service** (o Blueprint con `render.yaml`).
3. Conecta el repo `DiegoJaramisho/asimetra`, rama `main`.
4. Runtime: **Docker** (usa el `Dockerfile` de la raíz).
5. Plan: **Free**.
6. Variables de entorno (Environment):

| Variable | Valor |
| --- | --- |
| `APP_ENV` | `production` |
| `APP_DEBUG` | `false` |
| `APP_URL` | `https://TU-SERVICIO.onrender.com` (ajusta tras el primer deploy) |
| `APP_KEY` | Genera uno (p. ej. `laravel key:generate --show` en local) y pégalo |
| `DATABASE_URL` | Connection string del pooler con `sslmode=require` |
| `SUPABASE_URL` | Project URL de Supabase |
| `SUPABASE_SERVICE_KEY` | Clave `service_role` |
| `SUPABASE_STORAGE_BUCKET` | `portfolio` |
| `SESSION_DRIVER` | `database` |
| `CACHE_STORE` | `database` |
| `QUEUE_CONNECTION` | `database` |
| `FILESYSTEM_DISK` | `local` (las fotos usan Supabase si hay `SUPABASE_*`) |
| `RUN_MIGRATE` | `true` (migra al arrancar) |
| `RUN_SEED` | `true` (solo la primera vez; luego puedes quitarlo) |

Render inyecta `PORT`; el contenedor y el bootstrap lo leen y escuchan en `0.0.0.0`.

### 6) Tras el primer deploy

1. Abre `https://TU-SERVICIO.onrender.com` (la landing).
2. Entra a `/login` con `admin@example.com` / `password`.
3. **Cambia la contraseña del admin** de inmediato: en el panel ve a **Contraseña** (`/admin/password`).
4. En el panel sube foto de perfil y galerías: deben aparecer en el bucket `portfolio` de Supabase, no en el disco de Render.
5. Cuando el seed ya corrió una vez, pon `RUN_SEED=false` (o bórralo) para no re-ejecutar seeds en cada reinicio. El seeder no sobrescribe datos existentes, pero es más limpio dejarlo apagado.
6. Si `RUN_MIGRATE` falló al arrancar, abre el Shell de Render (si está disponible) o un one-off y ejecuta migraciones contra la misma `DATABASE_URL`.

### 7) Checklist de secretos

- Nunca subas `.env`, claves `service_role`, contraseñas de DB ni `APP_KEY` al repo (`.gitignore` ya excluye `.env`).
- Usa solo `.env.example` como plantilla.

---

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
