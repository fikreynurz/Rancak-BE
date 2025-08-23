# Payment Troubleshooting Guide

## Quick Fixes for Common Issues

### ❌ Error: "Forbidden resource"

**Symptoms:**
- HTTP 500 error with message: "Failed to create payment transaction: failed to create GTIP transaction: Forbidden resource"
- GTIP API returns 403 Forbidden

**Solutions:**

1. **Check Environment Variables**
   ```bash
   # Verify GTIP configuration
   echo $GTIP_SECURITY_KEY
   echo $GTIP_BASE_URL_DEV
   echo $GTIP_BASE_URL_PROD
   ```

2. **Set Missing Environment Variables**
   ```bash
   # Add to .env file or export
   export GTIP_SECURITY_KEY="your-actual-security-key"
   export GTIP_BASE_URL_DEV="http://192.168.102.10:3105/api"
   export GTIP_BASE_URL_PROD="http://192.168.80.26/api"
   ```

3. **Restart Application**
   ```bash
   # Kill and restart
   pkill -f main.exe
   ./main.exe
   ```

---

### ❌ Error: "Invalid user information"

**Symptoms:**
- HTTP 401 error with errorCode "0002"
- User authentication appears to work but payment fails

**Solutions:**

1. **Check User Context in Handler**
   - Verify `c.GetUint(models.GtipUserPkKey)` returns valid user ID
   - Ensure JWT middleware sets user context properly

2. **Debug User Information**
   ```go
   // Add debug logging in payment handler
   userPk := c.GetUint(models.GtipUserPkKey)
   log.Printf("DEBUG: Payment request UserPk=%d", userPk)
   ```

---

### ❌ Error: "Amount mismatch"

**Symptoms:**
- Request rejected with amount calculation error
- Frontend and backend calculate different totals

**Solutions:**

1. **Verify Amount Calculation**
   ```
   Total = Items Sum + Fees Sum - Deductions Sum
   ```

2. **Check Floating Point Precision**
   ```go
   // Use decimal precision for money calculations
   amount := math.Round(calculatedAmount*100) / 100
   ```

3. **Validate Request Data**
   ```json
   {
     "items": [{"price": 100000.0}],    // 100000
     "fees": [{"value": 10000.0}],      // 10000  
     "deductions": [],                   // 0
     "amount": 110000.0                 // Must equal 100000 + 10000 - 0
   }
   ```

---

### ❌ Error: Database Migration Issues

**Symptoms:**
- SQL syntax errors during migration
- Index creation failures

**Solutions:**

1. **Check MySQL Version**
   ```sql
   SELECT VERSION();
   ```

2. **Manual Index Creation**
   ```sql
   -- If migration fails, create indexes manually
   CREATE INDEX IF NOT EXISTS idx_payment_transactions_user_pk ON payment_transactions(user_pk);
   ```

3. **Drop and Recreate Tables**
   ```sql
   -- Use with caution in development only
   DROP TABLE IF EXISTS payment_transaction_fees;
   DROP TABLE IF EXISTS payment_transaction_items;
   DROP TABLE IF EXISTS payment_transactions;
   ```

---

## Debug Steps

### 1. Enable Debug Logging

```bash
# Add to environment
export GIN_MODE=debug
export LOG_LEVEL=debug

# Restart application
./main.exe
```

### 2. Test GTIP Connectivity

```bash
# Test direct API call
curl -X POST $GTIP_BASE_URL_DEV/transactions \
  -H "Content-Type: application/json" \
  -H "security-key: $GTIP_SECURITY_KEY" \
  -d '{
    "userPk": 218,
    "tenantPk": 29,
    "duration": 43200,
    "invoices": [{
      "orderId": "TEST-001",
      "userPk": 218,
      "tenantPk": 29,
      "items": [{"name": "Test", "quantity": 1, "price": 100}],
      "fees": [],
      "deductions": [],
      "amount": 100
    }]
  }'
```

### 3. Check Database Tables

```sql
-- Verify tables exist
SHOW TABLES LIKE 'payment_%';

-- Check table structure
DESCRIBE payment_transactions;
DESCRIBE payment_transaction_items;
DESCRIBE payment_transaction_fees;

-- Check indexes
SHOW INDEX FROM payment_transactions;
```

### 4. Validate JWT Token

```bash
# Decode JWT to check expiry and user info
echo "eyJhbGciOiJIUzI1NiIs..." | base64 -d
```

---

## Environment Setup Checklist

### ✅ Required Files

- [ ] `.env` file with all required variables
- [ ] `main.exe` compiled successfully  
- [ ] Database accessible and migrated
- [ ] GTIP-PAYMENT service reachable

### ✅ Required Environment Variables

```bash
# Database
DATABASE_URL=mysql://user:pass@host:port/dbname

# GTIP Payment
GTIP_BASE_URL_DEV=http://192.168.102.10:3105/api
GTIP_BASE_URL_PROD=http://192.168.80.26/api
GTIP_SECURITY_KEY=your-security-key

# Application
GIN_MODE=release  # or debug
PORT=8080
```

### ✅ Network Connectivity

```bash
# Test database connection
mysql -h host -u user -p database

# Test GTIP service
ping 192.168.102.10
telnet 192.168.102.10 3105

# Test application
curl http://localhost:8080/health
```

---

## Quick Test Commands

### Test Payment API

```bash
# Get JWT token first
JWT_TOKEN="your-jwt-token"

# Create test payment
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "tenantPk": 29,
    "invoices": [{
      "orderId": "TEST-'$(date +%s)'",
      "userPk": 218,
      "tenantPk": 29,
      "items": [{"name": "Test Item", "quantity": 1, "price": 10000}],
      "fees": [{"name": "Admin Fee", "value": 1000}],
      "deductions": [],
      "amount": 11000
    }]
  }'
```

### Check Application Logs

```bash
# Real-time log monitoring
tail -f application.log | grep -i "payment\|gtip\|error"

# Search for specific errors
grep -i "forbidden\|invalid\|failed" application.log

# Check last 100 payment-related logs
grep -i payment application.log | tail -100
```

---

## Contact & Support

If issues persist after following this guide:

1. **Check application logs** for detailed error messages
2. **Verify environment variables** are loaded correctly
3. **Test GTIP connectivity** independently
4. **Review database migration** status
5. **Validate request data** format and calculations

For development support, include:
- Full error logs
- Environment configuration (without secrets)
- Request/response payloads
- Database schema status
