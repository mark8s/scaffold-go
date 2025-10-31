# scaffold-go

一键生成标准化 Go 服务骨架的命令行工具。

## 功能特性

🚀 **快速生成**：一键生成完整的 Go Web 服务项目

📦 **开箱即用**：包含以下预配置组件：
- **Web 框架**：Gin
- **日志系统**：Zap（结构化日志）
- **配置管理**：Viper（支持配置文件和环境变量）
- **数据库 ORM**：GORM（默认 SQLite，支持 MySQL、PostgreSQL）
- **MVC 分层架构**：controller、service、model、dto、vo
- **统一响应格式**：标准化的 API 响应
- **Swagger 文档**：自动生成的 API 文档
- **健康检查**：/health 端点
- **Docker 支持**：Dockerfile 和 .dockerignore
- **Make 工具**：build、test、run、swagger 命令

## 安装

### 从源码安装

```bash
git clone https://github.com/yourusername/scaffold-go.git
cd scaffold-go
go build -o scaffold-go
```

### 添加到 PATH（可选）

**Linux/macOS:**
```bash
sudo mv scaffold-go /usr/local/bin/
```

**Windows:**
将 `scaffold-go.exe` 移动到你的 PATH 中的某个目录。

## 使用方法

### 生成新项目

```bash
scaffold-go generate -n my-project
```

或指定输出目录：

```bash
scaffold-go generate -n my-project -o /path/to/output
```

### 命令参数

- `-n, --name`: 项目名称（必填）
- `-o, --output`: 输出目录（默认为当前目录）

### 示例

```bash
# 在当前目录生成项目
scaffold-go generate -n blog-api

# 在指定目录生成项目
scaffold-go generate -n user-service -o ~/projects
```

## 生成的项目结构

```
my-project/
├── cmd/
│   └── server/            # 服务器启动逻辑
├── configs/
│   ├── config.yaml        # 配置文件
│   └── config.example.yaml # 配置示例
├── internal/
│   ├── controller/        # 控制器层（处理 HTTP 请求）
│   ├── service/           # 服务层（业务逻辑）
│   ├── model/             # 数据模型（数据库表结构）
│   ├── dto/               # 数据传输对象（请求参数）
│   ├── vo/                # 视图对象（响应数据）
│   └── router/            # 路由配置
├── pkg/
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── logger/            # 日志系统
│   └── response/          # 统一响应
├── .dockerignore
├── .env.example
├── .gitignore
├── Dockerfile
├── Makefile
├── go.mod
├── main.go
└── README.md
```

## 快速开始（生成的项目）

生成项目后，进入项目目录：

```bash
cd my-project
```

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库

编辑 `configs/config.yaml`：

```yaml
server:
  port: 8080
  mode: debug

database:
  driver: mysql
  host: localhost
  port: 3306
  username: root
  password: your_password
  database: myapp
  charset: utf8mb4

logger:
  level: info
  output_path: logs/app.log
```

或使用环境变量：

```bash
export DATABASE_PASSWORD=your_password
```

### 3. 安装 Swagger CLI（首次使用需要）

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### 4. 运行项目

```bash
# 使用 Makefile（推荐，自动生成 Swagger 文档）
make run

# 或手动生成 Swagger 文档后运行
swag init
go run main.go
```

服务将在 http://localhost:8080 启动。

### 5. 访问 Swagger 文档

打开浏览器访问：
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **API JSON**: http://localhost:8080/swagger/doc.json

### 6. 测试 API

你可以使用 Swagger UI 测试 API，或使用 curl：

```bash
# 健康检查
curl http://localhost:8080/health

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'

# 获取用户列表
curl http://localhost:8080/api/v1/users
```

## 生成的项目包含的功能

### API 接口示例

生成的项目包含完整的用户管理 CRUD 接口：

- `GET /health` - 健康检查
- `GET /swagger/*` - Swagger API 文档
- `POST /api/v1/users` - 创建用户
- `GET /api/v1/users/:id` - 获取用户详情
- `GET /api/v1/users` - 获取用户列表（支持分页）
- `PUT /api/v1/users/:id` - 更新用户
- `DELETE /api/v1/users/:id` - 删除用户

所有接口都包含完整的 Swagger 注释，访问 `/swagger/index.html` 查看详细文档。

### 统一响应格式

所有 API 响应遵循统一格式：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

### MVC 分层架构

- **Controller（控制器）**：处理 HTTP 请求，参数验证
- **Service（服务）**：业务逻辑处理
- **Model（模型）**：数据库表结构定义
- **DTO（数据传输对象）**：API 请求参数定义
- **VO（视图对象）**：API 响应数据定义

### 配置管理

支持多种配置方式：

1. **配置文件**：`configs/config.yaml`
2. **环境变量**：使用下划线分隔，如 `DATABASE_PASSWORD`
3. **优先级**：环境变量 > 配置文件 > 默认值

### 数据库支持

支持多种数据库：

- **SQLite**（默认）：开箱即用，无需安装
- **MySQL**：适合生产环境
- **PostgreSQL**：适合生产环境

自动创建表结构（GORM AutoMigrate）。

切换数据库只需修改配置文件中的 `database.driver`。

### 日志系统

基于 Zap 的结构化日志：

- 同时输出到控制台和文件
- JSON 格式便于日志分析
- 支持日志级别配置

### Docker 支持

包含完整的 Docker 配置：

```bash
# 构建镜像
make docker-build

# 运行容器
docker run -p 8080:8080 my-project:latest
```

### Makefile 命令

```bash
make build        # 编译项目
make test         # 运行测试
make run          # 编译并运行（自动生成 Swagger 文档）
make swagger      # 生成 Swagger 文档
make clean        # 清理构建文件
make deps         # 下载依赖
make docker-build # 构建 Docker 镜像
make docker-run   # 运行 Docker 容器
make fmt          # 格式化代码
```

## 开发建议

1. **环境变量**：敏感信息（如数据库密码）使用环境变量
2. **配置文件**：不要提交包含敏感信息的配置文件到 Git
3. **日志级别**：生产环境使用 `info` 或 `warn` 级别
4. **数据库迁移**：使用 GORM 的 AutoMigrate 或手动迁移脚本
5. **密码加密**：实际项目中应该加密存储密码（示例中未实现）

## 扩展开发

生成的项目是一个起点，你可以：

1. 添加更多 Model、Controller、Service
2. 添加认证和授权中间件
3. 集成 Redis 缓存
4. 添加消息队列
5. 集成 Swagger 文档
6. 添加单元测试和集成测试

## 常见问题

### Q: 如何修改默认端口？

A: 修改 `configs/config.yaml` 中的 `server.port`，或设置环境变量 `SERVER_PORT`。

### Q: 如何切换数据库？

A: 修改 `configs/config.yaml` 中的 `database.driver`，支持 `mysql` 和 `postgres`。

### Q: 如何添加新的 API 接口？

A: 按照以下步骤：
1. 在 `internal/model` 创建数据模型
2. 在 `internal/dto` 创建请求 DTO
3. 在 `internal/vo` 创建响应 VO
4. 在 `internal/service` 创建服务
5. 在 `internal/controller` 创建控制器
6. 在 `internal/router` 注册路由

### Q: 如何配置生产环境？

A: 
1. 修改 `server.mode` 为 `release`
2. 修改 `logger.level` 为 `info` 或 `warn`
3. 配置正确的数据库连接
4. 使用环境变量管理敏感信息

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 联系方式

如有问题或建议，请提交 Issue。

