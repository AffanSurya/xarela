# XARELA 💰

<div align="center">
  <img src="public/logo.png" alt="XARELA Logo" width="200"/>
  
  ### Personal Financial Tracker & Crypto Portfolio Manager
  
  Track your crypto investments, monitor portfolio performance, and manage your financial journey all in one place.

[![Next.js](https://img.shields.io/badge/Next.js-16-black?style=for-the-badge&logo=next.js)](https://nextjs.org/)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.0-blue?style=for-the-badge&logo=typescript)](https://www.typescriptlang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-316192?style=for-the-badge&logo=postgresql)](https://www.postgresql.org/)

</div>

---

## 📋 Table of Contents

-   [Features](#-features)
-   [Tech Stack](#-tech-stack)
-   [Architecture](#-architecture)
-   [Getting Started](#-getting-started)
-   [Project Structure](#-project-structure)
-   [API Documentation](#-api-documentation)
-   [Development](#-development)
-   [Deployment](#-deployment)
-   [Contributing](#-contributing)
-   [License](#-license)

---

## ✨ Features

### Phase 1: Crypto Asset Tracking (Current)

-   **📊 Real-time Portfolio Dashboard**

    -   Live crypto price updates
    -   Portfolio value tracking
    -   Performance metrics and analytics
    -   Interactive charts and visualizations

-   **💼 Portfolio Management**

    -   Multi-platform asset tracking (Binance, Coinbase, etc.)
    -   Detailed holdings view with P&L
    -   Asset allocation analysis
    -   Risk assessment metrics

-   **📝 Transaction Management**

    -   Buy/Sell/Transfer transaction tracking
    -   Bulk import from CSV
    -   Transaction history with advanced filtering
    -   Automated P&L calculations

-   **📈 Advanced Analytics**

    -   Performance timeline analysis
    -   ROI tracking per asset
    -   Risk-return matrix
    -   Correlation analysis
    -   Tax reporting (capital gains/losses)

-   **🏢 Platform Management**
    -   Multiple exchange/wallet support
    -   Platform comparison tools
    -   Fee analysis
    -   API integration ready

### Phase 2: Coming Soon

-   💳 Monthly Expense Tracking
-   💼 Income Management
-   🎯 Financial Goals
-   📊 Net Worth Tracking

---

## 🛠 Tech Stack

### Frontend

-   **[Next.js 16](https://nextjs.org/)** - React framework with App Router
-   **[React 18](https://react.dev/)** - UI library
-   **[TypeScript](https://www.typescriptlang.org/)** - Type-safe JavaScript
-   **[TailwindCSS](https://tailwindcss.com/)** - Utility-first CSS framework
-   **[shadcn/ui](https://ui.shadcn.com/)** - Re-usable component library
-   **[Recharts](https://recharts.org/)** - Data visualization
-   **[React Query](https://tanstack.com/query)** - Data fetching & caching
-   **[Zustand](https://github.com/pmndrs/zustand)** - State management
-   **[React Hook Form](https://react-hook-form.com/)** - Form handling

### Backend

-   **[Go 1.21+](https://golang.org/)** - Programming language
-   **[Fiber v2](https://gofiber.io/)** - Express-inspired web framework
-   **[PostgreSQL 15](https://www.postgresql.org/)** - Primary database
-   **[GORM](https://gorm.io/)** - ORM for Go
-   **[JWT](https://jwt.io/)** - Authentication
-   **[Redis](https://redis.io/)** - Caching layer
-   **[WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket)** - Real-time price updates

### DevOps & Tools

-   **[Docker](https://www.docker.com/)** - Containerization
-   **[Docker Compose](https://docs.docker.com/compose/)** - Multi-container orchestration
-   **[GitHub Actions](https://github.com/features/actions)** - CI/CD
-   **[ESLint](https://eslint.org/)** - Code linting
-   **[Prettier](https://prettier.io/)** - Code formatting

---

## 🏗 Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Frontend                             │
│  ┌────────────┐  ┌────────────┐  ┌──────────────┐          │
│  │  Next.js   │  │  shadcn/ui │  │  TailwindCSS │          │
│  │  (App      │  │ Components │  │              │          │
│  │  Router)   │  └────────────┘  └──────────────┘          │
│  └────────────┘                                              │
│       │                                                       │
│       │ REST API / WebSocket                                 │
│       ▼                                                       │
│  ┌────────────────────────────────────────────────┐         │
│  │           API Gateway / Load Balancer           │         │
│  └────────────────────────────────────────────────┘         │
└──────────────────────────┬──────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────┐
│                        Backend                               │
│  ┌────────────────────────────────────────────────────┐     │
│  │              Fiber Web Framework                    │     │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐        │     │
│  │  │ Handlers │  │ Services │  │  Middleware│        │     │
│  │  └──────────┘  └──────────┘  └──────────┘        │     │
│  └────────────────────────────────────────────────────┘     │
│                           │                                   │
│       ┌──────────────────┼──────────────────┐               │
│       ▼                   ▼                   ▼               │
│  ┌──────────┐      ┌──────────┐      ┌──────────┐          │
│  │PostgreSQL│      │  Redis   │      │ External │          │
│  │ Database │      │  Cache   │      │   APIs   │          │
│  └──────────┘      └──────────┘      └──────────┘          │
│                                         (CoinGecko)          │
└─────────────────────────────────────────────────────────────┘
```

### Data Flow

1. **User Action** → Frontend (Next.js)
2. **API Request** → Backend (Fiber)
3. **Business Logic** → Services Layer
4. **Data Access** → Repository Layer
5. **Database Query** → PostgreSQL
6. **Response** → JSON to Frontend
7. **UI Update** → React Components

---

## 🚀 Getting Started

### Prerequisites

-   **Node.js** 18+ and npm/yarn/pnpm
-   **Go** 1.21+
-   **PostgreSQL** 15+
-   **Redis** 7+ (optional, for caching)
-   **Docker** & Docker Compose (optional)

### Installation

#### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/xarela.git
cd xarela
```

#### 2. Frontend Setup

```bash
cd frontend

# Install dependencies
npm install
# or
yarn install
# or
pnpm install

# Copy environment variables
cp .env.example .env.local

# Edit .env.local with your configuration
# NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

# Run development server
npm run dev
```

Frontend will be available at `http://localhost:3000`

#### 3. Backend Setup

```bash
cd backend

# Install dependencies
go mod download

# Copy environment variables
cp .env.example .env

# Edit .env with your configuration
# DB_HOST=localhost
# DB_PORT=5432
# DB_USER=xarela
# DB_PASSWORD=your_password
# DB_NAME=xarela_db
# JWT_SECRET=your_secret_key

# Run database migrations
go run cmd/migrate/main.go up

# Run development server
go run cmd/api/main.go
```

Backend will be available at `http://localhost:8080`

#### 4. Database Setup

```bash
# Create PostgreSQL database
createdb xarela_db

# Or using psql
psql -U postgres
CREATE DATABASE xarela_db;
\q

# Run migrations (from backend directory)
go run cmd/migrate/main.go up
```

---

## 📁 Project Structure

### Frontend Structure

```
frontend/
├── app/                      # Next.js App Router
│   ├── (auth)/              # Authentication pages
│   │   ├── login/
│   │   └── register/
│   ├── (dashboard)/         # Main app pages
│   │   ├── page.tsx         # Dashboard
│   │   ├── portfolio/       # Portfolio page
│   │   ├── transactions/    # Transactions page
│   │   ├── analytics/       # Analytics page
│   │   ├── platforms/       # Platforms page
│   │   └── settings/        # Settings page
│   ├── layout.tsx           # Root layout
│   └── globals.css          # Global styles
├── components/              # React components
│   ├── ui/                  # shadcn/ui components
│   ├── dashboard/           # Dashboard widgets
│   ├── portfolio/           # Portfolio components
│   ├── transactions/        # Transaction components
│   └── shared/              # Shared components
├── lib/                     # Utilities
│   ├── api.ts              # API client
│   ├── utils.ts            # Helper functions
│   └── hooks/              # Custom React hooks
├── stores/                  # Zustand stores
│   ├── authStore.ts
│   ├── portfolioStore.ts
│   └── settingsStore.ts
├── types/                   # TypeScript types
│   ├── portfolio.ts
│   ├── transaction.ts
│   └── user.ts
└── public/                  # Static assets
    ├── logo.png
    └── icons/
```

### Backend Structure

```
backend/
├── cmd/
│   ├── api/
│   │   └── main.go          # Application entry point
│   └── migrate/
│       └── main.go          # Database migrations
├── internal/
│   ├── handlers/            # HTTP request handlers
│   │   ├── auth.go
│   │   ├── portfolio.go
│   │   ├── transaction.go
│   │   ├── analytics.go
│   │   └── platform.go
│   ├── services/            # Business logic
│   │   ├── auth_service.go
│   │   ├── crypto_service.go
│   │   ├── price_service.go
│   │   └── calculator.go
│   ├── repository/          # Database layer
│   │   ├── user_repo.go
│   │   ├── portfolio_repo.go
│   │   └── transaction_repo.go
│   ├── models/              # Data models
│   │   ├── user.go
│   │   ├── transaction.go
│   │   ├── asset.go
│   │   └── platform.go
│   ├── middleware/          # Custom middleware
│   │   ├── auth.go
│   │   ├── cors.go
│   │   └── ratelimit.go
│   └── utils/
│       ├── response.go
│       ├── validator.go
│       └── jwt.go
├── pkg/                     # Public packages
│   ├── coingecko/          # CoinGecko API client
│   └── websocket/          # WebSocket handlers
├── config/
│   └── config.go           # Configuration management
├── migrations/             # SQL migrations
│   ├── 001_create_users_table.up.sql
│   ├── 001_create_users_table.down.sql
│   └── ...
├── .env.example
├── go.mod
├── go.sum
└── Dockerfile
```

---

## 📡 API Documentation

### Authentication

```http
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
GET  /api/v1/auth/me
```

### Portfolio

```http
GET    /api/v1/portfolio              # Get user portfolio
GET    /api/v1/portfolio/:assetId     # Get specific asset
POST   /api/v1/portfolio/sync-prices  # Sync current prices
```

### Transactions

```http
GET    /api/v1/transactions           # List all transactions
POST   /api/v1/transactions           # Create transaction
GET    /api/v1/transactions/:id       # Get transaction detail
PUT    /api/v1/transactions/:id       # Update transaction
DELETE /api/v1/transactions/:id       # Delete transaction
POST   /api/v1/transactions/import    # Bulk import
```

### Platforms

```http
GET    /api/v1/platforms              # List platforms
POST   /api/v1/platforms              # Add platform
GET    /api/v1/platforms/:id          # Get platform detail
PUT    /api/v1/platforms/:id          # Update platform
DELETE /api/v1/platforms/:id          # Delete platform
```

### Analytics

```http
GET    /api/v1/analytics/performance  # Portfolio performance
GET    /api/v1/analytics/roi          # ROI analysis
GET    /api/v1/analytics/risk         # Risk metrics
```

### Assets

```http
GET    /api/v1/assets/search?q=btc    # Search assets
GET    /api/v1/assets/:symbol/price   # Get asset price
```

### WebSocket

```
WS     /ws/prices                     # Real-time price updates
```

### Example Request/Response

**POST /api/v1/transactions**

Request:

```json
{
    "type": "buy",
    "asset": "BTC",
    "amount": 0.5,
    "pricePerUnit": 45000.0,
    "platform": "binance",
    "transactionDate": "2024-01-15T10:30:00Z",
    "fees": 22.5,
    "notes": "DCA purchase"
}
```

Response:

```json
{
    "status": "success",
    "data": {
        "id": "uuid-here",
        "type": "buy",
        "asset": "BTC",
        "amount": 0.5,
        "pricePerUnit": 45000.0,
        "totalValue": 22500.0,
        "platform": "binance",
        "transactionDate": "2024-01-15T10:30:00Z",
        "fees": 22.5,
        "notes": "DCA purchase",
        "createdAt": "2024-01-15T10:30:05Z"
    }
}
```

---

## 💻 Development

### Running with Docker

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down

# Rebuild containers
docker-compose up -d --build
```

### Running Tests

**Frontend Tests:**

```bash
cd frontend

# Run unit tests
npm run test

# Run E2E tests
npm run test:e2e

# Coverage report
npm run test:coverage
```

**Backend Tests:**

```bash
cd backend

# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services/...
```

### Code Quality

**Frontend:**

```bash
# Linting
npm run lint

# Format code
npm run format

# Type checking
npm run type-check
```

**Backend:**

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Static analysis
golangci-lint run
```

### Database Migrations

```bash
# Create new migration
cd backend
go run cmd/migrate/main.go create add_user_preferences_table

# Run migrations
go run cmd/migrate/main.go up

# Rollback migration
go run cmd/migrate/main.go down

# Migration status
go run cmd/migrate/main.go status
```

---

## 🚢 Deployment

### Environment Variables

**Frontend (.env.production):**

```env
NEXT_PUBLIC_API_URL=https://api.xarela.com/api/v1
NEXT_PUBLIC_WS_URL=wss://api.xarela.com/ws
NEXT_PUBLIC_APP_NAME=XARELA
```

**Backend (.env.production):**

```env
ENV=production
PORT=8080

# Database
DB_HOST=your-db-host
DB_PORT=5432
DB_USER=xarela_prod
DB_PASSWORD=strong_password_here
DB_NAME=xarela_production
DB_SSL_MODE=require

# Redis
REDIS_HOST=your-redis-host
REDIS_PORT=6379
REDIS_PASSWORD=redis_password

# JWT
JWT_SECRET=super_secret_key_change_in_production
JWT_EXPIRY=24h

# External APIs
COINGECKO_API_KEY=your_coingecko_api_key

# CORS
ALLOWED_ORIGINS=https://xarela.com,https://www.xarela.com

# Rate Limiting
RATE_LIMIT_PER_MINUTE=100
```

### Docker Production Build

```bash
# Build frontend
cd frontend
docker build -t xarela-frontend:latest .

# Build backend
cd backend
docker build -t xarela-backend:latest .

# Run with docker-compose
docker-compose -f docker-compose.prod.yml up -d
```

### Deploy to Cloud

**Vercel (Frontend):**

```bash
cd frontend
vercel --prod
```

**Fly.io / Railway (Backend):**

```bash
cd backend
fly deploy
# or
railway up
```

---

## 🤝 Contributing

We welcome contributions! Please follow these steps:

1. **Fork the repository**
2. **Create a feature branch** (`git checkout -b feature/amazing-feature`)
3. **Commit your changes** (`git commit -m 'Add some amazing feature'`)
4. **Push to the branch** (`git push origin feature/amazing-feature`)
5. **Open a Pull Request**

### Coding Standards

-   Follow the existing code style
-   Write meaningful commit messages
-   Add tests for new features
-   Update documentation as needed
-   Ensure all tests pass before submitting PR

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 👥 Authors

-   **Your Name** - _Initial work_ - [YourGitHub](https://github.com/yourusername)

---

## 🙏 Acknowledgments

-   [CoinGecko](https://www.coingecko.com/) for cryptocurrency data API
-   [shadcn/ui](https://ui.shadcn.com/) for the beautiful component library
-   [Fiber](https://gofiber.io/) for the fast Go web framework
-   All contributors who help improve XARELA

---

## 📞 Support

-   **Documentation**: [docs.xarela.com](https://docs.xarela.com)
-   **Issues**: [GitHub Issues](https://github.com/yourusername/xarela/issues)
-   **Discussions**: [GitHub Discussions](https://github.com/yourusername/xarela/discussions)
-   **Email**: support@xarela.com

---

## 🗺 Roadmap

### Phase 1: Crypto Tracking ✅ (Current)

-   [x] Portfolio management
-   [x] Transaction tracking
-   [x] Real-time price updates
-   [x] Analytics dashboard
-   [x] Platform management

### Phase 2: Financial Tracking (Q2 2024)

-   [ ] Monthly expense tracking
-   [ ] Income management
-   [ ] Budget planning
-   [ ] Financial reports

### Phase 3: Advanced Features (Q3 2024)

-   [ ] Investment portfolio (stocks, bonds)
-   [ ] Financial goals tracking
-   [ ] Net worth timeline
-   [ ] AI-powered insights

### Phase 4: Mobile & Integrations (Q4 2024)

-   [ ] Mobile app (React Native)
-   [ ] Bank account integrations
-   [ ] Export to accounting software
-   [ ] Multi-user support

---

<div align="center">
  Made with ❤️ by the XARELA Team
  
  ⭐ Star us on GitHub — it motivates us a lot!
</div>
