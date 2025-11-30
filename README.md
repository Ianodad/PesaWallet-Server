# PesaWallet Backend - Go + Fiber + GORM

A scalable, microservice-ready backend for PesaWallet built with Go, Fiber, and PostgreSQL (Supabase).

## 🏗️ Architecture

This backend follows a clean architecture pattern with:

- **Fiber** - Fast HTTP framework for API server
- **GORM** - ORM for database operations with Supabase Postgres
- **Pluggable AI Providers** - Support for Google Gemini, Anthropic Claude, and custom AI services
- **WebSocket** - Real-time sync capabilities (can be decoupled as separate service)
- **Background Workers** - Async processing of AI categorization and tasks
- **Docker** - Containerized microservices

## 📁 Project Structure

```
pesawallet-backend/
├── cmd/                          # Entry points for different services
│   ├── api/                      # HTTP/REST API Server (Fiber)
│   ├── websocket/                # Real-time WebSocket Service
│   └── worker/                   # Background Job Worker
│
├── internal/                     # Internal application logic
│   ├── api/handler/              # Fiber HTTP handlers
│   ├── transaction/              # Transaction domain logic
│   │   ├── service.go            # Business logic + AI integration
│   │   └── repository.go         # Data access (GORM ↔ Supabase)
│   │
│   ├── ai/                       # Pluggable AI system
│   │   ├── provider.go           # AIProvider interface
│   │   ├── service.go            # AI orchestration with fallback
│   │   └── providers/
│   │       ├── gemini.go         # Google Gemini API client
│   │       ├── claude.go         # Anthropic Claude API client
│   │       └── custom.go         # Custom Python/gRPC ML service
│   │
│   ├── worker/                   # Background jobs
│   │   └── supabase_client.go    # Supabase Edge Functions/Storage
│   │
│   └── config/                   # Configuration and models
│       ├── database.go           # GORM + Supabase connection
│       ├── config.go             # Environment config
│       └── models/               # GORM models
│
└── pkg/                          # Public/reusable utilities
    └── utils/                    # JWT, response helpers, validators
```

## 🚀 Features

### ✅ Core Features
- **Transaction Sync** - Sync transactions from mobile app (SMS-based M-Pesa, bank, utilities)
- **Multi-Device Support** - Master-slave architecture for businesses
- **AI Categorization** - Automatic transaction categorization with multiple AI providers
- **Real-time Sync** - WebSocket support for instant updates
- **Analytics** - Transaction summaries, insights, predictions, anomaly detection
- **Chama Support** - Investment pools (rotating savings groups)

### 🤖 AI Capabilities
- **Multiple Providers** - Google Gemini, Anthropic Claude, Custom ML service
- **Automatic Fallback** - If preferred provider fails, fallback to alternatives
- **Transaction Categorization** - Auto-categorize into 15+ categories
- **Insights Generation** - AI-powered spending patterns and suggestions
- **Expense Prediction** - Predict future expenses based on history
- **Anomaly Detection** - Detect unusual transactions

### 📊 Transaction Sources Supported
- M-Pesa (all transaction types)
- Banks: KCB, Equity, NCBA, etc.
- Utilities: Kenya Power, Safaricom
- Internet: Zuku, Safaricom Fiber

## 🛠️ Tech Stack

| Component | Technology |
|-----------|-----------|
| **Language** | Go 1.24 |
| **Web Framework** | Fiber v2 |
| **ORM** | GORM |
| **Database** | PostgreSQL (Supabase) |
| **AI Providers** | Google Gemini, Anthropic Claude |
| **Real-time** | WebSocket (Fiber Contrib) |
| **Authentication** | JWT |
| **Containerization** | Docker, Docker Compose |
| **Orchestration** | Kubernetes (ready) |

## 📋 Prerequisites

- Go 1.24+
- PostgreSQL (or Supabase account)
- Docker & Docker Compose (optional)
- API Keys for AI providers (optional):
  - Google Gemini API Key
  - Anthropic Claude API Key

## ⚙️ Installation

### 1. Clone the repository

```bash
git clone <repository-url>
cd PesaWallet-Server
```

### 2. Install dependencies

```bash
go mod download
```

**Note:** If you encounter network issues with Google API packages, you can proceed without them. The backend will work with Claude AI provider or use fallback categorization.

### 3. Setup environment variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` and configure:

```env
# Database (Supabase)
SUPABASE_DB_URI=postgresql://postgres:password@db.supabase.co:5432/postgres

# JWT
JWT_SECRET=your-super-secret-jwt-key

# AI Providers (at least one required)
GEMINI_API_KEY=your-gemini-api-key
CLAUDE_API_KEY=your-claude-api-key

# Supabase (optional, for edge functions/storage)
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-anon-key
SUPABASE_SERVICE_KEY=your-service-key
```

### 4. Run database migrations

```bash
go run cmd/api/main.go
```

The server will automatically run migrations on startup.

## 🏃 Running the Services

### Option 1: Run individually

```bash
# API Server (port 3000)
go run cmd/api/main.go

# WebSocket Server (port 8080)
go run cmd/websocket/main.go

# Background Worker
go run cmd/worker/main.go
```

### Option 2: Docker Compose (recommended)

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

Services will be available at:
- API: http://localhost:3000
- WebSocket: ws://localhost:8080/ws
- PostgreSQL: localhost:5432
- Redis: localhost:6379

## 📡 API Endpoints

### Health Check
```
GET /health
```

### Transactions

#### Sync Transactions
```
POST /api/v1/transactions/sync
Authorization: Bearer <token>

{
  "device_id": 1,
  "transactions": [
    {
      "transaction_type": "sent",
      "transaction_source": "mpesa",
      "amount": 1000,
      "currency": "KES",
      "transaction_code": "RFK1234567",
      "transaction_date": "2024-01-15T10:30:00Z",
      ...
    }
  ]
}
```

#### Get Transactions
```
GET /api/v1/transactions?limit=50&offset=0&type=sent&category=food
Authorization: Bearer <token>
```

#### Get Summary
```
GET /api/v1/transactions/summary?period=month
Authorization: Bearer <token>
```

#### Get AI Insights
```
GET /api/v1/transactions/insights?period=month
Authorization: Bearer <token>
```

#### Predict Expenses
```
GET /api/v1/transactions/predict?period=next_month
Authorization: Bearer <token>
```

#### Detect Anomalies
```
GET /api/v1/transactions/anomalies
Authorization: Bearer <token>
```

## 🧪 Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 🏗️ Database Models

### User
- Email, phone, password
- Subscription tier (free, starter, business)
- AI provider preference
- WhatsApp integration settings

### Device
- Master/Slave architecture
- Device info (model, OS, app version)
- Permissions and roles
- SMS parsing capabilities

### Transaction
- All transaction types (sent, received, paybill, buygoods, etc.)
- Multiple sources (M-Pesa, banks, utilities)
- AI-generated fields (category, tags, description)
- Anomaly detection flags

### Chama (Investment Pools)
- Treasurer and chairman roles
- Slot-based contributions
- Payout scheduling
- Contribution tracking

## 🤖 AI Provider Configuration

### Google Gemini
```env
GEMINI_API_KEY=your-api-key
GEMINI_MODEL=gemini-pro
```

### Anthropic Claude
```env
CLAUDE_API_KEY=your-api-key
CLAUDE_MODEL=claude-3-sonnet-20240229
```

### Custom AI Service (gRPC)
```env
CUSTOM_AI_GRPC_URL=localhost:50051
CUSTOM_AI_ENABLED=true
```

The system will automatically use the first available provider. If a provider fails, it falls back to the next available one.

## 🔧 Development

### Project Guidelines
- Follow Go best practices and conventions
- Use interfaces for testability
- Keep handlers thin, logic in services
- Use repository pattern for data access
- Write tests for critical business logic

### Adding New Features

1. **New Model**: Add to `internal/config/models/`
2. **New Repository**: Implement in domain package (e.g., `internal/transaction/`)
3. **New Service**: Add business logic in service layer
4. **New Handler**: Create in `internal/api/handler/`
5. **New Route**: Register in `cmd/api/main.go`

## 🚢 Deployment

### Docker Build

```bash
# Build all services
docker build --target api -t pesawallet-api .
docker build --target websocket -t pesawallet-websocket .
docker build --target worker -t pesawallet-worker .
```

### Environment-specific Builds

```bash
# Production build
ENVIRONMENT=production go build -o bin/api cmd/api/main.go

# Development build with debugging
go build -gcflags="all=-N -l" -o bin/api-debug cmd/api/main.go
```

## 📊 Performance

Expected performance metrics:
- **API Response Time**: <50ms (avg)
- **Transaction Sync**: 1000+ transactions/second
- **WebSocket Connections**: 10,000+ concurrent
- **AI Categorization**: ~500ms per transaction

## 🔒 Security

- JWT authentication for all protected routes
- Password hashing with bcrypt
- SQL injection protection via GORM
- CORS configuration for web clients
- Environment-based secrets management
- Rate limiting (TODO)
- API key rotation (TODO)

## 🐛 Troubleshooting

### Database Connection Issues
```bash
# Check database connectivity
psql $SUPABASE_DB_URI

# Verify connection string format
postgresql://user:password@host:port/database
```

### AI Provider Errors
- Ensure API keys are valid
- Check quota/rate limits
- Verify network connectivity to AI APIs
- Review provider-specific error messages

### WebSocket Connection Issues
- Verify WebSocket port is open (8080)
- Check CORS settings
- Ensure proper upgrade headers

## 📝 TODO

- [ ] Add authentication endpoints (register, login, refresh)
- [ ] Implement rate limiting
- [ ] Add API documentation (Swagger/OpenAPI)
- [ ] Implement user repository and service
- [ ] Add device management endpoints
- [ ] Implement Chama endpoints
- [ ] Add Redis caching
- [ ] Implement WhatsApp notifications
- [ ] Add email verification
- [ ] Export functionality (CSV, Excel)
- [ ] Prometheus metrics
- [ ] Kubernetes deployment configs

## 📄 License

MIT License

## 🤝 Contributing

Contributions welcome! Please open an issue or PR.

---

**Built with ❤️ for East Africa**
