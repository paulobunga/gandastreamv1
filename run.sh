#!/bin/bash

# Enhanced development run script for NextJS + Golang
# Features: colored logs, better process management, health checks, graceful shutdown

set -e

# Color definitions
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
WHITE='\033[1;37m'
NC='\033[0m' # No Color

# Prefixes for log identification
BACKEND_PREFIX="[${BLUE}GOLANG${NC}]"
FRONTEND_PREFIX="[${GREEN}NEXTJS${NC}]"
SCRIPT_PREFIX="[${PURPLE}SCRIPT${NC}]"

# Process IDs
BACKEND_PID=""
FRONTEND_PID=""

# Log function with timestamp and prefix
log() {
    local prefix=$1
    local message=$2
    echo -e "${prefix} ${WHITE}$(date '+%H:%M:%S')${NC} ${message}"
}

# Cleanup function
cleanup() {
    log "$SCRIPT_PREFIX" "${YELLOW}Shutting down services...${NC}"
    
    if [ ! -z "$BACKEND_PID" ] && kill -0 $BACKEND_PID 2>/dev/null; then
        log "$SCRIPT_PREFIX" "Stopping Golang backend (PID: $BACKEND_PID)"
        kill -TERM $BACKEND_PID 2>/dev/null || true
        sleep 2
        kill -KILL $BACKEND_PID 2>/dev/null || true
    fi
    
    if [ ! -z "$FRONTEND_PID" ] && kill -0 $FRONTEND_PID 2>/dev/null; then
        log "$SCRIPT_PREFIX" "Stopping NextJS frontend (PID: $FRONTEND_PID)"
        kill -TERM $FRONTEND_PID 2>/dev/null || true
        sleep 2
        kill -KILL $FRONTEND_PID 2>/dev/null || true
    fi
    
    log "$SCRIPT_PREFIX" "${GREEN}All services stopped${NC}"
    exit 0
}

# Check if directories exist
check_directories() {
    if [ ! -d "backend" ]; then
        log "$SCRIPT_PREFIX" "${RED}Error: backend directory not found${NC}"
        exit 1
    fi
    
    if [ ! -d "frontend" ]; then
        log "$SCRIPT_PREFIX" "${RED}Error: frontend directory not found${NC}"
        exit 1
    fi
}

# Health check function
health_check() {
    local service=$1
    local url=$2
    local max_attempts=30
    local attempt=1
    
    while [ $attempt -le $max_attempts ]; do
        if curl -s -f "$url" > /dev/null 2>&1; then
            log "$SCRIPT_PREFIX" "${GREEN}✓ $service is healthy${NC}"
            return 0
        fi
        sleep 1
        attempt=$((attempt + 1))
    done
    
    log "$SCRIPT_PREFIX" "${YELLOW}⚠ $service health check timed out${NC}"
    return 1
}

# Start backend with colored logs
start_backend() {
    log "$SCRIPT_PREFIX" "Starting Golang backend..."
    
    # Check if go.mod exists
    if [ ! -f "backend/go.mod" ]; then
        log "$BACKEND_PREFIX" "${YELLOW}Initializing Go module...${NC}"
        (cd backend && go mod init backend)
    fi
    
    # Start backend with log processing
    (cd backend && go mod download && go run . 2>&1 | while IFS= read -r line; do
        echo -e "${BACKEND_PREFIX} ${CYAN}${line}${NC}"
    done) &
    
    BACKEND_PID=$!
    log "$SCRIPT_PREFIX" "Backend started (PID: $BACKEND_PID)"
}

# Start frontend with colored logs
start_frontend() {
    log "$SCRIPT_PREFIX" "Starting NextJS frontend..."
    
    # Check if package.json exists
    if [ ! -f "frontend/package.json" ]; then
        log "$FRONTEND_PREFIX" "${RED}Error: package.json not found in frontend directory${NC}"
        return 1
    fi
    
    # Start frontend with log processing
    (cd frontend && npm install && PORT=8082 npm run dev 2>&1 | while IFS= read -r line; do
        echo -e "${FRONTEND_PREFIX} ${YELLOW}${line}${NC}"
    done) &
    
    FRONTEND_PID=$!
    log "$SCRIPT_PREFIX" "Frontend started (PID: $FRONTEND_PID)"
}

# Monitor processes
monitor_processes() {
    while true; do
        if [ ! -z "$BACKEND_PID" ] && ! kill -0 $BACKEND_PID 2>/dev/null; then
            log "$SCRIPT_PREFIX" "${RED}Backend process died unexpectedly${NC}"
            cleanup
        fi
        
        if [ ! -z "$FRONTEND_PID" ] && ! kill -0 $FRONTEND_PID 2>/dev/null; then
            log "$SCRIPT_PREFIX" "${RED}Frontend process died unexpectedly${NC}"
            cleanup
        fi
        
        sleep 5
    done
}

# Main execution
main() {
    log "$SCRIPT_PREFIX" "${WHITE}🚀 Starting development environment...${NC}"
    
    # Setup signal handlers
    trap cleanup INT TERM
    
    # Pre-flight checks
    check_directories
    
    # Start services
    start_backend
    sleep 3  # Give backend time to start
    
    start_frontend
    sleep 5  # Give frontend time to start
    
    # Health checks
    health_check "Backend" "http://localhost:8081/health" &
    # health_check "Frontend" "http://localhost:8082" &
    
    log "$SCRIPT_PREFIX" "${GREEN}✨ Development environment ready!${NC}"
    log "$SCRIPT_PREFIX" "${WHITE}Backend: ${CYAN}http://localhost:8081${NC}"
    log "$SCRIPT_PREFIX" "${WHITE}Frontend: ${YELLOW}http://localhost:8082${NC}"
    log "$SCRIPT_PREFIX" "${WHITE}Press Ctrl+C to stop all services${NC}"
    
    # Monitor processes
    monitor_processes
}

# Run main function
main