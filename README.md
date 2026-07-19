# dotnet-data-tool

Database migration and seed data management for .NET EF Core.

**dotnet-data-tool** simplifies database management in .NET projects by providing a unified CLI for migrations, seed data, and fake data generation.

## Features

- **Migrations**: Add, apply, rollback, and script migrations
- **Seeding**: Environment-specific seed data (dev/staging/prod)
- **Fake data**: Generate realistic test data based on your models
- **Multi-DB**: Supports MySQL, PostgreSQL, SQL Server
- **Fast**: Direct database operations without EF Core overhead when possible

## Installation

```
go install github.com/jeandw2018/dotnet-data-tool@latest
```

## Quick Start

```bash
# Add a new migration
dotnet-data-tool migrate add InitialCreate --name InitialCreate

# Apply pending migrations
dotnet-data-tool migrate apply

# Seed development database
dotnet-data-tool seed development

# Generate 100 fake records for Users table
dotnet-data-tool fake Users --count 100
```

## Commands

### `migrate`

| Action | Description |
|--------|-------------|
| `add` | Create a new migration (`--name` required) |
| `apply` | Apply all pending migrations |
| `rollback` | Rollback the last migration |
| `list` | Show all migrations |
| `script` | Generate SQL script |

### `seed`

`dotnet-data-tool seed [environment] [--file path]`

Seed database with data from SQL files organized by environment.

### `fake`

`dotnet-data-tool fake <table> [--count N]`

Generate and insert realistic fake data. Detects column types from your model.

## Configuration

Create a `.dotnet-data-tool.yaml` in your project root:

```yaml
connection_string: "Server=localhost;Database=MyDb;..."
provider: mysql  # or postgresql, sqlserver
seed_path: "./seed"
migrations_path: "./Migrations"
```

## License

MIT (c) jeandw2018
