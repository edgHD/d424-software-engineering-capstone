# Multi-stage build for NeoLibreRead
# Stage 1: Build Nuxt frontend
FROM node:20-alpine AS frontend-builder

WORKDIR /app

# Copy package files for frontend
COPY package*.json ./
COPY nuxt.config.ts ./
COPY tsconfig.json ./

# Install dependencies
RUN npm install

# Copy frontend source code
COPY app/ ./app/
COPY public/ ./public/

# Build the frontend
RUN npm run build

# Stage 2: Build and run Go backend
FROM golang:latest

WORKDIR /app

# Copy Go module files
COPY backend/go.mod backend/go.sum ./backend/
RUN cd backend && go mod download

# Copy backend source code
COPY backend/ ./backend/

# Copy built frontend from previous stage
COPY --from=frontend-builder /app/.output/public ./.output/public

# Build the Go application
RUN cd backend && go build -o main .

# Create the correct directory structure
RUN mkdir -p /app/backend/.output/public
RUN cp -r /app/.output/public/* /app/backend/.output/public/

# Expose port 8080
EXPOSE 8080

# Run the Go server from backend directory (which serves both frontend and API)
WORKDIR /app/backend
CMD ["./main"]
