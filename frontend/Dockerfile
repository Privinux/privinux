# Build context is frontend/: docker build -t privinux-frontend frontend
# Build stage
FROM --platform=$BUILDPLATFORM node:24-alpine AS builder
ARG TARGETOS TARGETARCH
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Runtime stage - serve static files with nginx
FROM nginx:alpine
COPY --from=builder /app/build/client /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["wget", "-q", "-O", "/dev/null", "http://localhost/"] || exit 1
CMD ["nginx", "-g", "daemon off;"]