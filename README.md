# go-sql-filler

A powerful command-line tool that introspects database schemas and fills them with realistic test data while respecting all constraints and relationships.

## Features

- 🔍 **Automatic Schema Introspection** - Reads your database schema automatically
- 🎯 **Smart Data Generation** - Intelligently generates realistic data based on column names and types
- 🔗 **Relationship Aware** - Handles foreign keys, unique constraints, and complex dependencies
- 🔄 **Topological Sorting** - Fills tables in the correct order based on dependencies
- 📊 **Progress Tracking** - Real-time progress bars with ETA
- 🗃️ **Batch Operations** - Efficient batch inserts for large datasets
- 💾 **Transaction Support** - Optional transaction wrapping for atomic operations
- 🧹 **Table Purging** - Clean existing data before filling
- 🎲 **Multiple Generators** - Primitives, semantic data (emails, names, addresses), foreign keys, and more

## Supported Databases

- ✅ PostgreSQL
- ✅ MySQL

## Installation

```bash
go install github.com/humamfauzi/go-sql-filler/cmd/go-sql-filler@latest
```

Or build from source:

```bash
git clone https://github.com/humamfauzi/go-sql-filler.git
cd go-sql-filler
go build -o go-sql-filler ./cmd/go-sql-filler
```

## Quick Start

### 1. Generate Schema Code

Introspect your database and generate Go code:

```bash
go-sql-filler generate \
  --dsn "postgres://user:pass@localhost/mydb" \
  --output ./schema
```

This creates Go files in `./schema/localhost_mydb/` with generators for each table.

### 2. Use Generated Code

Import the generated schema in your Go program:

```go
package main

import (
    "context"
    "database/sql"
    "log"

    "github.com/humamfauzi/go-sql-filler/internal/filler"
    schema "path/to/generated/schema/localhost_mydb"
    
    _ "github.com/lib/pq"
)

func main() {
    // Connect to database
    db, err := sql.Open("postgres", "postgres://user:pass@localhost/mydb")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Configure filler
    config := filler.Config{
        Transaction:   true,  // Use transaction
        Purge:         true,  // Truncate tables first
        BatchSize:     500,   // Rows per batch
        UniqueRetries: 5,     // Retries for unique violations
        Verbose:       true,  // Show detailed output
    }

    // Create filler
    f := filler.NewFiller(db, config)

    // Get table generators in dependency order
    generators := schema.TableGenerators()

    // Fill database
    ctx := context.Background()
    if err := f.Fill(ctx, generators); err != nil {
        log.Fatal(err)
    }

    log.Println("✓ Database filled successfully!")
}
```

## How It Works

```mermaid
flowchart TD
    Start([Start]) --> Connect[Connect to Database]
    Connect --> Introspect[Introspect Schema]
    
    Introspect --> ReadTables[Read Tables & Columns]
    ReadTables --> ReadConstraints[Read Constraints<br/>PK, FK, Unique]
    ReadConstraints --> BuildGraph[Build Dependency Graph]
    
    BuildGraph --> TopoSort[Topological Sort<br/>Order by Dependencies]
    TopoSort --> CircularCheck{Circular<br/>Dependencies?}
    CircularCheck -->|Yes| Error1[Error: Cycle Detected]
    CircularCheck -->|No| GenerateCode[Generate Go Code]
    
    GenerateCode --> CreateFiles[Create Table Files<br/>with Generators]
    CreateFiles --> SmartMapping[Smart Type Mapping<br/>email → EmailGenerator<br/>int → IntGenerator]
    SmartMapping --> CreateLoader[Create loader.go<br/>TableGenerators()]
    
    CreateLoader --> UseGenerated[Use Generated Code<br/>in Your Program]
    
    UseGenerated --> LoadGenerators[Load Table Generators]
    LoadGenerators --> StartFill[Start Filling Process]
    
    StartFill --> Transaction{Transaction<br/>Enabled?}
    Transaction -->|Yes| BeginTx[Begin Transaction]
    Transaction -->|No| NormalMode[Normal Mode]
    
    BeginTx --> PurgeCheck{Purge<br/>Enabled?}
    NormalMode --> PurgeCheck
    
    PurgeCheck -->|Yes| Truncate[TRUNCATE Tables<br/>in Reverse Order]
    PurgeCheck -->|No| SetupFK[Setup FK Generators]
    Truncate --> SetupFK
    
    SetupFK --> LoadFKValues[Load Valid FK Values<br/>from Parent Tables]
    LoadFKValues --> ValidateFK{Sufficient<br/>FK Values?}
    ValidateFK -->|No| Error2[Error: Insufficient Parent Data]
    ValidateFK -->|Yes| FillLoop[Fill Tables Loop]
    
    FillLoop --> NextTable{Next Table?}
    NextTable -->|Yes| GenerateRows[Generate Rows<br/>Call Generators]
    NextTable -->|No| CommitCheck
    
    GenerateRows --> BatchCheck{Batch Full?}
    BatchCheck -->|Yes| InsertBatch[INSERT Batch]
    BatchCheck -->|No| GenerateRows
    
    InsertBatch --> UniqueError{Unique<br/>Violation?}
    UniqueError -->|Yes| RetryCheck{Retries<br/>Left?}
    RetryCheck -->|Yes| Regenerate[Regenerate Row]
    RetryCheck -->|No| Error3[Error: Too Many Retries]
    Regenerate --> BatchCheck
    
    UniqueError -->|No| UpdateProgress[Update Progress Bar]
    UpdateProgress --> FillLoop
    
    CommitCheck{Transaction?}
    CommitCheck -->|Yes| Commit[Commit Transaction]
    CommitCheck -->|No| Done
    Commit --> Done([Done: Database Filled!])
    
    Error1 --> End([End with Error])
    Error2 --> End
    Error3 --> RollbackCheck{Transaction?}
    RollbackCheck -->|Yes| Rollback[Rollback]
    RollbackCheck -->|No| End
    Rollback --> End
    
    style Start fill:#90EE90
    style Done fill:#90EE90
    style Error1 fill:#FFB6C6
    style Error2 fill:#FFB6C6
    style Error3 fill:#FFB6C6
    style End fill:#FFB6C6
    style GenerateCode fill:#87CEEB
    style FillLoop fill:#FFE4B5
    style InsertBatch fill:#DDA0DD
```

## Architecture Overview

```mermaid
graph TB
    subgraph "CLI Layer"
        CLI[go-sql-filler CLI]
        GenCmd[generate command]
        FillCmd[fill command]
    end
    
    subgraph "Introspection Layer"
        Intro[Introspector Interface]
        PG[PostgreSQL Introspector]
        MySQL[MySQL Introspector]
        Topo[Topology Sorter]
    end
    
    subgraph "Code Generation Layer"
        CodeGen[Code Generator]
        Template[Go Templates]
        TypeMap[Smart Type Mapper]
    end
    
    subgraph "Generator Layer"
        GenInterface[Generator Interface]
        Primitives[Primitive Generators<br/>Int, String, Bool, etc.]
        Semantic[Semantic Generators<br/>Email, Phone, Name, etc.]
        FK[Foreign Key Generator]
        Seq[Sequence Generator]
    end
    
    subgraph "Filler Layer"
        Filler[Filler Engine]
        Progress[Progress Tracker]
        Batch[Batch Inserter]
        Validate[Constraint Validator]
    end
    
    subgraph "Generated Code"
        Schema[Schema Package]
        Tables[Table Structs]
        Loader[loader.go]
    end
    
    subgraph "Database"
        DB[(Database)]
    end
    
    CLI --> GenCmd
    CLI --> FillCmd
    
    GenCmd --> Intro
    Intro --> PG
    Intro --> MySQL
    Intro --> Topo
    
    PG --> DB
    MySQL --> DB
    
    Topo --> CodeGen
    CodeGen --> Template
    CodeGen --> TypeMap
    
    TypeMap --> GenInterface
    
    CodeGen --> Schema
    Schema --> Tables
    Schema --> Loader
    
    FillCmd --> Loader
    Loader --> Tables
    Tables --> GenInterface
    
    GenInterface --> Primitives
    GenInterface --> Semantic
    GenInterface --> FK
    GenInterface --> Seq
    
    Loader --> Filler
    Filler --> Progress
    Filler --> Batch
    Filler --> Validate
    
    FK --> DB
    Batch --> DB
    Validate --> DB
    
    style CLI fill:#E1F5FF
    style GenInterface fill:#FFE4B5
    style Filler fill:#DDA0DD
    style Schema fill:#90EE90
    style DB fill:#FFD700
```

## Data Flow

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Introspector
    participant Database
    participant CodeGen
    participant GeneratedCode
    participant Filler
    
    User->>CLI: generate --dsn "postgres://..."
    CLI->>Database: Connect
    Database-->>CLI: Connected
    
    CLI->>Introspector: IntrospectSchema()
    Introspector->>Database: SELECT tables, columns
    Database-->>Introspector: Schema metadata
    Introspector->>Database: SELECT foreign keys
    Database-->>Introspector: FK relationships
    Introspector->>Database: SELECT constraints
    Database-->>Introspector: Unique constraints
    
    Introspector-->>CLI: Schema object
    CLI->>CodeGen: Generate(schema)
    
    CodeGen->>CodeGen: Map column types<br/>to generators
    CodeGen->>CodeGen: Topological sort
    CodeGen->>GeneratedCode: Write table_gen.go files
    CodeGen->>GeneratedCode: Write loader.go
    
    CodeGen-->>CLI: Success
    CLI-->>User: ✓ Generated at ./schema/
    
    Note over User,Filler: Later: User runs their program
    
    User->>GeneratedCode: import schema
    User->>GeneratedCode: schema.TableGenerators()
    GeneratedCode-->>User: []TableGenerator
    
    User->>Filler: Fill(ctx, generators)
    Filler->>Database: BEGIN TRANSACTION
    Filler->>Database: TRUNCATE tables (if purge)
    
    loop For each table
        Filler->>GeneratedCode: Get generators
        loop For each row
            Filler->>GeneratedCode: generator.Generate()
            GeneratedCode->>Database: SELECT FK values (if needed)
            Database-->>GeneratedCode: Valid FK pool
            GeneratedCode-->>Filler: Generated value
        end
        Filler->>Database: INSERT batch
        Database-->>Filler: Success/UniqueViolation
        alt Unique violation
            Filler->>Filler: Retry with new values
        end
    end
    
    Filler->>Database: COMMIT TRANSACTION
    Database-->>Filler: Success
    Filler-->>User: ✓ Database filled!
```

## Command Reference

### generate

Introspect database schema and generate Go code.

```bash
go-sql-filler generate [flags]
```

**Flags:**
- `--dsn` (required) - Database connection string
- `--output` (default: `./schema`) - Output directory for generated files
- `--tables` - Specific tables to generate (comma-separated)
- `--exclude-tables` - Tables to exclude (comma-separated)

**Examples:**

```bash
# PostgreSQL
go-sql-filler generate --dsn "postgres://user:pass@localhost/mydb"

# MySQL
go-sql-filler generate --dsn "mysql://root:pass@localhost:3306/mydb"

# Specific tables only
go-sql-filler generate --dsn "postgres://..." --tables users,orders,products

# Exclude certain tables
go-sql-filler generate --dsn "postgres://..." --exclude-tables logs,temp_data
```

### fill

Fill database with test data (Currently shows implementation guidance).

```bash
go-sql-filler fill [flags]
```

**Flags:**
- `--config` - Path to generated schema directory
- `--dsn` - Database connection string
- `--transaction` - Use database transaction
- `--purge` - Truncate tables before filling
- `--batch-size` (default: 500) - Number of rows per batch
- `--unique-retries` (default: 5) - Retries for unique violations
- `--verbose` - Enable verbose output
- `--no-progress` - Disable progress bars

## Smart Type Mapping

The code generator intelligently maps database columns to appropriate generators:

### By Column Name (Semantic)

| Column Name Pattern | Generator | Example Data |
|---------------------|-----------|--------------|
| `email`, `*_email` | EmailGenerator | `john.doe@example.com` |
| `phone`, `*_phone` | PhoneGenerator | `+1-555-0123` |
| `name`, `*_name` | NameGenerator | `John Doe` |
| `username`, `login` | UsernameGenerator | `johndoe123` |
| `url`, `website` | URLGenerator | `https://example.com` |
| `address`, `*_address` | AddressGenerator | `123 Main St, Apt 4B` |
| `city` | CityGenerator | `New York` |
| `country` | CountryGenerator | `United States` |
| `company` | CompanyGenerator | `Acme Corp` |
| `ip`, `ip_address` | IPv4Generator | `192.168.1.1` |
| `description`, `bio` | TextGenerator | `Lorem ipsum dolor...` |

### By Data Type (Primitive)

| Data Type | Generator | Example Data |
|-----------|-----------|--------------|
| `INT`, `BIGINT`, `SMALLINT` | IntGenerator | `42` |
| `FLOAT`, `DOUBLE`, `DECIMAL` | FloatGenerator | `3.14159` |
| `BOOL`, `BOOLEAN` | BoolGenerator | `true` |
| `VARCHAR`, `TEXT`, `CHAR` | StringGenerator | `random_string_123` |
| `TIMESTAMP`, `DATE`, `DATETIME` | DateTimeGenerator | `2024-01-15 10:30:00` |
| `UUID` | UUIDGenerator | `550e8400-e29b-41d4-a716-446655440000` |
| `JSON`, `JSONB` | JSONGenerator | `{"key": "value"}` |
| `ENUM` | EnumGenerator | `active` (from enum values) |

### By Constraint

| Constraint | Generator | Behavior |
|------------|-----------|----------|
| Foreign Key | ForeignKeyGenerator | Selects valid values from parent table |
| Primary Key (Serial/Auto) | SequenceGenerator | Disabled (lets DB handle it) |
| Unique | Any generator | Tracks generated values, retries on collision |

## Configuration

### Filler Config

```go
type Config struct {
    // Use database transaction (wraps entire fill operation)
    Transaction bool
    
    // Truncate tables before filling (in reverse dependency order)
    Purge bool
    
    // Number of rows to insert per batch (default: 500)
    BatchSize int
    
    // Number of retry attempts for unique constraint violations (default: 5)
    UniqueRetries int
    
    // Enable verbose logging
    Verbose bool
    
    // Disable progress bars
    NoProgress bool
}
```

### Foreign Key Generator Behavior

The ForeignKeyGenerator intelligently handles nullable foreign keys:

```go
// If parent table has 4 values and FK is nullable:
// The generator treats NULL as the 5th value
// Distribution: ~20% null, ~20% each of 4 FK values

// Non-nullable FK:
// Evenly distributes among available parent values
```

### Unique Constraint Handling

When a unique constraint violation occurs:

1. Track the generated value in memory
2. Regenerate a new value
3. Retry up to `UniqueRetries` times (default: 5)
4. If all retries fail, error out with detailed context

## Generated Code Structure

After running `generate`, you'll have:

```
schema/
└── localhost_mydb/
    ├── users_gen.go          # Users table generator
    ├── orders_gen.go         # Orders table generator
    ├── products_gen.go       # Products table generator
    └── loader.go             # Loader with TableGenerators()
```

### Example Generated File

```go
package localhost_mydb

import "github.com/humamfauzi/go-sql-filler/pkg/generator"

type UsersTable struct {
    IDGen       generator.Generator
    EmailGen    generator.Generator
    NameGen     generator.Generator
    CreatedAtGen generator.Generator
}

func (t *UsersTable) TableName() string {
    return "users"
}

func (t *UsersTable) RowCount() int {
    return 100 // Configurable
}

func (t *UsersTable) Columns() []string {
    return []string{"id", "email", "name", "created_at"}
}

func (t *UsersTable) Generators() []generator.Generator {
    if t.IDGen == nil {
        t.IDGen = generator.NewSequenceGenerator(false) // Disabled for serial
    }
    if t.EmailGen == nil {
        t.EmailGen = generator.NewEmailGenerator()
    }
    if t.NameGen == nil {
        t.NameGen = generator.NewNameGenerator()
    }
    if t.CreatedAtGen == nil {
        t.CreatedAtGen = generator.NewDateTimeGenerator()
    }
    return []generator.Generator{
        t.IDGen,
        t.EmailGen,
        t.NameGen,
        t.CreatedAtGen,
    }
}
```

## Advanced Usage

### Custom Generator Configuration

Modify generated files to customize generator behavior:

```go
// In users_gen.go
func (t *UsersTable) Generators() []generator.Generator {
    if t.EmailGen == nil {
        t.EmailGen = generator.NewEmailGenerator()
    }
    
    // Customize: Use specific domain for emails
    if emailGen, ok := t.EmailGen.(*generator.EmailGenerator); ok {
        emailGen.SetDomain("mycompany.com")
    }
    
    return []generator.Generator{...}
}
```

### Adjust Row Counts

```go
func (t *UsersTable) RowCount() int {
    return 10000 // Generate 10,000 users instead of default 100
}
```

### Handle Self-Referential Foreign Keys

For tables with self-referencing FKs (e.g., `parent_id` in a categories table):

```go
func (t *CategoriesTable) Generators() []generator.Generator {
    if t.ParentIDGen == nil {
        // Set up FK generator with nullable=true for root categories
        t.ParentIDGen = generator.NewForeignKeyGenerator(
            db, "categories", "id", true, // nullable
            generator.FKStrategyRandom,
        )
    }
    return []generator.Generator{...}
}
```

## Error Handling

The tool provides detailed error messages with context:

```
Error [constraint]: Unique constraint violation after 5 retries

Details:
  • table: users
  • column: email
  • last_value: john.doe@example.com

Cause: pq: duplicate key value violates unique constraint "users_email_key"

Suggestions:
  • Increase the number of unique retries (--unique-retries flag)
  • Reduce the row count if hitting unique constraints
  • Ensure parent tables have sufficient data for foreign keys
  • Consider making nullable columns if appropriate
```

## Limitations

### Current Limitations

1. **Fill Command** - The `fill` command requires dynamic loading of generated Go code, which is not yet implemented. Use the programmatic approach instead.

2. **Self-Referential FKs** - Topological sort skips self-referential foreign keys. You may need to manually adjust generated code for complex hierarchies.

3. **Complex Constraints** - CHECK constraints and custom validation rules are not automatically detected or enforced.

4. **Large Datasets** - Generating millions of rows may require memory optimization and streaming approaches.

### Planned Features

- [ ] Dynamic schema loading for fill command
- [ ] CHECK constraint detection
- [ ] Custom generator plugins
- [ ] YAML-based configuration files
- [ ] Multi-database fill coordination
- [ ] Data export/import between databases
- [ ] Incremental fills (add data without purging)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

### Development Setup

```bash
git clone https://github.com/humamfauzi/go-sql-filler.git
cd go-sql-filler
go mod download
go build ./...
```

### Running Tests

```bash
go test ./...
```

## License

MIT License - See LICENSE file for details

## Acknowledgments

Built with:
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [lib/pq](https://github.com/lib/pq) - PostgreSQL driver
- [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) - MySQL driver

## Support

For issues, questions, or contributions, please visit:
https://github.com/humamfauzi/go-sql-filler/issues
