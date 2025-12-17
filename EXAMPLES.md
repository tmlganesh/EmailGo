# Email Queue Service - Quick Start Examples

This document provides quick examples to test the Email Queue Service.

## Prerequisites

1. **Install Go**: Download from https://golang.org/dl/
2. **Configure SMTP**: Edit `.env` file with your email credentials
3. **Run Setup**: Execute `.\setup.ps1` (Windows) or equivalent for your OS

## Starting the Service

```bash
# Option 1: Run directly with Go
go run cmd/main.go

# Option 2: Build and run binary
go build -o email-queue cmd/main.go
./email-queue

# Option 3: Docker
docker-compose up --build
```

## API Examples

### 1. Health Check

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-08-30T10:00:00Z",
  "queue_size": 0
}
```

### 2. Send Simple Email

```bash
curl -X POST http://localhost:8080/api/v1/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["recipient@example.com"],
    "subject": "Test Email",
    "body": "This is a test email from the Email Queue Service."
  }'
```

**Expected Response:**
```json
{
  "job_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "pending"
}
```

### 3. Send HTML Email with Multiple Recipients

```bash
curl -X POST http://localhost:8080/api/v1/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["user1@example.com", "user2@example.com"],
    "subject": "Welcome to Our Service!",
    "body": "Welcome! Thanks for joining our service.",
    "html": "<h1>Welcome!</h1><p>Thanks for joining our service.</p><p>Best regards,<br>The Team</p>"
  }'
```

### 4. Schedule Email for Later

```bash
curl -X POST http://localhost:8080/api/v1/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["recipient@example.com"],
    "subject": "Scheduled Email",
    "body": "This email was scheduled for future delivery.",
    "send_at": "2025-09-01T15:30:00Z"
  }'
```

### 5. Check Job Status

```bash
# Replace {job_id} with actual job ID from previous responses
curl http://localhost:8080/api/v1/status/{job_id}
```

**Expected Response:**
```json
{
  "job_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "completed",
  "retries": 0,
  "created_at": "2025-08-30T10:00:00Z",
  "completed_at": "2025-08-30T10:01:30Z"
}
```

### 6. List All Jobs

```bash
curl http://localhost:8080/api/v1/jobs
```

### 7. Filter Jobs by Status

```bash
# List only pending jobs
curl http://localhost:8080/api/v1/jobs?status=pending

# List only completed jobs
curl http://localhost:8080/api/v1/jobs?status=completed

# List with limit
curl http://localhost:8080/api/v1/jobs?limit=10
```

## PowerShell Examples (Windows)

If you prefer PowerShell over curl:

### Send Email with PowerShell

```powershell
$body = @{
    to = @("recipient@example.com")
    subject = "Test Email"
    body = "This is a test email."
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/send-email" `
  -Method POST `
  -Body $body `
  -ContentType "application/json"
```

### Check Status with PowerShell

```powershell
$jobId = "your-job-id-here"
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/status/$jobId" -Method GET
```

## Testing with Different SMTP Providers

### Gmail Configuration

```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password
SMTP_FROM=your_email@gmail.com
```

**Note**: Use App Password, not your regular Gmail password.

### Outlook/Hotmail Configuration

```env
SMTP_HOST=smtp-mail.outlook.com
SMTP_PORT=587
SMTP_USERNAME=your_email@outlook.com
SMTP_PASSWORD=your_password
SMTP_FROM=your_email@outlook.com
```

### Yahoo Mail Configuration

```env
SMTP_HOST=smtp.mail.yahoo.com
SMTP_PORT=587
SMTP_USERNAME=your_email@yahoo.com
SMTP_PASSWORD=your_app_password
SMTP_FROM=your_email@yahoo.com
```

## Troubleshooting

### Common Issues

1. **"SMTP Authentication Failed"**
   - Check username/password
   - For Gmail, use App Password
   - Verify SMTP settings

2. **"Connection Refused"**
   - Check if service is running on correct port
   - Verify firewall settings

3. **"Queue Full"**
   - Increase QUEUE_SIZE in .env
   - Add more workers (WORKER_COUNT)

### Checking Logs

The service logs important information to stdout. Look for:
- Worker startup messages
- Job processing status
- SMTP connection errors
- Database operations

### Monitoring Queue

Check the health endpoint to monitor queue size:
```bash
curl http://localhost:8080/health
```

The `queue_size` field shows how many jobs are waiting to be processed.

## Advanced Usage

### Bulk Email Example

```bash
curl -X POST http://localhost:8080/api/v1/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "to": [
      "user1@example.com",
      "user2@example.com", 
      "user3@example.com",
      "user4@example.com",
      "user5@example.com"
    ],
    "subject": "Bulk Newsletter",
    "html": "<h1>Monthly Newsletter</h1><p>Here are this month'\''s updates...</p>"
  }'
```

### Email with Scheduling

```bash
# Schedule email for next Monday at 9 AM
curl -X POST http://localhost:8080/api/v1/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["team@company.com"],
    "subject": "Weekly Report",
    "body": "Please find the weekly report attached.",
    "send_at": "2025-09-08T09:00:00Z"
  }'
```

This will create a job with status "scheduled" that will be automatically moved to the queue when the scheduled time arrives.
