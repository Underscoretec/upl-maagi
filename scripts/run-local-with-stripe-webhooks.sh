#!/bin/zsh

# Run API locally and listen to Stripe webhooks via Stripe CLI
# - Loads env from .env.local
# - Fetches STRIPE_SIGNING_SECRET from Stripe CLI and exports for the API
# - Forwards events to /api/v1/payments/webhooks/stripe

set -e

echo "🚀 Starting MAAGI API with Stripe webhooks (local)"

if [ ! -f ".env.local" ]; then
  echo "❌ .env.local not found. Please create it (see .env.local)."
  exit 1
fi

echo "📋 Loading environment from .env.local..."
set -a
source .env.local
set +a

# Ensure required dev services are running (Postgres, NATS, Redis)
if ! podman ps | grep -q maagi-postgres-dev; then
  echo "🔧 Starting dev services via Podman Compose..."
  podman-compose -f docker-compose.dev.yml up -d postgres nats redis
  sleep 5
fi

# Determine webhook endpoint and server address
SERVER_ADDR=${SERVER_HOST:-localhost}:${SERVER_PORT:-8080}
WEBHOOK_PATH="/api/v1/payments/webhooks/stripe"
FORWARD_URL="http://${SERVER_ADDR}${WEBHOOK_PATH}"

echo "🔐 Obtaining Stripe signing secret and starting listener..."

# Get signing secret from Stripe CLI
if ! command -v stripe >/dev/null 2>&1; then
  echo "❌ Stripe CLI not found. Install with: brew install stripe/stripe-cli/stripe"
  exit 1
fi

# Fetch secret without starting a persistent listener yet
export STRIPE_SIGNING_SECRET=$(stripe listen --print-secret)
if [ -z "$STRIPE_SIGNING_SECRET" ]; then
  echo "❌ Failed to obtain STRIPE_SIGNING_SECRET from Stripe CLI."
  exit 1
fi
echo "✅ STRIPE_SIGNING_SECRET obtained"

echo "🔧 Starting API server..."
# Run API with env provided by .env.local plus STRIPE_SIGNING_SECRET
STRIPE_SIGNING_SECRET=$STRIPE_SIGNING_SECRET \
  go run ./cmd/api &
API_PID=$!

sleep 3
echo "🧪 API running at http://$SERVER_ADDR"

echo "📨 Starting Stripe webhook forwarding to $FORWARD_URL"
# Start stripe listen in foreground (user can Ctrl+C to stop) with common payment events
stripe listen \
  --forward-to "$FORWARD_URL" \
  --events payment_intent.succeeded,payment_intent.payment_failed,checkout.session.completed

echo "🛑 Stopping API..."
kill $API_PID || true
wait $API_PID 2>/dev/null || true
echo "✅ Shutdown complete"
