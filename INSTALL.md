# 安装和运行指南

## 环境要求

- Go 1.21 或更高版本
- GCC 编译器（SQLite 需要）
- 或者 MySQL 数据库（可选）

## 方式一：使用 SQLite（推荐开发环境）

### 1. 安装 GCC 编译器

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install -y gcc
```

**CentOS/RHEL:**
```bash
sudo yum install -y gcc
```

**macOS:**
```bash
xcode-select --install
```

### 2. 安装依赖

```bash
cd /data/workspace/goCode
go mod tidy
```

### 3. 编译并运行

```bash
# 方式 1: 使用启动脚本
./start.sh

# 方式 2: 手动编译运行
CGO_ENABLED=1 go build -o app cmd/main.go
./app

# 方式 3: 直接运行（开发模式）
CGO_ENABLED=1 go run cmd/main.go
```

## 方式二：使用 MySQL

如果系统没有 GCC 或不想使用 SQLite，可以切换到 MySQL。

### 1. 安装并启动 MySQL

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install -y mysql-server
sudo systemctl start mysql
```

**使用 Docker:**
```bash
docker run -d \
  --name mysql \
  -e MYSQL_ROOT_PASSWORD=password \
  -e MYSQL_DATABASE=app_db \
  -p 3306:3306 \
  mysql:8.0
```

### 2. 创建数据库

```bash
mysql -u root -p
```

```sql
CREATE DATABASE app_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
GRANT ALL PRIVILEGES ON app_db.* TO 'root'@'localhost';
FLUSH PRIVILEGES;
```

### 3. 修改配置文件

编辑 `config/config.yaml`:

```yaml
database:
  type: mysql
  host: localhost
  port: 3306
  username: root
  password: password
  dbname: app_db
  max_open_conns: 100
  max_idle_conns: 10
```

### 4. 编译并运行

```bash
# MySQL 不需要 CGO，可以直接编译
go build -o app cmd/main.go
./app
```

## 验证服务

服务启动后，使用 curl 测试：

```bash
# 健康检查
curl http://localhost:8080/ping

# 预期输出
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "pong"
  }
}
```

## 常见问题

### 1. 编译错误：gcc not found

**问题:** Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work

**解决方案:**
- 安装 gcc 编译器（见上面说明）
- 或者切换到 MySQL

### 2. 数据库连接失败

**问题:** 初始化数据库失败: 连接数据库失败

**解决方案:**
- 检查配置文件中的数据库配置是否正确
- 确保 MySQL 服务已启动
- 检查用户名和密码是否正确
- 确保数据库已创建

### 3. 端口被占用

**问题:** bind: address already in use

**解决方案:**
- 修改 `config/config.yaml` 中的 `server.port`
- 或杀掉占用端口的进程

```bash
# 查找占用 8080 端口的进程
lsof -i :8080

# 杀掉进程
kill -9 <PID>
```

## Docker 部署（可选）

### 创建 Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

# 安装 gcc（SQLite 需要）
RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY . .

RUN go mod download
RUN CGO_ENABLED=1 go build -o app cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/app .
COPY --from=builder /app/config ./config

EXPOSE 8080

CMD ["./app"]
```

### 构建和运行

```bash
# 构建镜像
docker build -t gocode-app .

# 运行容器
docker run -d \
  --name gocode \
  -p 8080:8080 \
  -v $(pwd)/config:/root/config \
  gocode-app
```

## 生产环境建议

1. **使用 MySQL 或 PostgreSQL**
   - 性能更好
   - 支持并发
   - 易于备份和扩展

2. **启用 Release 模式**
   ```yaml
   server:
     mode: release
   ```

3. **配置日志输出到文件**
   ```yaml
   log:
     output: file
     file_path: /var/log/app/app.log
   ```

4. **使用反向代理**
   - Nginx
   - Caddy
   - Traefik

5. **使用进程管理器**
   - systemd
   - supervisor
   - pm2

## 性能优化

1. **调整数据库连接池**
   ```yaml
   database:
     max_open_conns: 100
     max_idle_conns: 10
   ```

2. **启用 Gzip 压缩**
   - 在 Nginx 或应用层启用

3. **使用缓存**
   - Redis
   - Memcached

4. **限流和熔断**
   - 添加限流中间件
   - 实现熔断机制

## 监控和运维

1. **日志收集**
   - ELK Stack
   - Loki + Grafana

2. **性能监控**
   - Prometheus + Grafana
   - New Relic

3. **健康检查**
   - 使用 `/health` 端点
   - 配置 Kubernetes Liveness 和 Readiness Probe

## 下一步

阅读 [README.md](README.md) 了解完整的 API 文档和使用说明。
