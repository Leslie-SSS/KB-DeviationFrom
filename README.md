# kbDeviationFrom

**English** | [中文](#中文文档)

> Cryptocurrency RSI Divergence Signal Monitor
> Real-time visualization based on 6-condition triple divergence detection.

![Quadrant Chart](img1.png)
![K-line Chart](img2.png)

## Features

- **Quadrant Visualization**: Scatter plot of RSI (X-axis) vs Signal Score (Y-axis)
- **6-Condition Triple Divergence Detection**: Price pattern + RSI pattern + MACD momentum + Zero-line crossover + Extremes + Dow structure
- **Weighted Scoring System**: RSI 40% + Divergence Strength 40% + MACD 20%
- **Real-time K-line Charts**: Integrated RSI/MACD indicators and divergence markers
- **Zone Classification**: GOLDEN_LONG, GOLDEN_SHORT, WATCH_LONG, WATCH_SHORT, NEUTRAL

## Quick Start

### Prerequisites

- Node.js 18+
- Go 1.21+
- Python 3.10+

### Installation

```bash
# Clone repository
git clone <repository-url>
cd kbDeviationFrom

# Install frontend dependencies
cd frontend
npm install

# Install Go dependencies
cd ../backend/go
go mod download

# Install Python dependencies
cd ../python
python -m venv venv
source venv/bin/activate  # Linux/macOS
pip install -r requirements.txt
```

### Development

```bash
# Terminal 1: Start backend
cd backend/go
go run cmd/server/main.go

# Terminal 2: Start frontend
cd frontend
npm run dev
```

Visit http://localhost:5173

### Production Build

```bash
# Frontend build
cd frontend
npm run build

# Backend build
cd backend/go
go build -o server cmd/server/main.go
```

## Tech Stack

| Layer | Technologies |
|-------|-------------|
| Frontend | React 18, TypeScript, Vite, Tailwind CSS |
| Charts | ECharts (Quadrant), Lightweight Charts (K-line) |
| State | Zustand |
| Backend | Go, Gin, SQLite |
| Algorithm | Python, NumPy |
| Real-time | WebSocket |

## Algorithm

### 6-Condition Triple Divergence Detection

| Condition | Description |
|-----------|-------------|
| C1 | Price Pattern: P1 > P2 > P3 (triple tops) or P1 < P2 < P3 (triple bottoms) |
| C2 | RSI Pattern: RSI1 < RSI2 < RSI3 (bearish divergence) or RSI1 > RSI2 > RSI3 (bullish divergence) |
| C3 | Momentum Convergence: MACD histogram area decreasing |
| C4 | Zero-line Crossover: MACD line crosses zero |
| C5 | Extremes: RSI < 30 (oversold) or RSI > 70 (overbought) |
| C6 | Dow Structure: High/low structure confirmation |

### Zone Classification

| Zone | RSI Range | Score Range | Description |
|------|-----------|-------------|-------------|
| GOLDEN_LONG | < 30 | > 80 | Strong long signal |
| GOLDEN_SHORT | > 70 | < -80 | Strong short signal |
| WATCH_LONG | 30-50 | > 60 | Watch for long |
| WATCH_SHORT | 50-70 | < -60 | Watch for short |
| NEUTRAL | - | - | Neutral |

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/quadrant` | GET | Get quadrant chart data |
| `/api/v1/kline/:symbol` | GET | Get K-line data |
| `/api/v1/signals` | GET | Get signal list |
| `/ws` | WS | WebSocket real-time updates |

## Configuration

```bash
# Backend
PORT=9090
DATABASE_PATH=./data/kbdeviation.db

# Binance API (optional)
BINANCE_API_KEY=your_api_key
BINANCE_API_SECRET=your_api_secret

# CORS
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

## Testing

```bash
# Frontend tests
cd frontend
npm test

# Go tests
cd backend/go
go test ./...

# Python tests
cd backend/python
source venv/bin/activate
pytest --cov=algorithms
```

## License

[MIT](LICENSE)

## Disclaimer

This project is for educational and research purposes only. It does not constitute investment advice. Cryptocurrency trading carries high risk - trade responsibly.

---

## 中文文档

> 加密货币 RSI 背离信号监测平台
> 基于 6 条件三重背离检测算法的实时信号可视化系统。

## 功能特性

- **象限图可视化**: RSI (X轴) vs 信号评分 (Y轴) 的散点图展示
- **6条件三重背离检测**: 价格形态 + RSI 形态 + MACD 动量 + 零轴穿越 + 极值起点 + 道氏结构
- **加权评分系统**: RSI 40% + 背离强度 40% + MACD 20%
- **实时 K 线图表**: 集成 RSI/MACD 指标和背离标记
- **Zone 分类**: GOLDEN_LONG, GOLDEN_SHORT, WATCH_LONG, WATCH_SHORT, NEUTRAL

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | React 18, TypeScript, Vite, Tailwind CSS |
| 图表 | ECharts (象限图), Lightweight Charts (K线图) |
| 状态 | Zustand |
| 后端 | Go, Gin, SQLite |
| 算法 | Python, NumPy |
| 实时 | WebSocket |

## 算法说明

### 6 条件三重背离检测

| 条件 | 描述 |
|------|------|
| C1 | 价格形态: P1 > P2 > P3 (三峰) 或 P1 < P2 < P3 (三谷) |
| C2 | RSI 形态: RSI1 < RSI2 < RSI3 (顶背离) 或 RSI1 > RSI2 > RSI3 (底背离) |
| C3 | 动量收敛: MACD 柱状图面积递减 |
| C4 | 零轴穿越: MACD 线穿越零轴 |
| C5 | 极值起点: RSI < 30 (超卖) 或 RSI > 70 (超买) |
| C6 | 道氏结构: 高点/低点结构确认 |

### Zone 分类

| Zone | RSI 范围 | 评分范围 | 描述 |
|------|----------|----------|------|
| GOLDEN_LONG | < 30 | > 80 | 强烈做多信号 |
| GOLDEN_SHORT | > 70 | < -80 | 强烈做空信号 |
| WATCH_LONG | 30-50 | > 60 | 观察做多 |
| WATCH_SHORT | 50-70 | < -60 | 观察做空 |
| NEUTRAL | - | - | 中性 |

## API 端点

| 端点 | 方法 | 描述 |
|------|------|------|
| `/api/v1/quadrant` | GET | 获取象限图数据 |
| `/api/v1/kline/:symbol` | GET | 获取 K 线数据 |
| `/api/v1/signals` | GET | 获取信号列表 |
| `/ws` | WS | WebSocket 实时更新 |

## 许可证

[MIT](LICENSE)

## 免责声明

本项目仅供教育和研究目的，不构成投资建议。加密货币交易存在高风险，请谨慎决策。
