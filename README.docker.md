# Docker Setup for Kakebarai Wallet

This document explains how to run the Kakebarai Wallet system using Docker.

## Prerequisites

- Docker Desktop installed and running
- Docker Compose (included with Docker Desktop)
- Git (for cloning the repository)

## Quick Start

### Production Environment

1. **Build and start all services**:
   ```bash
   make prod-build
   ```

2. **Access the application**:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080/api/v1
   - Database: localhost:5432

3. **Stop the services**:
   ```bash
   make prod-down
   ```

### Development Environment

1. **Start development environment with hot reload**:
   ```bash
   make dev-build
   ```

2. **Access the application**:
   - Frontend: http://localhost:3000 (with Next.js dev server)
   - Backend API: http://localhost:8080/api/v1 (with Air hot reload)
   - Database: localhost:5432

3. **Stop the development environment**:
   ```bash
   make dev-down
   ```

## Available Commands

### Environment Management
- `make dev` - Start development environment
- `make dev-build` - Build and start development environment
- `make dev-down` - Stop development environment
- `make dev-clean` - Stop and remove development volumes

- `make prod` - Start production environment
- `make prod-build` - Build and start production environment
- `make prod-down` - Stop production environment
- `make prod-clean` - Stop and remove production volumes

### Logging and Debugging
- `make logs` - View logs for all services
- `make logs-backend` - View backend logs
- `make logs-frontend` - View frontend logs
- `make logs-db` - View database logs

### Shell Access
- `make db-shell` - Connect to database shell
- `make backend-shell` - Connect to backend container shell
- `make frontend-shell` - Connect to frontend container shell

### Testing
- `make test-backend` - Run backend tests
- `make test-backend-verbose` - Run backend tests with verbose output

### Database Management
- `make migrate-up` - Run database migrations
- `make migrate-down` - Rollback migrations (manual)

### Building
- `make build-backend` - Build backend Docker image
- `make build-frontend` - Build frontend Docker image
- `make build-all` - Build all Docker images

### Cleanup
- `make clean` - Clean all Docker resources

## Environment Configuration

### Environment Variables

Create a `.env` file in the project root based on `.env.example`:

```env
# Database Configuration
DATABASE_URL=postgres://kakebarai:kakebarai_password@localhost:5432/kakebarai_wallet?sslmode=disable
POSTGRES_USER=kakebarai
POSTGRES_PASSWORD=kakebarai_password
POSTGRES_DB=kakebarai_wallet

# Backend Configuration
BACKEND_PORT=8080
GIN_MODE=release

# Frontend Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NODE_ENV=production
```

### Production vs Development

**Production Configuration**:
- Uses multi-stage Docker builds for smaller images
- Runs optimized builds
- No hot reload
- Uses standalone Next.js output

**Development Configuration**:
- Includes development tools (Air for Go, Next.js dev server)
- Mounts source code as volumes for hot reload
- Includes debugging tools
- Faster startup times for development

## Service Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │────│    Backend      │────│   PostgreSQL    │
│   (Next.js)     │    │     (Go)        │    │   (Database)    │
│   Port: 3000    │    │   Port: 8080    │    │   Port: 5432    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Network Configuration

All services run on a custom Docker network `kakebarai-network` that allows:
- Frontend to communicate with Backend via container names
- Backend to communicate with Database via container names
- External access through exposed ports

### Data Persistence

- PostgreSQL data is persisted using Docker volumes
- Database migrations are automatically applied on startup
- Development and production use separate volumes

## Database Migrations

Database migrations are automatically applied when the PostgreSQL container starts:

1. `001_initial_schema.sql` - Creates main tables (wallets, charges, payments, etc.)
2. `002_reconciliation_schema.sql` - Creates reconciliation and audit tables

To manually run migrations:
```bash
make migrate-up
```

## Troubleshooting

### Common Issues

1. **Port already in use**:
   ```bash
   # Check what's using the port
   netstat -tulpn | grep :3000
   # Kill the process or change port in docker-compose.yml
   ```

2. **Database connection issues**:
   ```bash
   # Check if PostgreSQL container is running
   docker-compose ps
   # Check database logs
   make logs-db
   ```

3. **Frontend not connecting to backend**:
   - Verify `NEXT_PUBLIC_API_URL` in environment variables
   - Check if backend container is accessible: `make logs-backend`

4. **Build failures**:
   ```bash
   # Clean Docker resources and rebuild
   make clean
   make dev-build
   ```

### Accessing Services

**Database Access**:
```bash
# Using make command
make db-shell

# Or directly with docker
docker-compose exec postgres psql -U kakebarai -d kakebarai_wallet
```

**Backend Container**:
```bash
# Using make command
make backend-shell

# Or directly with docker
docker-compose exec backend /bin/sh
```

**Check Service Status**:
```bash
docker-compose ps
```

### Performance Tips

1. **Development**:
   - Use `docker-compose.dev.yml` for faster development cycles
   - Mount volumes for hot reload instead of rebuilding containers

2. **Production**:
   - Use multi-stage builds to minimize image size
   - Run containers with restart policies
   - Use Docker BuildKit for faster builds

## Security Considerations

1. **Change default passwords** in production
2. **Use environment files** for sensitive configuration
3. **Enable SSL/HTTPS** for production deployments
4. **Restrict database access** to backend containers only
5. **Use secrets management** for production environments

## Monitoring

To monitor the system:

```bash
# View real-time logs
make logs

# Check container resource usage
docker stats

# View container health
docker-compose ps
```