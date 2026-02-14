# NetSentinel - 网络监控仪表板

## 项目概述

NetSentinel 是一个轻量级的网络监控仪表板，支持 ICMP Ping 和 TCP 连接检测，提供实时延迟监控、历史趋势图表和多主题界面。

## 技术栈

### 后端
- **语言**: Go 1.24+
- **Web框架**: Gin (github.com/gin-gonic/gin)
- **ORM**: GORM (gorm.io/gorm)
- **数据库**: SQLite with WAL mode
- **ICMP检测**: prometheus-community/pro-bing
- **TCP检测**: net.DialTimeout (标准库)
- **CORS**: gin-contrib/cors

### 前端
- **框架**: Vue 3.4+ (Composition API)
- **构建工具**: Vite 5.3+
- **语言**: TypeScript 5.5+ (strict mode)
- **样式**: Tailwind CSS 3.4+
- **图表**: Apache ECharts 5.5+
- **HTTP客户端**: Axios 1.7+

### 部署
- **容器化**: Docker + Docker Compose
- **反向代理**: Nginx (Alpine)
- **多阶段构建**: Go builder + Alpine runtime, Node builder + Nginx runtime

## 项目结构

```
/root/net-sentinel/
├── docker-compose.yml          # Docker Compose 编排文件
├── nginx/
│   └── nginx.conf              # Nginx 反向代理配置
├── server/                     # Go 后端
│   ├── Dockerfile              # 后端 Docker 构建文件
│   ├── go.mod                  # Go 依赖管理
│   ├── go.sum                  # Go 依赖校验
│   ├── main.go                 # 后端入口，初始化数据库、调度器、路由
│   ├── api/
│   │   └── handler.go          # HTTP API 处理器 (CRUD + 统计 + 触发)
│   ├── model/
│   │   └── model.go            # 数据模型 (Node, PingResult)
│   └── monitor/
│       ├── ping.go             # ICMP/TCP 检测逻辑
│       └── scheduler.go        # 定时调度器 (5秒轮询 + 24小时清理)
└── web/                        # Vue 前端
    ├── Dockerfile              # 前端 Docker 构建文件
    ├── index.html              # HTML 入口
    ├── package.json            # npm 依赖
    ├── vite.config.ts          # Vite 配置
    ├── tailwind.config.js      # Tailwind CSS 配置
    ├── tsconfig.json           # TypeScript 配置
    └── src/
        ├── main.ts             # Vue 应用入口
        ├── style.css           # 全局样式 (Tailwind directives)
        ├── App.vue             # 主应用组件
        └── components/
            ├── LatencyChart.vue        # ICMP 延迟趋势图
            ├── TcpChart.vue            # TCP 延迟趋势图
            ├── NodeManager.vue         # 节点管理面板 (CRUD + 拖拽排序)
            ├── LuxurianceBackground.vue # Luxuriance 主题动态粒子背景
            └── SettingsPanel.vue       # DIY 设置面板 (自定义 Logo/背景)
```

## 核心功能

### 1. 双模式检测
- **ICMP Ping**: 所有节点默认启用，4次探测，5秒超时
- **TCP Connect**: 当节点配置端口 (port > 0) 时启用，5秒超时
- 每个节点生成独立的 ICMP 和 TCP 检测结果

### 2. 数据模型

#### Node (节点)
```go
type Node struct {
    ID        uint           // 主键
    Name      string         // 节点名称
    Host      string         // 主机地址 (IP 或域名)
    Port      int            // TCP 端口 (0 = 仅 ICMP)
    SortOrder int            // 排序顺序
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt // 软删除
}
```

#### PingResult (检测结果)
```go
type PingResult struct {
    ID         uint      // 主键
    NodeID     uint      // 关联节点 ID
    CheckType  string    // 检测类型: "icmp" 或 "tcp"
    Latency    float64   // 延迟 (毫秒)
    PacketLoss float64   // 丢包率 (%)
    Status     bool      // 在线状态
    CreatedAt  time.Time // 检测时间
}
```

### 3. API 端点

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | /api/nodes | 获取所有节点 (按 sort_order 排序) |
| POST | /api/nodes | 创建节点 (自动触发首次检测) |
| PUT | /api/nodes/:id | 更新节点 |
| DELETE | /api/nodes/:id | 删除节点及其历史数据 |
| POST | /api/nodes/reorder | 批量更新节点排序 |
| GET | /api/stats | 获取最近1小时的检测结果 |
| POST | /api/trigger | 手动触发全量检测 |

### 4. 调度机制
- **定时检测**: 每 5 秒自动检测所有节点
- **并发执行**: 使用 goroutine 池并发检测，结果通过 channel 收集
- **数据清理**: 每 1 小时清理 24 小时前的历史数据
- **防重入**: 使用 mutex 防止调度重叠

### 5. 前端主题

#### Light (浅色)
- 白色背景，灰色文字
- 适合日间使用

#### Dark (深色)
- 深灰背景，浅色文字
- 适合夜间使用

#### Luxuriance (华丽)
- 深色背景 + 动态粒子效果
- 120个翡翠色粒子，带脉冲、光晕、连线、波浪效果
- 粒子生命周期淡入淡出，边缘环绕
- 类似 Google AI Studio 风格

#### DIY (自定义)
- 用户上传自定义背景图片
- 半透明黑色遮罩 + 轻微模糊
- 仅在上传背景后显示主题按钮

### 6. DIY 功能
- **自定义 Logo**: 上传图片替换默认闪电图标，推荐 PNG/SVG 200x200px
- **自定义背景**: 上传图片作为 DIY 主题背景，推荐 1920x1080px+
- **本地存储**: 使用 localStorage 持久化，无需后端支持
- **实时预览**: 上传后立即生效

### 7. 节点管理
- **拖拽排序**: 鼠标拖拽节点卡片调整顺序
- **箭头排序**: 点击上下箭头微调位置
- **CRUD 操作**: 创建、编辑、删除节点
- **表单验证**: 名称和主机必填，主机支持 IP/域名验证

### 8. 图表功能
- **双图表**: ICMP 和 TCP 分离显示
- **节点过滤**: 复选框选择显示的节点
- **动态更新**: 每 5 秒自动刷新数据
- **时间轴**: X 轴显示时间，Y 轴显示延迟
- **悬停提示**: 显示精确时间和延迟值
- **notMerge**: 使用 `setOption(options, true)` 确保取消勾选时清除曲线

## 部署说明

### 前置要求
- Docker 20.10+
- Docker Compose 2.0+

### 启动服务
```bash
cd /root/net-sentinel
docker compose up -d --build
```

### 访问地址
- **前端**: http://localhost:8080
- **API**: http://localhost:8080/api/

### 端口映射
- Nginx: 8080 (宿主机) → 80 (容器)
- Backend: 8080 (容器内部)
- Frontend: 80 (容器内部)

### 数据持久化
- SQLite 数据库存储在 Docker volume `db-data`
- 路径: `/app/data/sentinel.db`
- WAL 模式启用，提升并发性能

### 容器权限
- Backend 容器需要 `NET_RAW` 和 `NET_ADMIN` 权限以执行 ICMP Ping

## 配置文件说明

### docker-compose.yml
- 定义 3 个服务: backend, frontend, nginx
- 使用 bridge 网络 `sentinel-net`
- backend 挂载 volume 持久化数据
- nginx 挂载配置文件为只读

### nginx/nginx.conf
- `/api/*` 代理到 backend:8080
- `/` 代理到 frontend:80
- 启用 gzip 压缩
- 设置 MIME 类型

### server/Dockerfile
- 多阶段构建: golang:1.24-alpine → alpine:latest
- 安装 gcc, musl-dev 用于 CGO (SQLite)
- 运行 `go mod tidy` 确保依赖完整
- 复制二进制到 runtime 镜像，减小体积

### web/Dockerfile
- 多阶段构建: node:20-alpine → nginx:alpine
- npm install + npm run build
- 复制 dist 到 nginx html 目录

### vite.config.ts
- 配置 Vue 插件
- 设置路径别名 `@` → `./src`
- 开发服务器代理 `/api` 到 backend

### tailwind.config.js
- 启用 `darkMode: 'class'`
- 扫描 `.vue`, `.ts`, `.tsx` 文件
- 自定义字体: Inter

## 开发说明

### 本地开发 (前端)
```bash
cd web
npm install
npm run dev  # 启动 Vite 开发服务器 (http://localhost:5173)
```

### 本地开发 (后端)
```bash
cd server
go mod tidy
go run main.go  # 启动 Gin 服务器 (http://localhost:8080)
```

### 类型检查
```bash
cd web
npm run build  # 运行 vue-tsc --noEmit 检查类型错误
```

### 代码规范
- Go: 使用 `gofmt` 格式化
- TypeScript: 启用 strict mode
- Vue: 使用 Composition API `<script setup>`

## 故障排查

### 前端无法连接后端
- 检查 nginx 容器日志: `docker compose logs nginx`
- 检查 backend 容器状态: `docker compose ps`
- 验证 API 可访问: `curl http://localhost:8080/api/nodes`

### ICMP Ping 失败
- 确认 backend 容器有 `NET_RAW` 权限
- 检查防火墙规则
- 查看后端日志: `docker compose logs backend`

### 图表不显示数据
- 打开浏览器开发者工具查看网络请求
- 确认 `/api/stats` 返回数据
- 检查节点是否已勾选

### 主题切换无效
- 清除浏览器 localStorage
- 刷新页面
- 检查浏览器控制台错误

## 性能优化

### 后端
- SQLite WAL 模式提升并发读写
- goroutine 池并发检测节点
- 定期清理历史数据 (24小时)
- 使用 channel 缓冲避免阻塞

### 前端
- ECharts 按需引入
- Vite 代码分割
- Tailwind CSS JIT 模式
- 图片使用 base64 存储在 localStorage

### 网络
- Nginx gzip 压缩
- 静态资源缓存
- API 响应精简 (仅返回���要字段)

## 安全建议

1. **生产环境**:
   - 修改默认端口 8080
   - 启用 HTTPS (配置 SSL 证书)
   - 限制 API 访问 (添加认证中间件)

2. **数据库**:
   - 定期备份 SQLite 文件
   - 考虑迁移到 PostgreSQL/MySQL (高并发场景)

3. **容器**:
   - 使用非 root 用户运行
   - 限制容器资源 (CPU/内存)
   - 定期更新基础镜像

## 扩展建议

1. **告警功能**: 节点离线时发送邮件/Webhook 通知
2. **多用户**: 添加用户认证和权限管理
3. **导出报表**: 支持 CSV/PDF 导出历史数据
4. **移动端**: 响应式设计优化或开发独立 App
5. **集群部署**: 支持多实例负载均衡

## 文件清单

### 后端文件
- `server/main.go` - 应用入口，初始化数据库、CORS、路由
- `server/api/handler.go` - API 处理器，包含所有 HTTP 端点
- `server/model/model.go` - 数据模型定义
- `server/monitor/ping.go` - ICMP/TCP 检测实现
- `server/monitor/scheduler.go` - 定时调度和数据清理
- `server/Dockerfile` - 后端容器构建配置
- `server/go.mod` - Go 模块依赖

### 前端文件
- `web/src/App.vue` - 主应用组件，包含布局、主题切换、数据获取
- `web/src/components/LatencyChart.vue` - ICMP 延迟图表组件
- `web/src/components/TcpChart.vue` - TCP 延迟图表组件
- `web/src/components/NodeManager.vue` - 节点管理面板
- `web/src/components/LuxurianceBackground.vue` - 动态粒子背景
- `web/src/components/SettingsPanel.vue` - DIY 设置面板
- `web/src/main.ts` - Vue 应用入口
- `web/src/style.css` - 全局样式
- `web/Dockerfile` - 前端容器构建配置
- `web/package.json` - npm 依赖
- `web/vite.config.ts` - Vite 构建配置
- `web/tailwind.config.js` - Tailwind CSS 配置
- `web/tsconfig.json` - TypeScript 配置

### 部署文件
- `docker-compose.yml` - Docker Compose 编排
- `nginx/nginx.conf` - Nginx 反向代理配置

## 快速开始

```bash
# 克隆或进入项目目录
cd /root/net-sentinel

# 构建并启动所有服务
docker compose up -d --build

# 查看服务状态
docker compose ps

# 查看日志
docker compose logs -f

# 访问应用
# 浏览器打开 http://localhost:8080
```

## 许可证

本项目为内部使用，未指定开源许可证。

---

**最后更新**: 2026-02-14
**版本**: 1.0.0
**作者**: NetSentinel Team
