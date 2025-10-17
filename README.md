# Go Web 服务项目

基于 Gin Web 框架和 GORM ORM 框架构建的高性能 RESTful API 后端服务。

## 项目特性

- ✅ 基于 Gin 框架的高性能 HTTP 服务
- ✅ 使用 GORM 实现的 ORM 数据库操作
- ✅ 支持 SQLite / MySQL 多种数据库
- ✅ 分层架构设计（Controller - Service - Repository）
- ✅ 统一的响应格式和错误处理
- ✅ 完善的日志记录系统
- ✅ 跨域支持（CORS）
- ✅ 优雅关闭机制
- ✅ 配置文件管理

## 项目结构

```
goCode/
├── cmd/                    # 应用程序入口
│   └── main.go            # 主程序入口
├── internal/              # 私有应用代码
│   ├── controller/        # 控制器层 - 处理HTTP请求
│   │   ├── user_controller.go
│   │   └── product_controller.go
│   ├── service/           # 业务逻辑层 - 核心业务处理
│   │   ├── user_service.go
│   │   └── product_service.go
│   ├── model/             # 数据模型层 - 数据库模型定义
│   │   ├── user.go
│   │   └── product.go
│   ├── repository/        # 数据访问层 - 数据库操作封装
│   │   ├── user_repository.go
│   │   └── product_repository.go
│   └── middleware/        # 中间件 - 日志、认证、CORS等
│       ├── logger.go
│       ├── cors.go
│       └── recovery.go
├── pkg/                   # 公共库代码
│   ├── config/            # 配置管理
│   ├── database/          # 数据库初始化
│   ├── logger/            # 日志工具
│   └── response/          # 统一响应格式
├── config/                # 配置文件目录
│   └── config.yaml        # 应用配置文件
├── docs/                  # 文档目录
├── go.mod                 # Go模块依赖
└── README.md              # 项目说明文档
```

## 技术栈

- **Web 框架**: Gin v1.11.0
- **ORM 框架**: GORM v1.31.0
- **数据库驱动**: SQLite / MySQL
- **配置管理**: Viper v1.21.0
- **日志处理**: Logrus v1.9.3
- **密码加密**: bcrypt

## 快速开始

### 环境要求

- Go 1.21 或更高版本
- SQLite3（默认）或 MySQL（可选）

### 安装依赖

```bash
cd /data/workspace/goCode
go mod tidy
```

### 配置文件

编辑 `config/config.yaml` 配置文件：

```yaml
server:
  port: 8080              # 服务端口
  mode: debug             # 运行模式: debug/release
  read_timeout: 60        # 读取超时（秒）
  write_timeout: 60       # 写入超时（秒）

database:
  type: sqlite            # 数据库类型: sqlite/mysql
  dbname: app.db          # SQLite数据库文件名
  max_open_conns: 100     # 最大打开连接数
  max_idle_conns: 10      # 最大空闲连接数

log:
  level: debug            # 日志级别: debug/info/warn/error
  format: text            # 日志格式: text/json
  output: stdout          # 输出目标: stdout/file
  file_path: logs/app.log # 日志文件路径
```

### 运行服务

```bash
# 开发模式运行
go run cmd/main.go

# 编译并运行
go build -o app cmd/main.go
./app
```

服务启动后，默认监听在 `http://localhost:8080`

## API 接口文档

### 健康检查

#### Ping
```http
GET /ping
```

响应示例:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "pong"
  }
}
```

#### Health Check
```http
GET /health
```

响应示例:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "status": "healthy",
    "time": "2025-10-17 10:30:00"
  }
}
```

### 用户管理 API

#### 1. 创建用户

```http
POST /api/v1/users
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "phone": "13800138000"
}
```

响应:
```json
{
  "code": 200,
  "message": "创建用户成功",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "phone": "13800138000",
    "status": 1,
    "created_at": "2025-10-17T10:30:00Z",
    "updated_at": "2025-10-17T10:30:00Z"
  }
}
```

#### 2. 获取用户详情

```http
GET /api/v1/users/{id}
```

#### 3. 获取用户列表

```http
GET /api/v1/users?page=1&page_size=10
```

响应:
```json
{
  "code": 200,
  "message": "success",
  "data": [...],
  "total": 100,
  "page": 1,
  "page_size": 10
}
```

#### 4. 更新用户

```http
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "username": "newusername",
  "email": "newemail@example.com"
}
```

#### 5. 删除用户

```http
DELETE /api/v1/users/{id}
```

### 产品管理 API

#### 1. 创建产品

```http
POST /api/v1/products
Content-Type: application/json

{
  "name": "测试产品",
  "description": "这是一个测试产品",
  "price": 99.99,
  "stock": 100,
  "category": "电子产品"
}
```

#### 2. 获取产品详情

```http
GET /api/v1/products/{id}
```

#### 3. 获取产品列表

```http
GET /api/v1/products?page=1&page_size=10&category=电子产品&keyword=手机
```

查询参数:
- `page`: 页码（默认: 1）
- `page_size`: 每页数量（默认: 10）
- `category`: 分类筛选（可选）
- `keyword`: 关键词搜索（可选）

#### 4. 更新产品

```http
PUT /api/v1/products/{id}
Content-Type: application/json

{
  "name": "新产品名称",
  "price": 199.99,
  "stock": 50
}
```

#### 5. 删除产品

```http
DELETE /api/v1/products/{id}
```

## 统一响应格式

### 成功响应

```json
{
  "code": 200,
  "message": "success",
  "data": { ... }
}
```

### 错误响应

```json
{
  "code": 40001,
  "message": "参数验证失败",
  "error": "详细错误信息"
}
```

### 状态码定义

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 40001-40099 | 请求参数错误 |
| 40101-40199 | 未认证 |
| 40301-40399 | 无权限 |
| 40401-40499 | 资源不存在 |
| 50001-50099 | 业务逻辑错误 |
| 50101-50199 | 数据库错误 |
| 50201-50299 | 系统内部错误 |

## 数据库模型

### User（用户表）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键ID |
| username | VARCHAR(50) | 用户名（唯一） |
| email | VARCHAR(100) | 邮箱（唯一） |
| password | VARCHAR(255) | 密码（加密） |
| phone | VARCHAR(20) | 手机号 |
| status | TINYINT | 状态（1:正常, 0:禁用） |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |
| deleted_at | DATETIME | 删除时间（软删除） |

### Product（产品表）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键ID |
| name | VARCHAR(100) | 产品名称 |
| description | TEXT | 产品描述 |
| price | DECIMAL(10,2) | 价格 |
| stock | INT | 库存数量 |
| category | VARCHAR(50) | 分类 |
| status | TINYINT | 状态（1:上架, 0:下架） |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |
| deleted_at | DATETIME | 删除时间（软删除） |

## 测试

### 使用 curl 测试

```bash
# 健康检查
curl http://localhost:8080/ping

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "phone": "13800138000"
  }'

# 获取用户列表
curl http://localhost:8080/api/v1/users?page=1&page_size=10

# 创建产品
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试产品",
    "description": "这是一个测试产品",
    "price": 99.99,
    "stock": 100,
    "category": "电子产品"
  }'

# 获取产品列表
curl http://localhost:8080/api/v1/products?page=1&page_size=10
```

## 开发指南

### 添加新的 API 接口

1. 在 `internal/model` 中定义数据模型
2. 在 `internal/repository` 中实现数据访问层
3. 在 `internal/service` 中实现业务逻辑
4. 在 `internal/controller` 中实现控制器
5. 在 `cmd/main.go` 的 `setupRouter` 函数中注册路由

### 中间件开发

在 `internal/middleware` 目录下创建新的中间件文件，并在 `cmd/main.go` 中注册。

### 配置管理

所有配置项都在 `config/config.yaml` 中定义，可通过环境变量覆盖：

```bash
export APP_SERVER_PORT=9000
export APP_DATABASE_TYPE=mysql
```

## 日志管理

日志级别：debug、info、warn、error

可以通过配置文件设置日志输出格式（text/json）和输出目标（stdout/file）。

## 优雅关闭

服务支持优雅关闭，收到 SIGINT 或 SIGTERM 信号后：

1. 停止接收新请求
2. 等待现有请求处理完成（最多30秒）
3. 关闭数据库连接
4. 清理资源
5. 退出进程

## 生产环境部署

### 使用 MySQL

修改 `config/config.yaml`:

```yaml
database:
  type: mysql
  host: localhost
  port: 3306
  username: root
  password: your_password
  dbname: your_database
```

### 设置为 Release 模式

```yaml
server:
  mode: release
```

或使用环境变量:

```bash
export APP_SERVER_MODE=release
```

## 许可证

MIT License

## 贡献指南

欢迎提交 Issue 和 Pull Request！

## 联系方式

如有问题，请提交 Issue。
