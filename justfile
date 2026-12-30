set shell := ["bash", "-euc"]

# List commands.
default:
    @just --list

# Start the Go API with file watching and Vite on the host.
dev:
    bash scripts/dev.sh

# Stop the development API.
dev-down:
    docker compose -f docker-compose.dev.yml down

# Follow development logs.
logs service="":
    docker compose -f docker-compose.dev.yml logs -f {{service}}

# Verify the frontend and run backend tests in Docker.
verify:
    pnpm verify
    docker compose -f docker-compose.dev.yml run --rm --no-deps backend go test ./...

# Build the production image locally.
prod-build:
    docker build --build-arg VITE_APP_VERSION -t mynu:local .

# Pull and start the published image.
up:
    docker compose up -d --pull always

# Stop the standalone deployment without removing data.
down:
    docker compose down

# Publish the next patch release.
release:
    bash scripts/release.sh patch

# Publish the next minor release.
minor:
    bash scripts/release.sh minor

# Publish the next major release.
major:
    bash scripts/release.sh major

# Remove development containers, volumes and the local image.
clean:
    docker compose -f docker-compose.dev.yml down -v
    -docker image rm mynu:local
