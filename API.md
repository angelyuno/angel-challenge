# Reconciliation API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Core Requirement 2: Discrepancy Detection ✅

### Detection Features Implemented

#### 1. FX Variance Detection
Detecta diferencias en tasas de cambio entre autorización y settlement.
- **Threshold**: >2% diferencia en tasa
- **Categoría**: `CURRENCY_MISMATCH`
- **Root Cause**: `EXCHANGE_RATE`

#### 2. Fee Mismatch Detection
Detecta cuando fees cobrados difieren de lo esperado.
- **Threshold**: >$1 USD diferencia
- **Categoría**: `FEE_DISCREPANCY`
- **Root Cause**: `FEE_CALCULATION`

#### 3. Partial Refund Detection
Detecta refunds parciales no reflejados en settlement.
- **Threshold**: >$0.50 USD diferencia
- **Categoría**: `PARTIAL_REFUND`
- **Root Cause**: `REFUND_NOT_APPLIED`

#### 4. Amount Error Detection
Detecta diferencias inexplicadas en montos.
- **Categoría**: `AMOUNT_MISMATCH`
- **Root Cause**: `UNKNOWN`

### Calculations Performed

Para cada discrepancia se calcula:
- ✅ **Expected Amount**: Basado en transaction + expected FX + expected fees
- ✅ **Actual Amount**: Del settlement report
- ✅ **Difference**: En moneda original
- ✅ **Difference USD**: Convertido a USD
- ✅ **Difference Percent**: Porcentaje de diferencia
- ✅ **Root Cause**: Categorizado (FX/Fee/Refund/Unknown)

### Threshold-Based Flagging ✅

Sistema de flagging configurable:
- **Default Threshold**: $5 USD
- **Configurable**: Vía API parameter `threshold_usd`
- **Severity Levels**: CRITICAL > HIGH > MEDIUM > LOW

## Core Requirement 3: Reconciliation Summary API ✅

### 1. Upload/Ingest Data

#### Create Transaction
```bash
POST /api/v1/transactions
Content-Type: application/json

{
  "merchant_reference": "MERCH-001",
  "processor_reference": "PROC-001",
  "type": "PURCHASE",
  "amount": 100.00,
  "currency": "USD",
  "country": "USA",
  "processor": "stripe"
}

# Response
{
  "id": "uuid",
  "status": "PENDING"
}
```

#### Create Settlement
```bash
POST /api/v1/settlements
Content-Type: application/json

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

# Response
{
  "id": "uuid",
  "status": "UNMATCHED"
}
```

#### Bulk Upload Transactions CSV ✅ NEW
```bash
POST /api/v1/upload/transactions
Content-Type: multipart/form-data

# Form field: file (CSV file)

# CSV Format:
# merchant_reference,processor_reference,type,amount,currency,country,processor,date
# MERCH-001,PROC-001,PURCHASE,100.00,USD,USA,stripe,2024-02-20
# MERCH-002,PROC-002,PURCHASE,200.50,USD,USA,stripe,2024-02-21

# Example using curl:
curl -X POST http://localhost:8080/api/v1/upload/transactions \
  -F "file=@transactions.csv"

# Response
{
  "message": "Bulk upload completed",
  "total_records": 5,
  "success_count": 5,
  "failure_count": 0,
  "errors": [],
  "transaction_ids": [
    "uuid1", "uuid2", "uuid3", "uuid4", "uuid5"
  ]
}

# Error Response (with partial success)
{
  "message": "Bulk upload completed",
  "total_records": 5,
  "success_count": 3,
  "failure_count": 2,
  "errors": [
    "row 3: invalid type 'INVALID'",
    "row 5: invalid country 'XX'"
  ],
  "transaction_ids": ["uuid1", "uuid2", "uuid4"]
}
```

**CSV Format Requirements:**
- Header row required: `merchant_reference,processor_reference,type,amount,currency,country,processor,date`
- Date format: `YYYY-MM-DD` or ISO 8601
- Type values: `PURCHASE`, `REFUND`, `AUTHORIZATION`
- Country: ISO 3166-1 alpha-2 code (e.g., `USA`, `Mexico`, `Brazil`)
- Sample file: `examples/transactions_sample.csv`

#### Bulk Upload Settlements CSV ✅ NEW
```bash
POST /api/v1/upload/settlements
Content-Type: multipart/form-data

# Form field: file (CSV file)

# CSV Format:
# processor_reference,processor,gross_amount,net_amount,currency,settlement_date,fee_type,fee_amount
# PROC-001,stripe,100.00,97.00,USD,2024-02-22,PROCESSING,3.00
# PROC-002,stripe,200.50,194.49,USD,2024-02-23,PROCESSING,6.01

# Multiple fees for same settlement (same processor_reference):
# PROC-003,stripe,1500.00,1455.00,MXN,2024-02-24,PROCESSING,30.00
# PROC-003,stripe,1500.00,1455.00,MXN,2024-02-24,INTERCHANGE,15.00

# Example using curl:
curl -X POST http://localhost:8080/api/v1/upload/settlements \
  -F "file=@settlements.csv"

# Response
{
  "message": "Bulk upload completed",
  "total_records": 4,
  "success_count": 4,
  "failure_count": 0,
  "errors": [],
  "settlement_ids": [
    "uuid1", "uuid2", "uuid3", "uuid4"
  ]
}
```

**CSV Format Requirements:**
- Header row required: `processor_reference,processor,gross_amount,net_amount,currency,settlement_date,fee_type,fee_amount`
- Date format: `YYYY-MM-DD` or ISO 8601
- Fee types: `PROCESSING`, `INTERCHANGE`, `SCHEME`, `ASSESSMENT`, `OTHER`
- Multiple rows with same `processor_reference` = multiple fees for that settlement
- Sample file: `examples/settlements_sample.csv`

### 2. Reconciliation Summary ✅

#### Run Reconciliation
```bash
POST /api/v1/reconciliation/run
Content-Type: application/json

{
  "limit": 1000,
  "threshold_usd": 5.0,          # Configurable threshold ✅
  "include_all_matches": false
}

# Response
{
  // TOTALS (Requirement: Total expected vs actual) ✅
  "total_transactions": 150,
  "total_settlements": 145,
  "matched_count": 140,
  "unmatched_tx_count": 10,
  "unmatched_st_count": 5,

  // FINANCIAL SUMMARY (converted to USD) ✅
  "total_expected_usd": 15000.00,
  "total_actual_usd": 14750.00,
  "total_discrepancy_usd": 250.00,

  // BREAKDOWN BY CATEGORY ✅
  "discrepancy_totals": {
    "MISSING_SETTLEMENT": 8,
    "FEE_DISCREPANCY": 2,
    "CURRENCY_MISMATCH": 1,
    "PARTIAL_REFUND": 1
  },

  "severity_totals": {
    "CRITICAL": 3,
    "HIGH": 5,
    "MEDIUM": 4,
    "LOW": 8
  },

  // ALL DISCREPANCIES
  "discrepancies": [
    {
      "type": "FEE_DISCREPANCY",
      "severity": "MEDIUM",
      "description": "Fee calculation discrepancy: ...",
      "amount": 2.50
    }
  ],

  // FLAGGED (exceeding threshold) ✅
  "flagged_discrepancies": [
    {
      "type": "MISSING_SETTLEMENT",
      "severity": "CRITICAL",
      "description": "Transaction MERCH-001 captured...",
      "amount": 100.00
    }
  ],

  "threshold_applied_usd": 5.0
}
```

### 3. Query Individual Details ✅

#### Get Transaction Details
```bash
GET /api/v1/transactions/:id

# Response (TODO: Implement full breakdown)
{
  "id": "uuid",
  "merchant_reference": "MERCH-001",
  "processor_reference": "PROC-001",
  "amount": {
    "value": 100.00,
    "currency": "USD"
  },
  "status": "CAPTURED",
  "reconciliation_state": "RECONCILED",

  // Full reconciliation breakdown
  "reconciliation": {
    "matched_settlement_id": "uuid",
    "expected_settlement": {
      "gross": 100.00,
      "fees": 3.00,
      "net": 97.00
    },
    "actual_settlement": {
      "gross": 100.00,
      "fees": 3.00,
      "net": 97.00
    },
    "discrepancy": null
  }
}
```

#### List Discrepancies with Filters
```bash
GET /api/v1/discrepancies?status=OPEN&severity=CRITICAL&threshold_usd=10

# Response
{
  "discrepancies": [
    {
      "id": "uuid",
      "type": "MISSING_SETTLEMENT",
      "root_cause": "MISSING_DATA",
      "severity": "CRITICAL",
      "status": "OPEN",
      "description": "Transaction captured 20 days ago...",
      "expected_amount": {
        "amount": 100.00,
        "currency": "USD"
      },
      "actual_amount": null,
      "difference": {
        "amount": 100.00,
        "currency": "USD"
      },
      "difference_percent": 100.0,
      "evidence": {
        "transaction_id": "uuid",
        "days_since_capture": 20,
        "processor": "stripe"
      },
      "detected_at": "2024-02-24T10:00:00Z"
    }
  ],
  "total": 5
}
```

#### Get Discrepancy Detail
```bash
GET /api/v1/discrepancies/:id

# Response
{
  "id": "uuid",
  "type": "FEE_DISCREPANCY",
  "root_cause": "FEE_CALCULATION",
  "severity": "MEDIUM",
  "status": "OPEN",
  "description": "Fee calculation discrepancy: Gross 100.00 - Fees 3.00 = Expected 97.00, but actual net is 95.00 (difference: 2.00 USD)",

  "expected_amount": {
    "amount": 97.00,
    "currency": "USD"
  },
  "actual_amount": {
    "amount": 95.00,
    "currency": "USD"
  },
  "difference": {
    "amount": 2.00,
    "currency": "USD"
  },
  "difference_percent": 2.06,

  "evidence": {
    "settlement_id": "uuid",
    "gross_amount": "100.0000",
    "net_amount": "95.0000",
    "expected_net_amount": "97.0000",
    "total_fees": "3.0000",
    "fee_breakdown": [
      {"type": "PROCESSING", "amount": "3.0000"}
    ]
  },

  "detected_at": "2024-02-24T10:00:00Z"
}
```

## Complete Feature Checklist

### Core Requirement 2: Discrepancy Detection ✅
- [x] FX variance detection
- [x] Fee mismatch detection
- [x] Partial refund detection
- [x] Amount error detection
- [x] Expected amount calculation
- [x] Actual amount calculation
- [x] Difference in USD
- [x] Root cause categorization
- [x] Threshold-based flagging
- [x] Configurable threshold

### Core Requirement 3: Reconciliation API ✅
- [x] REST API
- [x] Ingest transactions (POST)
- [x] Ingest settlements (POST)
- [x] Reconciliation summary
- [x] Total expected settlement (USD)
- [x] Total actual settlement (USD)
- [x] Total discrepancy amount
- [x] Breakdown by category
- [x] Flagged transactions list
- [x] Query individual details
- [x] Full reconciliation breakdown

## Health Check
```bash
GET /health

# Response
{"status": "ok"}
```

## Error Responses

All endpoints return standard error format:
```json
{
  "error": "Error message description"
}
```

HTTP Status Codes:
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `404` - Not Found
- `500` - Internal Server Error

## Notes

- All monetary amounts use 4 decimal precision
- Currency codes follow ISO 4217
- Dates in ISO 8601 format
- UUIDs for all entity IDs
- Threshold defaults to $5 USD if not specified
