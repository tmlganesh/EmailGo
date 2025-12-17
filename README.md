# Email Queue Service

A scalable email delivery system built in Go that allows clients to submit email jobs via a REST API. Jobs are queued, processed by background workers, and delivered via SMTP with support for retries, scheduling, bulk sending, and status tracking.

## 🚀 Features

- **REST API**: Submit email jobs and track their status
- **Background Workers**: Parallel email processing with configurable worker count
- **Job Queue**: In-memory queue with support for different queue implementations
- **Retry Mechanism**: Automatic retries with exponential backoff
- **Scheduling**: Schedule emails for future delivery
- **Bulk Sending**: Send emails to multiple recipients
- **Status Tracking**: Real-time job status monitoring
- **Database Persistence**: SQLite database with GORM
- **Docker Support**: Complete containerization setup
- **Health Checks**: Built-in health monitoring

## 📁 Project Structure

```
email-queue/
├── cmd/
│   └── main.go          # Application entry point
├── api/
│   ├── handlers.go      # HTTP request handlers
│   └── routes.go        # API route definitions
├── worker/
│   └── worker.go        # Background worker implementation
├── queue/
│   └── queue.go         # Queue interface and in-memory implementation
├── models/
│   └── job.go           # Data models and structures
├── db/
│   └── db.go            # Database operations
├── config/
│   └── config.go        # Configuration management
├── Dockerfile           # Docker build configuration
├── docker-compose.yml   # Docker Compose setup
├── .env.example         # Environment variables template
└── go.mod              # Go module dependencies
```

## 🛠️ Installation & Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd EmailGo
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your SMTP credentials
   ```

4. **Run the application**
   ```bash
   go run cmd/main.go
   ```

### Docker Setup

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up --build
   ```

2. **Or build manually**
   ```bash
   docker build -t email-queue .
   docker run -p 8080:8080 email-queue
   ```

## 🔧 Configuration

Configure the application using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `DATABASE_URL` | email_queue.db | SQLite database file path |
| `SMTP_HOST` | smtp.gmail.com | SMTP server host |
| `SMTP_PORT` | 587 | SMTP server port |
| `SMTP_USERNAME` | - | SMTP username (required) |
| `SMTP_PASSWORD` | - | SMTP password (required) |
| `SMTP_FROM` | - | From email address (required) |
| `WORKER_COUNT` | 3 | Number of worker processes |
| `MAX_RETRIES` | 3 | Maximum retry attempts |
| `RETRY_DELAY` | 5 | Retry delay in seconds |
| `QUEUE_SIZE` | 100 | Maximum queue size |

## 📝 API Documentation

### Submit Email Job

**POST** `/api/v1/send-email`

```json
{
  "to": ["user1@example.com", "user2@example.com"],
  "subject": "Welcome to our service!",
  "body": "Hello, thanks for joining us.",
  "html": "<h1>Hello, thanks for joining us</h1>",
  "attachments": ["invoice.pdf"],
  "send_at": "2025-09-01T15:30:00Z"
}
```

**Response:**
```json
{
  "job_id": "12345",
  "status": "pending"
}
```

### Check Job Status

**GET** `/api/v1/status/{job_id}`

**Response:**
```json
{
  "job_id": "12345",
  "status": "completed",
  "retries": 0,
  "created_at": "2025-08-30T10:00:00Z",
  "completed_at": "2025-08-30T10:01:10Z"
}
```

### List Jobs

**GET** `/api/v1/jobs?status=pending&limit=50`

**Response:**
```json
[
  {
    "job_id": "12345",
    "status": "pending",
    "to": "user1@example.com",
    "subject": "Welcome email",
    "send_at": "2025-08-30T10:00:00Z"
  }
]
```

### Health Check

**GET** `/health`

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-08-30T10:00:00Z",
  "queue_size": 5
}
```

## 🔄 Job Status Flow

1. **pending** → Job created and ready for processing
2. **scheduled** → Job scheduled for future delivery
3. **queued** → Job added to processing queue
4. **in-progress** → Job currently being processed
5. **completed** → Job successfully sent
6. **failed** → Job failed after max retries

## 🧪 Testing

### Manual Testing with curl

1. **Submit a test email:**
   ```bash
   curl -X POST http://localhost:8080/api/v1/send-email \
     -H "Content-Type: application/json" \
     -d '{
       "to": ["test@example.com"],
       "subject": "Test Email",
       "body": "This is a test email."
     }'
   ```

2. **Check job status:**
   ```bash
   curl http://localhost:8080/api/v1/status/{job_id}
   ```

3. **List all jobs:**
   ```bash
   curl http://localhost:8080/api/v1/jobs
   ```

## 🔒 SMTP Configuration

### Gmail Setup

1. Enable 2-factor authentication
2. Generate an App Password
3. Use the App Password as `SMTP_PASSWORD`

### Other Providers

- **Outlook/Hotmail**: smtp-mail.outlook.com:587
- **Yahoo**: smtp.mail.yahoo.com:587
- **Custom SMTP**: Configure according to your provider

## 🚀 Production Deployment

1. **Environment Setup**
   - Set proper SMTP credentials
   - Configure database persistence
   - Set appropriate worker count

2. **Security Considerations**
   - Use strong passwords
   - Implement rate limiting
   - Add authentication/authorization
   - Use HTTPS in production

3. **Monitoring**
   - Monitor health endpoint
   - Set up logging
   - Track queue size and processing time

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🐛 Troubleshooting

### Common Issues

1. **SMTP Authentication Failed**
   - Verify credentials
   - Check if 2FA is enabled (use app password)
   - Ensure SMTP server allows external connections

2. **Database Issues**
   - Check file permissions
   - Ensure directory exists
   - Verify SQLite is available

3. **Queue Full**
   - Increase `QUEUE_SIZE`
   - Add more workers
   - Implement Redis queue for scalability

### Logs

Check application logs for detailed error information:
```bash
docker-compose logs email-queue
```
