# syntax=docker/dockerfile:1
# ─────────────────────────────────────────────────────────────────────────────
# Stage 1 — deps: install production + dev dependencies
# Separated from the builder stage so that the npm ci layer is cached
# independently of source code. Re-runs only when package-lock.json changes.
# ─────────────────────────────────────────────────────────────────────────────
FROM node:22-alpine AS deps

# libc6-compat is required by some native Node addons on Alpine (musl libc)
RUN apk add --no-cache libc6-compat

WORKDIR /app

COPY package.json package-lock.json ./

# BuildKit cache mount keeps the npm cache between builds without baking it
# into the image layer — speeds up installs without bloating the image
RUN --mount=type=cache,target=/root/.npm \
    npm ci

# ─────────────────────────────────────────────────────────────────────────────
# Stage 2 — builder: compile TypeScript and bundle with Vite
# ─────────────────────────────────────────────────────────────────────────────
FROM node:22-alpine AS builder
WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

RUN npm run build

# ─────────────────────────────────────────────────────────────────────────────
# Stage 3 — runtime: serve the static bundle with Nginx
# Vite outputs a static SPA — no Node.js runtime is needed at all.
# Nginx Alpine is ~5 MB and serves static files with far better performance
# than `node serve` or `vite preview`.
# ─────────────────────────────────────────────────────────────────────────────
FROM nginx:1.27-alpine AS runtime

# Remove the default Nginx configuration and replace with a SPA-friendly one
# that redirects all 404s to index.html (required for client-side routing)
RUN rm /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

# SPA-friendly Nginx config: try_files falls back to index.html for any path
RUN printf 'server {\n\
    listen 80;\n\
    root /usr/share/nginx/html;\n\
    index index.html;\n\
    # gzip for assets\n\
    gzip on;\n\
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;\n\
    location / {\n\
        try_files $uri $uri/ /index.html;\n\
    }\n\
    # Long-lived cache for hashed assets\n\
    location ~* \\.(js|css|png|jpg|jpeg|gif|ico|svg|woff2?)$ {\n\
        expires 1y;\n\
        add_header Cache-Control "public, immutable";\n\
    }\n\
}\n' > /etc/nginx/conf.d/default.conf

EXPOSE 80

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost/ || exit 1
