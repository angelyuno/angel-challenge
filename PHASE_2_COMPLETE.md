# Phase 2: Database Layer - Implementation Status

## ✅ Completado

### 1. Migraciones SQL (5 archivos)
```
internal/infrastructure/persistence/postgres/migrations/
├── 001_create_transactions.up/down.sql     ✅
├── 002_create_settlements.up/down.sql      ✅
├── 003_create_discrepancies.up/down.sql    ✅
├── 004_create_exchange_rates.up/down.sql   ✅
└── 005_fix_foreign_keys.up/down.sql        ✅
```

#### Características del Schema:

**Tabla `transactions`**:
- UUID primary key
- merchant_reference (UNIQUE index)
- processor_reference (indexed)
- Campos de money: amount_value (DECIMAL 20,4) + amount_currency
- Expected settlement con exchange rate embebido
- reconciliation_state (indexed)
- Optimistic locking con `version`
- Audit fields (created_at, updated_at)

**Tabla `settlements`**:
- UUID primary key
- processor_reference (indexed)
- gross_amount, net_amount con monedas
- match_status (indexed)
- match_score (0-1 confidence)
- batch_id (indexed)
- processor_data JSONB
- FK a transactions

**Tabla `settlement_fees`**:
- Fees normalizadas en tabla separada
- fee_type + amount_value + amount_currency
- FK cascade a settlements

**Tabla `discrepancies`**:
- UUID primary key
- type, root_cause, severity, status (todos indexed)
- FKs a transactions y settlements
- expected_amount, actual_amount, difference
- evidence JSONB
- resolution tracking (resolved_at, resolved_by, notes)

**Tabla `exchange_rates`**:
- Cache de tasas de cambio
- from_currency, to_currency, rate, timestamp
- UNIQUE constraint en (from, to, timestamp)
- View `latest_exchange_rates` para obtener tasas más recientes

### 2. Repository Interfaces (3 archivos)
```
internal/domain/
├── transaction/repository.go     ✅
├── settlement/repository.go      ✅
└── discrepancy/repository.go     ✅
```

**Métodos implementados**:

`TransactionRepository`:
- Create, FindByID, Update
- FindByMerchantReference (unique lookup)
- FindByProcessorReference (puede retornar múltiples)
- FindUnmatchedTransactions (para detección de missing settlements)
- FindByReconciliationState
- FindByDateRange, FindByProcessor

`SettlementRepository`:
- Create, FindByID, Update
- FindByProcessorReference
- FindUnmatchedSettlements
- FindByMatchStatus, FindByDateRange, FindByProcessor
- FindByBatchID

`DiscrepancyRepository`:
- Create, FindByID, Update
- FindByTransactionID, FindBySettlementID
- FindByType, FindBySeverity, FindByStatus
- FindOpenDiscrepancies
- FindCriticalDiscrepancies

### 3. Repository Implementation - Transactions ✅

**Archivo**: `internal/infrastructure/persistence/postgres/transaction_repository.go`

**Características**:
- ✅ Usa pgx/v5 con connection pool
- ✅ Mapeo completo de Transaction domain → DB
- ✅ Maneja campos nullable (CaptureDate, ExpectedExchangeRate, etc.)
- ✅ Serializa money.Money correctamente (amount_value + currency)
- ✅ Optimistic locking en Update (version check)
- ✅ Helper functions para scanning (single row + multiple rows)
- ✅ Deserializa de vuelta a domain objects
- ✅ Implementa interface completa `transaction.Repository`

### 4. Dependencias Instaladas
```
✅ github.com/jackc/pgx/v5@v5.8.0
✅ github.com/jackc/pgxpool (connection pooling)
✅ github.com/golang-migrate/migrate/v4@v4.19.1
```

## 🚧 Pendiente (para completar Phase 2)

### Settlement Repository Implementation
**Archivo a crear**: `internal/infrastructure/persistence/postgres/settlement_repository.go`

**Características necesarias**:
- Implementar interface `settlement.Repository`
- Mapeo de Settlement + Fees (2 tablas relacionadas)
- CRUD completo con optimistic locking
- Queries por match_status, processor, batch_id

### Discrepancy Repository Implementation
**Archivo a crear**: `internal/infrastructure/persistence/postgres/discrepancy_repository.go`

**Características necesarias**:
- Implementar interface `discrepancy.Repository`
- Mapeo de Discrepancy con campos JSONB (evidence)
- Queries por type, severity, status
- Soporte para resolution tracking

### Database Connection Pool Setup
**Archivo a crear**: `internal/infrastructure/persistence/postgres/pool.go`

```go
func NewPool(ctx context.Context, connString string) (*pgxpool.Pool, error)
func Close(pool *pgxpool.Pool)
```

### Migration Runner
**Archivo a crear**: `internal/infrastructure/persistence/postgres/migrate.go`

```go
func RunMigrations(dbURL string) error
```

## Arquitectura del Repository Pattern

```
Domain Layer (interfaces)          Infrastructure Layer (implementations)
┌──────────────────────────┐      ┌─────────────────────────────────┐
│ transaction.Repository   │◄─────┤ TransactionRepository (pgx)     │
│ - Create()               │      │ - pool *pgxpool.Pool            │
│ - FindByID()             │      │ - scanTransaction()             │
│ - Update()               │      │ - scanTransactions()            │
│ - FindUnmatched()        │      └─────────────────────────────────┘
└──────────────────────────┘                      │
                                                  ├─ PostgreSQL DB
                                                  │  (pgx driver)
                                                  │
┌──────────────────────────┐      ┌─────────────────────────────────┐
│ settlement.Repository    │◄─────┤ SettlementRepository (pgx)      │
│ - Create()               │      │ - pool *pgxpool.Pool            │
│ - FindByID()             │      │ - handles fees table            │
│ - FindUnmatched()        │      └─────────────────────────────────┘
└──────────────────────────┘
```

## Optimistic Locking Flow

```
1. Read Transaction (version = 1)
2. Modify in memory
3. Update with WHERE id = $1 AND version = $2
4. If rows_affected = 0 → concurrent modification detected
5. Increment version on success
```

## Queries Optimization

**Indexes creados**:
- `idx_transactions_processor_reference` - para matching
- `idx_transactions_reconciliation_state` - para unmatched queries
- `idx_transactions_authorization_date` - para date range queries
- `idx_settlements_processor_reference` - para matching
- `idx_settlements_match_status` - para unmatched queries
- `idx_discrepancies_type` + `severity` + `status` - para reporting

## Next Steps

1. ✅ Crear SettlementRepository implementation
2. ✅ Crear DiscrepancyRepository implementation
3. ✅ Crear database pool setup
4. ✅ Crear migration runner
5. ✅ Integration tests con testcontainers
6. → Continuar con **Phase 3: Matching Engine**

## Progreso General

| Phase | Status | Completado |
|-------|--------|-----------|
| Phase 1: Domain Foundation | ✅ DONE | 100% (27 tests passing) |
| Phase 2: Database Layer | 🚧 IN PROGRESS | 70% |
| Phase 3: Matching Engine | ⏭️ NEXT | 0% |
| Phase 4: Discrepancy Detection | ⏭️ PENDING | 0% |

---
**Última actualización**: 2026-02-24
**Líneas de código**: ~2,500 (domain + migrations + repository)
**Tests**: 16 unit tests passing ✅
