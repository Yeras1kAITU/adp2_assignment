# Complete Guide to Pass All Assignment 4 Checkpoints

## Prerequisites Setup

First, ensure all services are running:

```bash
cd /mnt/c/Users/yeras/IdeaProjects/assignment1_adp2
docker-compose up -d

cd mock-gateway
export GATEWAY_PORT=8080
go run main.go

cd doctor-service
export DATABASE_URL="postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable"
export NATS_URL="nats://localhost:4222"
export REDIS_URL="redis://localhost:6379"
export CACHE_TTL_SECONDS=60
export RATE_LIMIT_RPM=100
go run cmd/doctor-service/main.go

cd appointment-service
export DATABASE_URL="postgres://postgres:password@localhost:5433/appointment_db?sslmode=disable"
export NATS_URL="nats://localhost:4222"
export REDIS_URL="redis://localhost:6379"
export DOCTOR_SERVICE_URL="localhost:8081"
go run cmd/appointment-service/main.go

cd notification-service
export NATS_URL="nats://localhost:4222"
export REDIS_URL="redis://localhost:6379"
export GATEWAY_URL="http://localhost:8080"
export WORKER_POOL_SIZE=3
go run cmd/notification-service/main.go
```

---

## Checkpoint 1

### Step 1: Create a test doctor
```bash
grpcurl -plaintext -d '{
  "full_name": "Dr. Cache Tests",
  "specialization": "Testings",
  "email": "cache@tests.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor
```


### Step 2: Monitor Redis in real-time
```bash
REAL_DOCTOR_ID="7b2087a4-c829-4fba-a33c-b87d2512c889"

docker exec -it assignment1_adp2-redis-1 redis-cli MONITOR
```

### Step 3: First GetDoctor call (should be cache MISS)
```bash
grpcurl -plaintext -d "{\"id\": \"$REAL_DOCTOR_ID\"}" localhost:8081 doctor.DoctorService/GetDoctor
```


### Step 4: Second GetDoctor call (should be cache HIT)
```bash
grpcurl -plaintext -d "{\"id\": \"$REAL_DOCTOR_ID\"}" localhost:8081 doctor.DoctorService/GetDoctor
```


### Step 5: Verify no database query on second call
```bash
docker logs assignment1_adp2-doctor-db-1 --tail 20
```

---

## Checkpoint 2: Rate Limiter Verification

### Step 1: Check current rate limit setting
```bash
echo $RATE_LIMIT_RPM  # Should be 100
```

### Step 2: Send 150 requests quickly (exceeds limit)
```bash
# Terminal 6 - Rapid requests
for i in {1..150}; do
  echo "Request $i"
  grpcurl -plaintext localhost:8081 doctor.DoctorService/ListDoctors
done
```

### Step 4: Verify rate limiter in Redis
```bash
docker exec -it assignment1_adp2-redis-1 redis-cli KEYS "ratelimit:*"
```

### Step 5: Wait for window reset (1 minute) and test again
```bash
# Wait 60 seconds, then test
sleep 60
grpcurl -plaintext localhost:8081 doctor.DoctorService/ListDoctors
```
---

## Checkpoint 3: Job Queue & Gateway Verification

### Step 1: Create a doctor
```bash
grpcurl -plaintext -d '{
  "full_name": "Dr. Job Testss",
  "specialization": "Testingg",
  "email": "joob@test.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor
```

Save doctor ID

### Step 2: Create an appointment
```bash
grpcurl -plaintext -d '{
  "title": "Job Test Appointment",
  "description": "Testing background jobs",
  "doctor_id": "DOCTOR_ID"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
```

Save appointment ID

### Step 3: Monitor Notification Service (Terminal 5)
You should see the event log:
```json
{"time":"...","subject":"appointments.status_updated","event":{...}}
```

### Step 4: Update appointment to "done" (triggers job)
```bash
grpcurl -plaintext -d '{
  "id": "APPOINTMENT_ID",
  "status": "done"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```

### Step 5: Observe job queue logs
```json
{"time":"...","level":"info","job_id":"...","status":"enqueued"}
{"time":"...","level":"info","job_id":"...","status":"processing"}
{"time":"...","level":"info","job_id":"...","status":"success"}
```
Complete job lifecycle visible in logs

---

## Checkpoint 4: Idempotency Verification

### Step 1: Create a test appointment and mark as done
```bash
# Create doctor
grpcurl -plaintext -d '{
  "full_name": "Dr. Idempotency Test",
  "specialization": "Testing",
  "email": "idempotencyds@test.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor
# Save ID: idem-doctor-111

# Create appointment
grpcurl -plaintext -d '{
  "title": "Idempotency Test",
  "description": "Testing duplicate prevention",
  "doctor_id": "18ae85c3-6c49-4744-918c-dc45d80b42c9"
}' localhost:8082 appointment.AppointmentService/CreateAppointment

# Update to done
grpcurl -plaintext -d '{
  "id": "51155a2f-108c-412f-821d-dc3104923cbf",
  "status": "done"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```

### Step 2: Check idempotency key in Redis
```bash
docker exec -it assignment1_adp2-redis-1 redis-cli KEYS "idempotency:*"
```

### Step 3: Replay the same event manually
Get the event from Notification Service logs, then publish it again:

```bash
nats pub appointments.status_updated '{
  "event_type": "appointments.status_updated",
  "occurred_at": "2026-05-14T10:00:00Z",
  "id": "51155a2f-108c-412f-821d-dc3104923cbf",
  "doctor_id": "18ae85c3-6c49-4744-918c-dc45d80b42c9",
  "old_status": "new",
  "new_status": "done"
}'
```

### Step 4: Observe Notification Service logs (Terminal 5)
You should see:
```json
{"time":"...","subject":"appointments.status_updated","event":{...}}
Job already processed, dropping: <idempotency-key>
```

### Step 5: Verify no second gateway call
Check Mock Gateway (Terminal 2) - no new POST /notify request

**Expected Result:** Duplicate event is detected and dropped silently

---

## Checkpoint 5: Dead Letter Verification

### Step 1: Stop the Mock Gateway
```bash
# Terminal 2 - Press Ctrl+C to stop gateway
```

### Step 2: Create a new test appointment
```bash
# Create doctor
grpcurl -plaintext -d '{
  "full_name": "Dr. Dead Letter Test",
  "specialization": "Testing",
  "email": "deadletter@test.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor
# Save ID: dl-doctor-333

# Create appointment
grpcurl -plaintext -d '{
  "title": "Dead Letter Test",
  "description": "Testing failure handling",
  "doctor_id": "dl-doctor-333"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
# Save ID: dl-appt-444
```

### Step 3: Update to done (while gateway is stopped)
```bash
grpcurl -plaintext -d '{
  "id": "dl-appt-444",
  "status": "done"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```

### Step 4: Observe retry attempts in Notification Service (Terminal 5)
You should see 3 retry attempts:
```json
{"time":"...","level":"info","status":"enqueued","attempt":0}
{"time":"...","level":"info","status":"processing","attempt":1}
{"time":"...","level":"info","status":"retry","attempt":1,"error":"gateway returned 503"}
{"time":"...","level":"info","status":"retry","attempt":2,"error":"gateway returned 503"}
{"time":"...","level":"info","status":"retry","attempt":3,"error":"gateway returned 503"}
{"time":"...","level":"error","status":"dead_letter","error":"gateway returned 503"}
```

### Step 5: Verify dead letter entry (stderr)
Check that dead letter entry is written (it appears in terminal output)

### Step 6: Restart Mock Gateway
```bash
# Terminal 2 - Start gateway again
cd mock-gateway
export GATEWAY_PORT=8080
go run main.go
```

### Step 7: Create another appointment to verify service still works
```bash
# Create new appointment
grpcurl -plaintext -d '{
  "title": "Recovery Test",
  "description": "Service should still work",
  "doctor_id": "dl-doctor-333"
}' localhost:8082 appointment.AppointmentService/CreateAppointment

# Update to done
grpcurl -plaintext -d '{
  "id": "NEW-APPOINTMENT-ID",
  "status": "done"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```

**Expected Result:**
- 3 retry attempts logged
- Dead letter entry written
- Service continues to process new events after gateway restarts

---

## Complete Test Script

Create `test_all_checkpoints.sh`:

```bash
#!/bin/bash

echo "=== CHECKPOINT 1: Cache Hit ==="
echo "Step 1: Creating test doctor..."
DOCTOR_RESPONSE=$(grpcurl -plaintext -d '{
  "full_name": "Dr. Cache Test",
  "specialization": "Testing",
  "email": "cache@test.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor)

DOCTOR_ID=$(echo $DOCTOR_RESPONSE | jq -r '.id')
echo "Doctor ID: $DOCTOR_ID"

echo "Step 2: First GetDoctor call (should be cache MISS)..."
grpcurl -plaintext -d "{\"id\": \"$DOCTOR_ID\"}" localhost:8081 doctor.DoctorService/GetDoctor

echo "Step 3: Second GetDoctor call (should be cache HIT)..."
grpcurl -plaintext -d "{\"id\": \"$DOCTOR_ID\"}" localhost:8081 doctor.DoctorService/GetDoctor

echo -e "\n=== CHECKPOINT 2: Rate Limiter ==="
echo "Step 1: Sending 150 requests (limit is 100)..."
for i in {1..150}; do
  RESULT=$(grpcurl -plaintext localhost:8081 doctor.DoctorService/ListDoctors 2>&1)
  if [[ $RESULT == *"ResourceExhausted"* ]]; then
    echo "Rate limit exceeded at request $i"
    break
  fi
done

echo -e "\n=== CHECKPOINT 3: Job Queue & Gateway ==="
echo "Step 1: Creating appointment..."
APPT_RESPONSE=$(grpcurl -plaintext -d '{
  "title": "Job Test",
  "description": "Testing jobs",
  "doctor_id": "'$DOCTOR_ID'"
}' localhost:8082 appointment.AppointmentService/CreateAppointment)

APPT_ID=$(echo $APPT_RESPONSE | jq -r '.id')
echo "Appointment ID: $APPT_ID"

echo "Step 2: Updating to done (triggers job)..."
grpcurl -plaintext -d "{\"id\": \"$APPT_ID\", \"status\": \"done\"}" localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus

echo "Waiting for job to process..."
sleep 3

echo -e "\n=== CHECKPOINT 4: Idempotency ==="
echo "Idempotency check: Publishing duplicate event..."
nats pub appointments.status_updated "{\"event_type\":\"appointments.status_updated\",\"occurred_at\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\",\"id\":\"$APPT_ID\",\"doctor_id\":\"$DOCTOR_ID\",\"old_status\":\"new\",\"new_status\":\"done\"}"

echo -e "\n=== All checkpoints completed ==="
```

Run the script:
```bash
chmod +x test_all_checkpoints.sh
./test_all_checkpoints.sh
```

## Monitoring Commands (Keep these running during defense)

```bash
# Terminal 7: Redis monitor
docker exec -it assignment1_adp2-redis-1 redis-cli MONITOR

# Terminal 8: Check Redis keys
watch -n 1 'docker exec assignment1_adp2-redis-1 redis-cli KEYS "*"'

# Terminal 9: View all service logs
docker-compose logs -f
```

## Success Criteria Summary

| Checkpoint | Success Indicator | Command to Verify |
|------------|------------------|-------------------|
| 1 - Cache Hit | Second call: GET only, no SET | `redis-cli MONITOR` |
| 2 - Rate Limiter | Error after 100 requests | `for i in {1..150}; do grpcurl ...; done` |
| 3 - Job Queue | "enqueued" → "processing" → "success" | Check Notification Service logs |
| 4 - Idempotency | "Job already processed, dropping" | Check Notification Service logs |
| 5 - Dead Letter | 3 retries + "dead_letter" entry | Stop gateway before update |

This complete guide will help you demonstrate all checkpoints during defense!