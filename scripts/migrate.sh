#!/bin/bash
set -e

echo "🔄 MAAGI Database Migration Script"
echo "=================================="

# Check environment
ENV=${APP_ENV:-development}
echo "Environment: $ENV"

# Function to detect container runtime
detect_runtime() {
    if command -v podman-compose &> /dev/null; then
        echo "podman-compose"
    elif command -v docker-compose &> /dev/null; then
        echo "docker-compose"
    elif command -v docker &> /dev/null && docker compose version &> /dev/null; then
        echo "docker compose"
    else
        echo "❌ Error: No container runtime found (podman-compose or docker-compose required)"
        exit 1
    fi
}

# Set the runtime
RUNTIME=$(detect_runtime)
echo "Using runtime: $RUNTIME"

# Step 1: Stop services
echo "⏹️  Stopping services..."
$RUNTIME down

# Step 2: Backup database (if exists and running)
if $RUNTIME ps | grep -q postgres; then
    echo "💾 Creating backup..."
    $RUNTIME exec postgres pg_dump -U maagi_user maagi_db > backup_$(date +%Y%m%d_%H%M%S).sql || echo "⚠️ Could not create backup (database might not exist yet)"
fi

# Step 3: Clean volumes (DEVELOPMENT ONLY)
if [ "$ENV" = "development" ]; then
    read -p "🗑️  Clean development volumes? This will DELETE all data! (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "🗑️  Cleaning development volumes..."
        if [[ "$RUNTIME" == "podman-compose" ]]; then
            podman volume rm maagi_postgres_data_vol 2>/dev/null || true
        else
            docker volume rm maagi_postgres_data_vol 2>/dev/null || true
        fi
    else
        echo "📦 Keeping existing volumes"
    fi
fi

# Step 4: Start infrastructure services
echo "🚀 Starting infrastructure services..."
$RUNTIME up -d postgres nats redis

# Step 5: Wait for PostgreSQL
echo "⏳ Waiting for PostgreSQL to be ready..."
MAX_TRIES=30
COUNTER=0
while [ $COUNTER -lt $MAX_TRIES ]; do
    if $RUNTIME exec postgres pg_isready -U maagi_user &>/dev/null; then
        echo "✅ PostgreSQL is ready"
        break
    fi
    COUNTER=$((COUNTER+1))
    echo "   Waiting... ($COUNTER/$MAX_TRIES)"
    sleep 2
done

if [ $COUNTER -eq $MAX_TRIES ]; then
    echo "❌ PostgreSQL failed to start"
    $RUNTIME logs postgres
    exit 1
fi

# Step 6: Verify infrastructure setup
echo "🔍 Verifying database infrastructure..."
sleep 3  # Give time for init scripts to run

SCHEMAS=$($RUNTIME exec postgres psql -U maagi_user -d maagi_db -t -c "SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name IN ('auth', 'user_management', 'tenant', 'property', 'owner', 'financial', 'rental', 'maintenance', 'tax')" 2>/dev/null || echo "0")

if [ "$SCHEMAS" -eq "9" ]; then
    echo "✅ All 9 schemas created successfully"
else
    echo "⚠️ Only $SCHEMAS/9 schemas found (this is normal on first run)"
fi

# Step 7: Build and start application (will run migrations)
echo "🎯 Building and starting application with migrations..."
$RUNTIME up -d --build app

# Step 8: Wait for application to start
echo "⏳ Waiting for application to initialize..."
sleep 10

# Step 9: Check migration status
echo "📊 Checking migration status..."
echo ""
echo "=== Recent Application Logs ==="
$RUNTIME logs app 2>&1 | tail -30 | grep -E "(infrastructure|[Mm]igration|[Ss]eed|[Dd]atabase|✅|❌|⚠️)" || echo "No migration logs found yet"

# Step 10: Verify health
echo ""
echo "🏥 Checking application health..."
MAX_HEALTH_TRIES=10
HEALTH_COUNTER=0
while [ $HEALTH_COUNTER -lt $MAX_HEALTH_TRIES ]; do
    if curl -f http://localhost:8080/health 2>/dev/null; then
        echo ""
        echo "✅ Application is healthy!"
        break
    fi
    HEALTH_COUNTER=$((HEALTH_COUNTER+1))
    echo "   Waiting for health check... ($HEALTH_COUNTER/$MAX_HEALTH_TRIES)"
    sleep 3
done

# Step 11: Show final status
echo ""
echo "=== Final Status ==="
$RUNTIME ps

# Step 12: Show table counts
echo ""
echo "=== Database Tables per Schema ==="
$RUNTIME exec postgres psql -U maagi_user -d maagi_db -c "
SELECT table_schema, COUNT(*) as table_count
FROM information_schema.tables
WHERE table_schema NOT IN ('pg_catalog', 'information_schema', 'public')
GROUP BY table_schema
ORDER BY table_schema;" 2>/dev/null || echo "Could not query tables"

echo ""
echo "✅ Migration script complete!"
echo ""
echo "Next steps:"
echo "  - Check logs: $RUNTIME logs app"
echo "  - Test API: curl http://localhost:8080/api/v1/properties"
echo "  - View database: psql -h localhost -U maagi_user -d maagi_db"
echo ""
echo "If there are issues:"
echo "  - Rollback: $RUNTIME down && cp docker-compose.yml.backup docker-compose.yml"
echo "  - Restore DB: psql -h localhost -U maagi_user -d maagi_db < backup_YYYYMMDD_HHMMSS.sql"