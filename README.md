# Signal Backtest Agent

一款专为代币发射信号设计的策略分析与回测工具，解决用户在信号跟单过程中"止盈止损逻辑复杂、策略组合收益难量化"的痛点。

## 核心功能

### 1. 信号回测引擎
- **静态止盈止损**: 基于固定百分比的止盈止损策略
- **移动止盈止损**: 支持追踪止损激活百分比和追踪止损百分比
- **多钱包跟单**: 支持多个聪明钱包的组合跟单策略

### 2. 智能钱包与KOL分析
- **聪明钱包追踪**: 分析钱包胜率、平均持仓时间、盈亏比
- **KOL信号质量评估**: 统计KOL信号成功率、平均收益率
- **信号-KOL关联检索**: 基于Redis Vector Store的知识库

### 3. 数据源对接
- **Four Meme**: 代币发射信号获取
- **Dune Analytics**: 智能钱包交易数据
- **X (Twitter)**: KOL喊单信号监控

### 4. 实时WebSocket服务
- 多会话内存管理
- 会话隔离和跨设备上下文共享
- 流式响应优化交互体验

## 技术架构

```
┌─────────────────────────────────────────────────────────────┐
│                        API Layer (Gin)                      │
├─────────────────────────────────────────────────────────────┤
│  /api/backtest/*    /api/smartmoney/*    /ws/signal       │
├─────────────────────────────────────────────────────────────┤
│                      Business Logic                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │Backtest Logic│  │SmartMoney    │  │Signal Analysis│   │
│  │              │  │Logic         │  │               │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
├─────────────────────────────────────────────────────────────┤
│                     Data Layer                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │Backtest Engine│  │Vector Store  │  │Models        │    │
│  │              │  │(Redis)       │  │(MongoDB)     │    │
│  └──────────────┘  └──────────────┘  └──────────────┘    │
├─────────────────────────────────────────────────────────────┤
│                    Data Collector (Python)                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │Dune Collector│  │X Collector   │  │Four Meme     │    │
│  │              │  │              │  │Collector     │    │
│  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
.
├── internal/
│   ├── backtest/          # 回测引擎
│   │   └── engine.go      # 核心回测逻辑
│   ├── domain/            # 领域模型
│   ├── handler/
│   │   ├── api/           # REST API处理器
│   │   │   ├── backtest.go
│   │   │   └── smartmoney.go
│   │   └── ws/            # WebSocket处理器
│   │       ├── signal_analysis.go
│   │       └── signal_ws.go
│   ├── logic/             # 业务逻辑
│   │   ├── backtest.go
│   │   └── smartmoney.go
│   ├── model/             # 数据模型
│   │   ├── signaltypes.go
│   │   └── signalmodel.go
│   ├── svc/               # 服务上下文
│   ├── vectorstore/       # Redis Vector Store
│   └── config/
├── datacollector/         # Python数据收集器
│   ├── collectors/
│   │   ├── dune_collector.py
│   │   ├── x_collector.py
│   │   ├── fourmeme_collector.py
│   │   └── price_collector.py
│   ├── processors/
│   │   ├── signal_processor.py
│   │   ├── wallet_processor.py
│   │   └── kol_processor.py
│   └── main.py
├── etc/                   # 配置文件
└── main.go               # 程序入口
```

## 快速开始

### 1. 启动依赖服务

```bash
# 启动 MongoDB
mongod --dbpath /path/to/data

# 启动 Redis
redis-server
```

### 2. 配置环境

```bash
# 复制配置文件
cp etc/local/api.yaml etc/local/api.yaml.local

# 编辑配置，填入API密钥
vim etc/local/api.yaml.local
```

### 3. 启动Go服务

```bash
# 安装依赖
go mod tidy

# 启动服务
go run main.go -f etc/local/api.yaml.local
```

### 4. 启动Python数据收集器

```bash
cd datacollector

# 创建虚拟环境
python -m venv venv
source venv/bin/activate

# 安装依赖
pip install -r requirements.txt

# 复制环境变量配置
cp .env.example .env
# 编辑.env填入API密钥

# 启动数据收集器
python main.py
```

## API接口

### 回测相关

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/backtest/config | 创建回测配置 |
| GET  | /api/backtest/config/:id | 获取回测配置 |
| GET  | /api/backtest/configs | 列出回测配置 |
| POST | /api/backtest/run | 执行回测 |
| GET  | /api/backtest/result/:id | 获取回测结果 |
| GET  | /api/backtest/results | 列出回测结果 |
| GET  | /api/backtest/signals | 列出信号 |

### 智能钱包相关

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/smartmoney/wallet/analyze | 分析钱包 |
| POST | /api/smartmoney/kol/analyze | 分析KOL |
| GET  | /api/smartmoney/wallets/ranking | 钱包排行榜 |
| GET  | /api/smartmoney/kols/ranking | KOL排行榜 |
| GET  | /api/smartmoney/signal/relations | 获取信号关联 |
| POST | /api/smartmoney/copyplan | 生成跟单方案 |
| POST | /api/smartmoney/sync | 同步数据源 |

### WebSocket

```
ws://localhost:9000/ws/signal?token=your-jwt-token
```

支持的操作:
- `analyze_signal` - 分析信号
- `run_backtest` - 运行回测
- `get_wallet_analysis` - 获取钱包分析
- `get_kol_analysis` - 获取KOL分析
- `generate_copy_plan` - 生成跟单方案
- `get_signal_relations` - 获取信号关联

## 示例

### 创建回测配置

```bash
curl -X POST http://localhost:8888/api/backtest/config \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "name": "移动止损策略",
    "strategyType": "trailing_stop",
    "stopLossPercent": 10,
    "takeProfitPercent": 100,
    "trailingStopPercent": 5,
    "trailingActivationPercent": 20,
    "maxHoldTime": 86400,
    "positionSizeType": "percent",
    "positionSizeValue": 10
  }'
```

### 执行回测

```bash
curl -X POST http://localhost:8888/api/backtest/run \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "configId": "your-config-id",
    "startTime": 1704067200,
    "endTime": 1706745600,
    "initialCapital": 10000
  }'
```

### 分析钱包

```bash
curl -X POST http://localhost:8888/api/smartmoney/wallet/analyze \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "address": "0x...",
    "chain": "ethereum"
  }'
```

## 配置说明

### Go服务配置 (etc/api.yaml)

```yaml
Name: signal-backtest-agent
Addr: 0.0.0.0:8888

Mongo:
  Hosts: ["127.0.0.1"]
  Port: 27017
  Database: "signal_backtest"

Redis:
  Addr: "0.0.0.0:6379"

Langchain:
  Url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  ApiKey: "your-api-key"
```

### Python数据收集器配置 (.env)

```
MONGO_URI=mongodb://localhost:27017
DB_NAME=signal_backtest
REDIS_ADDR=localhost:6379
DUNE_API_KEY=your_dune_api_key
X_API_KEY=your_x_api_key
X_API_SECRET=your_x_api_secret
```

## 回测策略说明

### 静态止盈止损 (fixed_sl_tp)
- 固定百分比止损
- 固定百分比止盈
- 达到任一条件即退出

### 移动止盈止损 (trailing_stop)
- 价格达到激活百分比后启动追踪止损
- 追踪止损跟随价格上涨而移动
- 在最高点回撤指定百分比时触发止损

### 多钱包跟单 (multi_wallet_copy)
- 组合多个聪明钱包的信号
- 按比例分配资金到各钱包
- 独立计算每个钱包的信号收益

## License

MIT
