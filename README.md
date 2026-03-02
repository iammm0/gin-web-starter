# Gin Web Starter

基于 Gin 的 Web 服务脚手架，集成 MySQL、Redis、Zap 日志与 Viper 配置。

## 技术栈

- **Web 框架**: [Gin](https://github.com/gin-gonic/gin)
- **ORM**: [GORM](https://gorm.io/) + MySQL
- **缓存**: Redis（通过 scr 客户端）
- **配置**: [Viper](https://github.com/spf13/viper)（YAML）
- **日志**: [Zap](https://go.uber.org/zap) + Lumberjack 轮转

## 项目结构

```
.
├── cmd/                 # 额外可执行入口（如 foo）
├── configs/             # 环境配置（dev.yaml / prod.yaml）
├── global/              # 全局变量与配置引用
├── initialize/          # 初始化逻辑（日志、配置、DB、Redis）
├── internal/
│   └── controller/     # 控制器
├── middleware/         # 中间件（CORS、日志等）
├── router/             # 路由注册
├── component/          # 通用组件（如统一响应）
├── third_party/        # 第三方 SDK
├── main.go
└── go.mod
```

## 环境要求

- Go 1.23+
- MySQL、Redis（或按需替换配置）

## 配置

- 环境通过 `-e` 指定，默认 `dev`，对应 `configs/dev.yaml` 或 `configs/prod.yaml`。
- 请在 `configs/` 下按需修改数据库与 Redis 连接信息。

## 运行

```bash
# 安装依赖
go mod tidy

# 开发环境（默认 -e dev，工作目录 -d ./，日志目录 -l ./logs）
go run main.go -d ./ -e dev -l ./logs

# 指定环境
go run main.go -e prod
```

## 启动参数

| 参数 | 简写 | 默认值 | 说明     |
|------|------|--------|----------|
| `-d` | 工作目录 | `./`   | 项目根目录 |
| `-e` | 环境     | `dev`  | 配置文件名（dev/prod） |
| `-l` | 日志目录 | `./logs` | 日志输出目录 |

## License

MIT
