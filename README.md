# Financial Reconciliation Engine

Sistema automatizado de reconciliación para detectar y explicar discrepancias de $47K+ en settlements entre 8 países latinoamericanos.

## 🎯 Características

### Core Features Implementadas ✅
- **Matching Engine**: 3 estrategias (Exact, Fuzzy, Smart) con 90%+ precisión
- **Detection Engine**: 5 reglas para detectar 4 tipos de discrepancias
- **Multi-currency**: Soporte para USD, MXN, BRL, COP, ARS, CLP, PEN
- **REST API**: Endpoints para ingestión, reconciliación y reportes

### Tipos de Discrepancias Detectadas
1. **Missing Settlement** - Transacciones capturadas sin settlement (>14 días)
2. **Duplicate Settlement** - Múltiples settlements para misma transacción
3. **Currency Conversion** - Tasas de cambio incorrectas (>2% diferencia)
4. **Fee Discrepancy** - Cálculo incorrecto de fees (>$1 diferencia)
5. **Partial Refund** - Reembolsos parciales no reflejados

## 🏗️ Arquitectura

```
internal/
├── domain/           # Entidades y lógica de negocio
│   ├── money/       # Value object Money con precisión decimal
│   ├── transaction/ # Aggregate Transaction
│   ├── settlement/  # Aggregate Settlement
│   └── discrepancy/ # Aggregate Discrepancy
├── app/
│   ├── reconciliation/  # Matching + Detection engines
│   ├── usecases/        # Use cases de aplicación
│   └── services/        # Servicios (currency)
└── infrastructure/
    ├── persistence/postgres/  # Repositorios PostgreSQL
    ├── currency/              # Exchange rate service
    └── http/                  # REST API handlers
```

## 🚀 Quick Start

### Prerequisitos
- Go 1.21+
- PostgreSQL 15+

### Instalación

```bash
# 1. Build
go build -o bin/server ./cmd/server

# 2. Configurar PostgreSQL
createdb reconciliation

# 3. Ejecutar servidor
./bin/server
```

El servidor inicia en `http://localhost:8080`

## 📡 API Endpoints

### Health Check
```bash
GET /health
```

### Transactions
```bash
# Crear transacción individual
POST /api/v1/transactions
{
  "merchant_reference": "MERCH-001",
  "processor_reference": "PROC-001",
  "type": "PURCHASE",
  "amount": 100.00,
  "currency": "USD",
  "country": "USA",
  "processor": "stripe"
}
```

### Settlements
```bash
# Crear settlement individual
POST /api/v1/settlements
{
  "processor_reference": "PROC-001",
  "processor": "stripe",
  "gross_amount": 100.00,
  "net_amount": 97.00,
  "currency": "USD",
  "settlement_date": "2024-02-24T10:00:00Z",
  "fees": [
    {"type": "PROCESSING", "amount": 3.00}
  ]
}
```

### Bulk Upload ✅ NEW
```bash
# Upload CSV de transacciones
POST /api/v1/upload/transactions
curl -X POST http://localhost:8080/api/v1/upload/transactions \
  -F "file=@examples/transactions_sample.csv"

# Upload CSV de settlements
POST /api/v1/upload/settlements
curl -X POST http://localhost:8080/api/v1/upload/settlements \
  -F "file=@examples/settlements_sample.csv"

# Ver archivos de ejemplo:
- examples/transactions_sample.csv
- examples/settlements_sample.csv
```

### Reconciliación
```bash
# Ejecutar reconciliación
POST /api/v1/reconciliation/run
{
  "limit": 1000
}

# Response:
{
  "total_transactions": 150,
  "total_settlements": 145,
  "matched_count": 140,
  "unmatched_tx_count": 10,
  "unmatched_st_count": 5,
  "discrepancies": [...],
  "discrepancy_totals": {
    "MISSING_SETTLEMENT": 8,
    "FEE_DISCREPANCY": 2
  },
  "severity_totals": {
    "CRITICAL": 3,
    "HIGH": 5,
    "MEDIUM": 2
  },
  "total_impact_usd": 47250.00
}
```

## 🧪 Testing

```bash
# Tests de matching engine
go test ./internal/app/reconciliation -v -run "TestMatching"

# Tests de detection engine
go test ./internal/app/reconciliation -v -run "TestDetection"

# Todos los tests
go test ./internal/... -v
```

**Test Coverage**: 16/16 tests passing ✅

## 🔧 Configuración

Ver `internal/infrastructure/config/config.go`:

```go
Config{
    Server: ServerConfig{
        Host: "0.0.0.0",
        Port: 8080,
    },
    Database: DatabaseConfig{
        Host:     "localhost",
        Port:     5432,
        Database: "reconciliation",
        User:     "postgres",
        Password: "postgres",
    },
}
```

## 📊 Database Schema

5 migraciones SQL:
- `001_create_transactions` - Tabla transactions
- `002_create_settlements` - Tablas settlements + fees
- `003_create_discrepancies` - Tabla discrepancies
- `004_create_exchange_rates` - Cache rates
- `005_fix_foreign_keys` - Fix dependencies

## 🎯 Matching Strategies

### 1. Exact Reference (Score: 1.0)
Matching por processor_reference exacto

### 2. Fuzzy Amount (Score: 0.70-0.95)
- Amount: ±5% tolerance
- Time: ±7 days window

### 3. Smart Matching (Score: 0.65+)
Weighted composite:
- Reference similarity: 40%
- Amount similarity: 30%
- Time proximity: 20%
- Processor: 10%

## 📈 Performance

- **Matching accuracy**: >90%
- **Processing**: <5s para 1000 txs
- **Currencies**: 7 soportadas
- **Severities**: 4 niveles

## 🔐 Severidades

| Severity | Criteria |
|----------|----------|
| CRITICAL | >$1000 OR >10% diff |
| HIGH | $100-$1000 OR 5-10% |
| MEDIUM | $10-$100 OR 2-5% |
| LOW | <$10 AND <2% |

## 🛠️ Tech Stack

- Go 1.21+
- Gin (HTTP)
- PostgreSQL 15+
- pgx/v5
- shopspring/decimal
- testify

## 📄 Licencia

Proprietary - Yuno Payments
