#!/bin/bash

# Quick Startup Time Benchmark - No API calls
# Pure binary performance comparison

set -e

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

ITERATIONS=20
PYTHON_CMD="sgpt"
GO_CMD="./bin/sgpt"

echo -e "${BLUE}╔═══════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║       Quick Startup Benchmark (No API Calls)         ║${NC}"
echo -e "${BLUE}╚═══════════════════════════════════════════════════════╝${NC}"
echo ""

# Build Go version if needed
if [ ! -f "$GO_CMD" ]; then
    echo -e "${YELLOW}Building Go version...${NC}"
    make build
fi

# Check both exist
if ! command -v "$PYTHON_CMD" &> /dev/null; then
    echo -e "${YELLOW}Warning: Python version not found, skipping comparison${NC}"
    PYTHON_AVAILABLE=false
else
    PYTHON_AVAILABLE=true
fi

echo -e "${GREEN}Running $ITERATIONS iterations of --help command${NC}"
echo ""

# Function to measure startup time
measure_startup() {
    local cmd="$1"
    local name="$2"

    echo -e "${YELLOW}Testing: $name${NC}" >&2

    local total=0
    local min_time=999999
    local max_time=0

    for i in $(seq 1 $ITERATIONS); do
        local start=$(date +%s%N)
        $cmd --help > /dev/null 2>&1
        local end=$(date +%s%N)

        # Calculate duration in milliseconds
        local duration_ns=$((end - start))
        local duration_ms=$((duration_ns / 1000000))

        total=$((total + duration_ms))

        if [ $duration_ms -lt $min_time ]; then
            min_time=$duration_ms
        fi

        if [ $duration_ms -gt $max_time ]; then
            max_time=$duration_ms
        fi

        echo -n "." >&2
    done

    echo "" >&2

    # Calculate average
    local avg=$((total / ITERATIONS))

    echo "  Average: ${avg}ms" >&2
    echo "  Min:     ${min_time}ms" >&2
    echo "  Max:     ${max_time}ms" >&2
    echo "" >&2

    # Only output the result to stdout
    echo "$avg|$min_time|$max_time"
}

# Measure Python
if [ "$PYTHON_AVAILABLE" = true ]; then
    python_result=$(measure_startup "$PYTHON_CMD" "Python Version")
    py_avg=$(echo "$python_result" | cut -d'|' -f1)
    py_min=$(echo "$python_result" | cut -d'|' -f2)
    py_max=$(echo "$python_result" | cut -d'|' -f3)
fi

# Measure Go
go_result=$(measure_startup "$GO_CMD" "Go Version")
go_avg=$(echo "$go_result" | cut -d'|' -f1)
go_min=$(echo "$go_result" | cut -d'|' -f2)
go_max=$(echo "$go_result" | cut -d'|' -f3)

# Display results
echo -e "${BLUE}═══════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}                    RESULTS                            ${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════${NC}"
echo ""

if [ "$PYTHON_AVAILABLE" = true ]; then
    echo "╔════════════════╤═══════════╤═══════════════════╗"
    echo "║ Version        │  Average  │   Range           ║"
    echo "╠════════════════╪═══════════╪═══════════════════╣"
    printf "║ Python         │ %7sms │ %5s - %5sms   ║\n" "$py_avg" "$py_min" "$py_max"
    printf "║ Go             │ %7sms │ %5s - %5sms   ║\n" "$go_avg" "$go_min" "$go_max"
    echo "╚════════════════╧═══════════╧═══════════════════╝"
    echo ""

    # Calculate improvement (using integer arithmetic)
    improvement=$(( (py_avg - go_avg) * 100 / py_avg ))
    speedup=$(( (py_avg * 100) / go_avg ))
    speedup_int=$(( speedup / 100 ))
    speedup_dec=$(( (speedup % 100) / 10 ))

    echo -e "${GREEN}Go is ${speedup_int}.${speedup_dec}x faster (${improvement}% improvement)${NC}"

    # Visual comparison
    echo ""
    echo "Visual Comparison:"
    echo "------------------"

    py_bars=$((py_avg / 10))
    go_bars=$((go_avg / 10))

    printf "Python: %s %sms\n" "$(printf '█%.0s' $(seq 1 $py_bars 2>/dev/null))" "$py_avg"
    printf "Go:     %s %sms\n" "$(printf '█%.0s' $(seq 1 $go_bars 2>/dev/null))" "$go_avg"
else
    echo "╔════════════════╤═══════════╤═══════════════════╗"
    echo "║ Version        │  Average  │   Range           ║"
    echo "╠════════════════╪═══════════╪═══════════════════╣"
    printf "║ Go             │ %7sms │ %5s - %5sms   ║\n" "$go_avg" "$go_min" "$go_max"
    echo "╚════════════════╧═══════════╧═══════════════════╝"
fi

echo ""
echo -e "${BLUE}This test measures pure startup time without API calls${NC}"
echo ""
