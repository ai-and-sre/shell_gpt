#!/bin/bash

# ShellGPT Performance Benchmark: Python vs Go
# Compares execution time across different modes and scenarios

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
ITERATIONS=5
PYTHON_CMD="sgpt"  # Assumes Python version is installed
GO_CMD="./bin/sgpt"
RESULTS_FILE="benchmark_results.txt"

echo -e "${BLUE}╔═══════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║         ShellGPT Performance Benchmark: Python vs Go      ║${NC}"
echo -e "${BLUE}╚═══════════════════════════════════════════════════════════╝${NC}"
echo ""

# Check if binaries exist
if ! command -v "$PYTHON_CMD" &> /dev/null; then
    echo -e "${RED}Error: Python version ($PYTHON_CMD) not found${NC}"
    echo "Please install the Python version: pip install shell-gpt"
    exit 1
fi

if [ ! -f "$GO_CMD" ]; then
    echo -e "${YELLOW}Go binary not found. Building...${NC}"
    make build
fi

if [ ! -f "$GO_CMD" ]; then
    echo -e "${RED}Error: Failed to build Go version${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Both versions found${NC}"
echo ""

# Check for API key
if [ -z "$OPENAI_API_KEY" ]; then
    echo -e "${RED}Error: OPENAI_API_KEY not set${NC}"
    echo "Export your API key: export OPENAI_API_KEY='sk-...'"
    exit 1
fi

echo -e "${GREEN}✓ OpenAI API key found${NC}"
echo ""

# Function to measure execution time
measure_time() {
    local cmd="$1"
    local description="$2"
    local mode="$3"

    local total=0
    local times=()

    echo -e "${YELLOW}Testing: $description${NC}"

    for i in $(seq 1 $ITERATIONS); do
        # Use time command with custom format
        local start=$(date +%s.%N)

        # Run command (suppress output to avoid API spam, use cache)
        eval "$cmd" > /dev/null 2>&1 || true

        local end=$(date +%s.%N)
        local duration=$(echo "$end - $start" | bc)

        times+=($duration)
        total=$(echo "$total + $duration" | bc)

        echo -n "."
    done

    echo ""

    # Calculate average
    local avg=$(echo "scale=3; $total / $ITERATIONS" | bc)

    # Calculate min and max
    local min=${times[0]}
    local max=${times[0]}
    for t in "${times[@]}"; do
        if (( $(echo "$t < $min" | bc -l) )); then
            min=$t
        fi
        if (( $(echo "$t > $max" | bc -l) )); then
            max=$t
        fi
    done

    # Format times in milliseconds
    avg_ms=$(echo "scale=0; $avg * 1000" | bc)
    min_ms=$(echo "scale=0; $min * 1000" | bc)
    max_ms=$(echo "scale=0; $max * 1000" | bc)

    echo "$mode|$description|$avg_ms|$min_ms|$max_ms"
}

# Prepare results file
echo "Performance Benchmark Results - $(date)" > "$RESULTS_FILE"
echo "Iterations per test: $ITERATIONS" >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

# Store results
declare -A python_results
declare -A go_results

echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Test 1: Startup Time (--help)${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Test 1: Help command (tests pure startup time)
echo -e "${GREEN}[Python Version]${NC}"
result=$(measure_time "$PYTHON_CMD --help" "Help command (startup only)" "help")
python_results["help"]="$result"

echo ""
echo -e "${GREEN}[Go Version]${NC}"
result=$(measure_time "$GO_CMD --help" "Help command (startup only)" "help")
go_results["help"]="$result"

echo ""
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Test 2: Simple Query (cached)${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Test 2: Simple cached query
SIMPLE_QUERY="what is 2+2"

echo -e "${GREEN}[Python Version]${NC}"
result=$(measure_time "$PYTHON_CMD --md=false '$SIMPLE_QUERY'" "Simple query" "simple")
python_results["simple"]="$result"

echo ""
echo -e "${GREEN}[Go Version]${NC}"
result=$(measure_time "$GO_CMD --md=false '$SIMPLE_QUERY'" "Simple query" "simple")
go_results["simple"]="$result"

echo ""
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Test 3: Shell Command Generation${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Test 3: Shell command generation
SHELL_QUERY="list all files in current directory"

echo -e "${GREEN}[Python Version]${NC}"
result=$(measure_time "$PYTHON_CMD --shell --md=false '$SHELL_QUERY'" "Shell command generation" "shell")
python_results["shell"]="$result"

echo ""
echo -e "${GREEN}[Go Version]${NC}"
result=$(measure_time "$GO_CMD --shell --md=false '$SHELL_QUERY'" "Shell command generation" "shell")
go_results["shell"]="$result"

echo ""
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Test 4: Code Generation${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Test 4: Code generation
CODE_QUERY="hello world in python"

echo -e "${GREEN}[Python Version]${NC}"
result=$(measure_time "$PYTHON_CMD --code --md=false '$CODE_QUERY'" "Code generation" "code")
python_results["code"]="$result"

echo ""
echo -e "${GREEN}[Go Version]${NC}"
result=$(measure_time "$GO_CMD --code --md=false '$CODE_QUERY'" "Code generation" "code")
go_results["code"]="$result"

echo ""
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Test 5: Cache Hit Performance${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Test 5: Cache hit (same query again)
CACHE_QUERY="what is the capital of France"

# Prime the caches
$PYTHON_CMD --md=false "$CACHE_QUERY" > /dev/null 2>&1 || true
$GO_CMD --md=false "$CACHE_QUERY" > /dev/null 2>&1 || true

echo -e "${GREEN}[Python Version - Cached]${NC}"
result=$(measure_time "$PYTHON_CMD --md=false '$CACHE_QUERY'" "Cache hit" "cache")
python_results["cache"]="$result"

echo ""
echo -e "${GREEN}[Go Version - Cached]${NC}"
result=$(measure_time "$GO_CMD --md=false '$CACHE_QUERY'" "Cache hit" "cache")
go_results["cache"]="$result"

echo ""
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo -e "${BLUE}  Generating Report...${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════${NC}"
echo ""

# Generate comparison table
{
    echo ""
    echo "╔═══════════════════════════════════════════════════════════════════════════════╗"
    echo "║                           PERFORMANCE COMPARISON                              ║"
    echo "╠═══════════════════════════════════════════════════════════════════════════════╣"
    echo "║ Test                    │ Python (ms)      │ Go (ms)          │ Improvement  ║"
    echo "╠═════════════════════════╪══════════════════╪══════════════════╪══════════════╣"

    for test in help simple shell code cache; do
        py_data="${python_results[$test]}"
        go_data="${go_results[$test]}"

        py_avg=$(echo "$py_data" | cut -d'|' -f3)
        py_min=$(echo "$py_data" | cut -d'|' -f4)
        py_max=$(echo "$py_data" | cut -d'|' -f5)

        go_avg=$(echo "$go_data" | cut -d'|' -f3)
        go_min=$(echo "$go_data" | cut -d'|' -f4)
        go_max=$(echo "$go_data" | cut -d'|' -f5)

        # Calculate improvement percentage
        if [ "$py_avg" != "0" ]; then
            improvement=$(echo "scale=1; (($py_avg - $go_avg) / $py_avg) * 100" | bc)
            speedup=$(echo "scale=2; $py_avg / $go_avg" | bc)
        else
            improvement="N/A"
            speedup="N/A"
        fi

        # Format test name
        case $test in
            help) test_name="Startup (--help)" ;;
            simple) test_name="Simple query" ;;
            shell) test_name="Shell command gen" ;;
            code) test_name="Code generation" ;;
            cache) test_name="Cache hit" ;;
        esac

        printf "║ %-23s │ %7s (%4s-%4s) │ %7s (%4s-%4s) │ %5s%% (%sx) ║\n" \
            "$test_name" "$py_avg" "$py_min" "$py_max" "$go_avg" "$go_min" "$go_max" "$improvement" "$speedup"
    done

    echo "╚═════════════════════════╧══════════════════╧══════════════════╧══════════════╝"
    echo ""

    # Calculate overall average improvement
    total_py=0
    total_go=0
    count=0

    for test in help simple shell code cache; do
        py_data="${python_results[$test]}"
        go_data="${go_results[$test]}"

        py_avg=$(echo "$py_data" | cut -d'|' -f3)
        go_avg=$(echo "$go_data" | cut -d'|' -f3)

        total_py=$(echo "$total_py + $py_avg" | bc)
        total_go=$(echo "$total_go + $go_avg" | bc)
        count=$((count + 1))
    done

    avg_py=$(echo "scale=0; $total_py / $count" | bc)
    avg_go=$(echo "scale=0; $total_go / $count" | bc)
    overall_improvement=$(echo "scale=1; (($avg_py - $avg_go) / $avg_py) * 100" | bc)
    overall_speedup=$(echo "scale=2; $avg_py / $avg_go" | bc)

    echo "Summary:"
    echo "--------"
    echo "Average Python execution time: ${avg_py}ms"
    echo "Average Go execution time:     ${avg_go}ms"
    echo "Overall improvement:           ${overall_improvement}% (${overall_speedup}x faster)"
    echo ""

    # Memory comparison (approximate)
    echo "Memory Usage (approximate):"
    echo "---------------------------"
    echo "Python: ~50-100MB (runtime + dependencies)"
    echo "Go:     ~10-20MB (single binary)"
    echo ""

    # Binary size comparison
    if command -v du &> /dev/null; then
        go_size=$(du -h "$GO_CMD" 2>/dev/null | cut -f1)
        echo "Binary Size:"
        echo "------------"
        echo "Python: N/A (requires Python runtime + pip packages)"
        echo "Go:     $go_size (self-contained binary)"
        echo ""
    fi

} | tee -a "$RESULTS_FILE"

echo -e "${GREEN}✓ Benchmark complete!${NC}"
echo -e "${BLUE}Results saved to: $RESULTS_FILE${NC}"
echo ""

# Create a summary chart
{
    echo ""
    echo "Quick Visual Comparison:"
    echo "========================"
    echo ""

    for test in help simple shell code cache; do
        py_data="${python_results[$test]}"
        go_data="${go_results[$test]}"

        py_avg=$(echo "$py_data" | cut -d'|' -f3)
        go_avg=$(echo "$go_data" | cut -d'|' -f3)

        case $test in
            help) test_name="Startup    " ;;
            simple) test_name="Simple     " ;;
            shell) test_name="Shell      " ;;
            code) test_name="Code       " ;;
            cache) test_name="Cache      " ;;
        esac

        # Create bar chart
        py_bar=$(printf '█%.0s' $(seq 1 $(echo "$py_avg / 10" | bc)))
        go_bar=$(printf '█%.0s' $(seq 1 $(echo "$go_avg / 10" | bc)))

        echo "$test_name Python: $py_bar ${py_avg}ms"
        echo "$test_name Go:     $go_bar ${go_avg}ms"
        echo ""
    done
} | tee -a "$RESULTS_FILE"

echo -e "${YELLOW}Note: Results include network latency and API response time.${NC}"
echo -e "${YELLOW}Startup time test (--help) shows pure binary performance.${NC}"
echo ""
