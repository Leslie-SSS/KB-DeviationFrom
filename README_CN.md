# kbDeviationFrom

> **加密货币 RSI 背离信号监测平台**
> 基于 6 条件三重背离检测算法的实时信号可视化系统。

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org/)
[![React](https://img.shields.io/badge/React-18-61DAFB?logo=react)](https://reactjs.org/)

**[English](README.md)**

## 应用截图

<p align="center">
  <img src="img1.png" alt="象限图" width="45%" />
  <img src="img2.png" alt="K线图" width="45%" />
</p>

<p align="center"><em>左：象限图 | 右：K线图（含背离标记）</em></p>

## 功能特性

- **象限图可视化** - RSI (X轴) vs 信号评分 (Y轴) 的散点图展示
- **6条件三重背离检测** - 价格形态 + RSI 形态 + MACD 动量 + 零轴穿越 + 极值起点 + 道氏结构
- **加权评分系统** - RSI 40% + 背离强度 40% + MACD 20%
- **实时 K 线图表** - 集成 RSI/MACD 指标和背离标记
- **Zone 分类** - GOLDEN_LONG, GOLDEN_SHORT, WATCH_LONG, WATCH_SHORT, NEUTRAL

## 快速开始

### 环境要求

- Node.js 18+
- Go 1.21+
- Python 3.10+

### 安装步骤

```bash
# 克隆仓库
git clone https://github.com/yourusername/kbDeviationFrom.git
cd kbDeviationFrom

# 安装前端依赖
cd frontend && npm install

# 安装 Go 依赖
cd ../backend/go && go mod download

# 安装 Python 依赖
cd ../python
python -m venv venv
source venv/bin/activate  # Linux/macOS
pip install -r requirements.txt
```

### 开发模式

```bash
# 终端 1：启动后端
cd backend/go && go run cmd/server/main.go

# 终端 2：启动前端
cd frontend && npm run dev
```

访问 **http://localhost:5173**

### 生产构建

```bash
# 前端
cd frontend && npm run build

# 后端
cd backend/go && go build -o server cmd/server/main.go
```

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
| **C1** | 价格形态: `P1 > P2 > P3` (三峰) 或 `P1 < P2 < P3` (三谷) |
| **C2** | RSI 形态: `RSI1 < RSI2 < RSI3` (顶背离) 或 `RSI1 > RSI2 > RSI3` (底背离) |
| **C3** | 动量收敛: MACD 柱状图面积递减 |
| **C4** | 零轴穿越: MACD 线穿越零轴 |
| **C5** | 极值起点: `RSI < 30` (超卖) 或 `RSI > 70` (超买) |
| **C6** | 道氏结构: 高点/低点结构确认 |

### Zone 分类

| Zone | RSI 范围 | 评分范围 | 信号 |
|------|----------|----------|------|
| **GOLDEN_LONG** | < 30 | > 80 | 强烈做多 |
| **GOLDEN_SHORT** | > 70 | < -80 | 强烈做空 |
| **WATCH_LONG** | 30-50 | > 60 | 观察做多 |
| **WATCH_SHORT** | 50-70 | < -60 | 观察做空 |
| **NEUTRAL** | - | - | 中性 |

## API 端点

| 端点 | 方法 | 描述 |
|------|------|------|
| `/api/v1/quadrant` | GET | 获取象限图数据 |
| `/api/v1/kline/:symbol` | GET | 获取 K 线数据 |
| `/api/v1/signals` | GET | 获取信号列表 |
| `/ws` | WS | WebSocket 实时更新 |

## 配置说明

```bash
# 环境变量
PORT=9090
DATABASE_PATH=./data/kbdeviation.db

# Binance API（可选）
BINANCE_API_KEY=your_api_key
BINANCE_API_SECRET=your_api_secret

# CORS
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

## 测试

```bash
# 前端测试
cd frontend && npm test

# Go 后端测试
cd backend/go && go test ./...

# Python 算法测试
cd backend/python && source venv/bin/activate && pytest --cov=algorithms
```

## 许可证

[MIT](LICENSE)

## 免责声明

本项目**仅供教育和研究目的**，不构成投资建议。加密货币交易存在高风险，请谨慎决策。
