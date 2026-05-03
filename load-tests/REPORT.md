# Load Testing Report

## Environment

- Service: book-service
- Stack: Go + Fiber + PostgreSQL (Docker)
- Tool: k6
- Environment: local

---

## Test 1: Concurrent duplicate user registration

### Scenario

- 1000 requests
- 100 virtual users (VUs)
- Same email used in all requests

### Expected

- Only one user should be created
- All other requests should return duplicate error
- No 500 errors

### Result

- Total requests: 1000
- Checks passed: 2000 / 2000
- No 500 responses
- Expected mix of responses: 1 success + duplicate errors
- Failed HTTP requests: expected (duplicate responses)

### Database Verification

```sql
SELECT email, COUNT(\*)
FROM users
WHERE email = 'load-test-duplicate@test.com'
GROUP BY email;
```

### Database Result

load-test-duplicate@test.com | 1

### Conclusion

System correctly prevents duplicate user creation under concurrent load
Database unique constraint works reliably and no duplicate records were created

## Test 2: Concurrent library creation (valid owner)

### Scenario

- 1000 requests
- 100 virtual users (VUs)
- All requests use a valid existing owner_id (foreign key)
- Each request creates a unique library

### Expected

- All requests succeed
- No 500 errors
- All libraries are created
- Data integrity is preserved

### Result

- Total requests: 1000
- Checks passed: 3000 / 3000
- Failed HTTP requests: 0
- No 500 responses

### Performance

- average response time: ~35 ms
- p95 response time: ~90 ms

### Database Verification

```sql
SELECT COUNT(\*)
FROM libraries
WHERE owner_id = 'OWNER_ID';
```

### Database Result

1000

### Conclusion

System successfully handles concurrent library creation under high load
All records were created without loss, and foreign key constraints remained consistent under load

### Note: DB connection pool tuning

During the first run with 100 VUs / 1000 iterations, PostgreSQL returned:

`pq: sorry, too many clients already (53300)`

The issue was caused by exhausting PostgreSQL connections under concurrent load.  
The DB pool was configured with:

```go
db.SetMaxOpenConns(20)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(5 \* time.Minute)
```

## Test 3: Concurrent library creation (invalid owner)

### Scenario

- 1000 requests
- 100 virtual users (VUs)
- All requests use a non-existing owner_id

### Expected

- All requests return validation error (400)
- No records should be created
- No 500 errors

### Result

- Total requests: 1000
- Checks passed: 3000 / 3000
- All responses returned expected error (400)
- No 500 responses
- Failed HTTP requests: expected (fake owner_id responses)

### Database Verification

```sql
SELECT COUNT(\*)
FROM libraries
WHERE owner_id = 'FAKE_OWNER_ID';
```

### Database Result

0

### Conclusion

System correctly enforces ownership validation under concurrent load
No invalid records were created, confirming atomicity of the operation

---

## Final Conclusion

The system demonstrates correct behavior under concurrent load:

- Duplicate users are prevented at the database level
- Library creation is consistent and reliable under concurrency
- Invalid operations do not produce side effects
- Database integrity is preserved
- Atomic operations are correctly implemented

The service is stable under the tested load (100 VUs / 1000 requests) and behaves predictably in both valid and invalid scenarios.
