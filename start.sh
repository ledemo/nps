#!/bin/bash

# NPS 服务端启动脚本
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SCRIPT_DIR/nps"
LOG="$SCRIPT_DIR/nps.log"
PID_FILE="$SCRIPT_DIR/nps.pid"

# 启动参数（按需修改）
CONTROL_PORT=":8024"
TUNNEL_PORT=":8025"
WEB_PORT=":8080"
RULES_FILE="$SCRIPT_DIR/rules.json"
SMS_URL="YOUR_SMS_API_URL"
SMS_TOKEN="YOUR_SMS_TOKEN"

start() {
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPS 已在运行 (PID=$(cat "$PID_FILE"))，请勿重复启动"
        exit 1
    fi

    echo "正在启动 NPS..."
    nohup "$BIN" \
        -control "$CONTROL_PORT" \
        -tunnel  "$TUNNEL_PORT"  \
        -web     "$WEB_PORT"     \
        -rules   "$RULES_FILE"   \
        -sms-url   "$SMS_URL"    \
        -sms-token "$SMS_TOKEN"  \
        -log "$LOG" \
        > /dev/null 2>&1 &

    echo $! > "$PID_FILE"
    sleep 1

    if kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPS 启动成功 (PID=$(cat "$PID_FILE"))"
        echo "管理界面: http://localhost$WEB_PORT"
        echo "日志文件: $LOG"
    else
        echo "NPS 启动失败，请检查日志: $LOG"
        rm -f "$PID_FILE"
        exit 1
    fi
}

stop() {
    if [ ! -f "$PID_FILE" ]; then
        echo "NPS 未运行"
        exit 0
    fi
    PID=$(cat "$PID_FILE")
    if kill -0 "$PID" 2>/dev/null; then
        kill "$PID"
        rm -f "$PID_FILE"
        echo "NPS 已停止 (PID=$PID)"
    else
        echo "进程不存在，清理 PID 文件"
        rm -f "$PID_FILE"
    fi
}

status() {
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        echo "NPS 运行中 (PID=$(cat "$PID_FILE"))"
    else
        echo "NPS 未运行"
    fi
}

restart() {
    stop
    sleep 1
    start
}

case "$1" in
    start)   start   ;;
    stop)    stop    ;;
    restart) restart ;;
    status)  status  ;;
    *)
        echo "用法: $0 {start|stop|restart|status}"
        echo ""
        echo "  start   — 后台启动 NPS"
        echo "  stop    — 停止 NPS"
        echo "  restart — 重启 NPS"
        echo "  status  — 查看运行状态"
        exit 1
        ;;
esac
