# Frontend assets
FROM node:22-bookworm AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY resources ./resources
COPY vite.config.ts tsconfig.json ./
COPY public ./public
RUN npm run build

# Go binary
FROM golang:1.27-bookworm AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app .

# Runtime
FROM debian:bookworm-slim
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=backend /out/app ./app
COPY --from=backend /app/public ./public
COPY --from=backend /app/storage ./storage
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh ./app \
	&& mkdir -p storage/app/public storage/app/private storage/framework/sessions storage/logs \
	&& chmod -R 777 storage
ENV APP_ENV=production \
	APP_DEBUG=false \
	SERVER_HOST=0.0.0.0 \
	INERTIA_SSR=false
EXPOSE 8000
ENTRYPOINT ["/entrypoint.sh"]
