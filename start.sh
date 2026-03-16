#!/bin/bash

# Signal Backtest Agent 启动脚本

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 打印带颜色的信息
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查依赖服务
check_services() {
    print_info "Checking dependent services..."

    # 检查 MongoDB
    if ! pgrep -x "mongod" > /dev/null; then
        print_warn "MongoDB is not running. Please start MongoDB first."
        print_info "Start command: mongod --dbpath /path/to/data"
    else
        print_info "MongoDB is running"
    fi

    # 检查 Redis
    if ! pgrep -x "redis-server" > /dev/null; then
        print_warn "Redis is not running. Please start Redis first."
        print_info "Start command: redis-server"
    else
        print_info "Redis is running"
    fi
}

# 启动 Go 服务
start_go_service() {
    print_info "Starting Go API service..."

    CONFIG_FILE=${1:-"./etc/local/api.yaml"}

    if [ ! -f "$CONFIG_FILE" ]; then
        print_error "Config file not found: $CONFIG_FILE"
        exit 1
    fi

    go run main.go -f "$CONFIG_FILE" &
    GO_PID=$!
    print_info "Go service started with PID: $GO_PID"
}

# 启动 Python 数据收集器
start_python_collector() {
    print_info "Starting Python data collector..."

    cd datacollector || exit

    if [ ! -d "venv" ]; then
        print_info "Creating virtual environment..."
        python3 -m venv venv
    fi

    source venv/bin/activate

    if [ ! -f ".env" ]; then
        print_warn ".env file not found. Please create it from .env.example"
        cp .env.example .env
        print_info "Please edit .env file and add your API keys"
        exit 1
    fi

    pip install -q -r requirements.txt

    python main.py &
    PYTHON_PID=$!
    print_info "Python collector started with PID: $PYTHON_PID"

    cd ..
}

# 停止服务
stop_services() {
    print_info "Stopping services..."

    # 停止 Go 服务
    if [ -n "$GO_PID" ]; then
        kill $GO_PID 2>/dev/null
        print_info "Go service stopped"
    fi

    # 停止 Python 服务
    if [ -n "$PYTHON_PID" ]; then
        kill $PYTHON_PID 2>/dev/null
        print_info "Python collector stopped"
    fi
}

# 显示帮助信息
show_help() {
    echo "Usage: ./start.sh [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -h, --help          Show this help message"
    echo "  -c, --config FILE   Specify config file (default: ./etc/local/api.yaml)"
    echo "  -g, --go-only       Start only Go service"
    echo "  -p, --python-only   Start only Python collector"
    echo "  --check             Check dependencies only"
    echo ""
    echo "Examples:"
    echo "  ./start.sh                              # Start all services"
    echo "  ./start.sh -c ./etc/prod/api.yaml       # Use production config"
    echo "  ./start.sh -g                           # Start Go service only"
    echo "  ./start.sh -p                           # Start Python collector only"
}

# 信号处理
trap stop_services EXIT INT TERM

# 主函数
main() {
    CONFIG_FILE="./etc/local/api.yaml"
    START_GO=true
    START_PYTHON=true

    # 解析参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -c|--config)
                CONFIG_FILE="$2"
                shift 2
                ;;
            -g|--go-only)
                START_PYTHON=false
                shift
                ;;
            -p|--python-only)
                START_GO=false
                shift
                ;;
            --check)
                check_services
                exit 0
                ;;
            *)
                print_error "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done

    print_info "=================================="
    print_info "Signal Backtest Agent Launcher"
    print_info "=================================="

    check_services

    if [ "$START_GO" = true ]; then
        start_go_service "$CONFIG_FILE"
    fi

    if [ "$START_PYTHON" = true ]; then
        start_python_collector
    fi

    print_info "=================================="
    print_info "All services started successfully!"
    print_info "=================================="
    print_info "API Server: http://localhost:8888"
    print_info "WebSocket:  ws://localhost:9000/ws/signal"
    print_info "=================================="
    print_info "Press Ctrl+C to stop all services"

    # 等待用户中断
    wait
}

main "$@"
