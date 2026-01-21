# Bills - 账单助手

轻量级、无需登录的 Web 应用，帮助查看家庭电、水、燃气、通信账单。

## 技术栈

**前端**：
- React 19 + TypeScript
- Vite 6.x
- Tailwind CSS 4.x
- Chart.js + react-chartjs-2
- Axios

**后端**：
- Go 1.21 + Gin
- GORM v2 + SQLite
- CGO

## 快速开始

### 开发模式

1. 启动后端：
```bash
cd backend
go run main.go
# 服务运行在 http://localhost:8080
```

2. 启动前端开发服务器：
```bash
cd frontend
npm run dev
# 服务运行在 http://localhost:5173
```

### 生产构建

构建前后端（生成单个二进制文件）：

```bash
cd scripts
chmod +x build.sh
./build.sh
```

或者分别构建：

```bash
# 前端
cd frontend
npm install
npm run build

# 后端
cd backend
go mod tidy
go build -o bills main.go
```

### 运行生产版本

```bash
cd backend
./bills
# 服务运行在 http://localhost:8080
# 前端静态文件已内置
```

## 项目结构

```
bills/
├── backend/                 # Go 后端
│   ├── internal/
│   │   ├── config/         # 配置
│   │   ├── database/       # 数据库连接 + 模型
│   │   ├── handlers/       # API 处理器
│   │   ├── repository/     # 数据访问层
│   │   └── seed/           # 演示数据生成
│   ├── scripts/build.sh    # 构建脚本
│   ├── bills.db            # SQLite 数据库（启动时自动创建）
│   ├── bills               # 编译后的二进制文件
│   └── main.go
├── frontend/               # React 前端
│   ├── src/
│   │   ├── api/           # API 调用
│   │   ├── components/    # 组件
│   │   ├── hooks/         # React Hooks
│   │   └── types/         # TypeScript 类型
│   ├── dist/              # 构建产物
│   └── scripts/build.sh
└── scripts/
    └── build.sh           # 整体构建脚本
```

## API 接口

**GET /api/bills**

响应格式：
```json
{
  "electricity": {
    "current": {
      "usage_kwh": 240,
      "cost_yuan": 132.5,
      "balance_yuan": -15.2
    },
    "history": [
      {"month": "2025-02", "usage_kwh": 230, "cost_yuan": 127.0}
    ]
  },
  "water": {...},
  "gas": {...},
  "communications": {
    "mobile": {"cost_yuan": 88, "balance_yuan": 32},
    "internet": {"cost_yuan": 129, "balance_yuan": 0}
  }
}
```

## 演示数据

启动时会自动生成 12 个月的季节性模拟数据：
- **电力**：冬夏用电高峰（季节系数 1.2-1.5）
- **水务**：夏季用水高峰（季节系数 1.3-1.6）
- **燃气**：冬季用气高峰（季节系数 1.2-1.5）

## 配置

通过环境变量配置：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `SERVER_PORT` | 8080 | 服务端口 |
| `DATABASE_PATH` | bills.db | 数据库文件路径 |

## 功能特性

- 单页应用，无需登录
- 实时显示当月用量和费用
- 最近 12 个月历史数据图表
- 支持折线图/柱状图切换
- 账户余额颜色提示（绿色/红色）
- 通信账单（话费/网费）单独展示
- CORS 支持前后端分离部署
