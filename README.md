# Mulyo Go

The official application skeleton for the [Mulyo Go Framework](https://github.com/mulyo-go/framework) — an expressive, modular HMVC web framework for Go with Laravel-inspired developer experience.

## Quick Start (Zero-Config SQLite)

1. Copy `.env.example` to `.env` (already pre-configured with pure-Go SQLite at `storage/database.sqlite`):
   ```bash
   cp .env.example .env
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the development server:
   ```bash
   go run . serve
   # or with hot-reload (requires Air / mulyo-go CLI):
   mulyo-go dev
   ```

4. Open `http://localhost:8080` in your browser.
   - Pending migrations (`users`, `products`) and demo seed data run automatically on first startup in `APP_ENV=local`.

## Included First-Install Sample

- **Authentication** (`/auth/login`, `/auth/register`, `/auth/logout`):
  - Web Session guard (`auth.Attempt`, `auth.Login`, `auth.Logout`, `auth.Require`)
  - CSRF protection (`@csrf`), server-side validation, flash messages, and bcrypt password hashing
  - Seeded demo account:
    - **Email**: `admin@mulyo-go.local`
    - **Password**: `password`
- **Products CRUD & Server-Side DataTable** (`/sample/product`):
  - Protected by `ProductController.Middlewares()` (`auth.Require("/auth/login")`)
  - Powered by `helper.NewDataTable` on SQLite (`POST /sample/product/data-table`) with search, category & status filters, sorting, pagination, and Create/Edit/Delete modal CRUD.

## Directory Structure

```text
├── app/
│   ├── Console/                # Custom Artisan CLI commands
│   └── Http/Controllers/       # BaseController
├── bootstrap/                  # Application wiring, auto-migrate/seed & static handlers
├── config/
│   └── registry/               # Controller auto-dispatcher registration
├── database/
│   ├── migrations/             # Schema migrations (users, products)
│   └── seeders/                # DemoSeeder (admin user + 12 sample products)
├── Module/                     # HMVC feature modules (Controller, Model, View)
│   ├── Auth/                   # Login, Register, Logout
│   ├── Home/                   # Welcome page
│   └── Sample/                 # Products CRUD & Server-Side DataTable
├── routes/                     # Custom web.go & api.go routes
├── storage/                    # SQLite database, logs & runtime uploads
├── Template/                   # Shared GBR Blade layouts & error pages
├── Web/Public/                 # Static assets (CSS, JS, images)
├── embed.go                    # embed.FS bindings for single-binary builds
└── main.go                     # Entrypoint
```

## Common CLI Commands

```bash
go run . doctor
go run . route:list
go run . migrate
go run . db:seed --class=DemoSeeder
go run . make:module Blog
go run . make:controller PostController -m Blog --resource
go run . make:model Post -m Blog -t posts -mig
```
