FROM --platform=$BUILDPLATFORM node:24.15.0-alpine AS frontend
WORKDIR /app
RUN npm install -g pnpm@11.17.0
COPY package.json pnpm-lock.yaml ./
RUN HUSKY=0 pnpm install --frozen-lockfile
COPY vite.config.ts tsconfig.json ./
COPY frontend/ frontend/
COPY scripts/offline.mjs scripts/
ARG VITE_APP_VERSION
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.25.5-alpine3.23 AS backend
ARG TARGETOS
ARG TARGETARCH
WORKDIR /app
COPY backend/ ./
COPY --from=frontend /app/frontend/dist/ static/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /mynu ./cmd/mynu

FROM scratch
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=backend /mynu /mynu
EXPOSE 8080
ENTRYPOINT ["/mynu"]
