# 更新日志

所有重要的项目变更都会记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
并且本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [未发布]

### 新增
- 初始版本发布
- 支持生成包含 Gin Web 框架的项目骨架
- 集成 Zap 结构化日志系统
- 集成 Viper 配置管理（支持配置文件和环境变量）
- 集成 GORM 数据库 ORM（支持 MySQL 和 PostgreSQL）
- MVC 分层架构（Controller、Service、Model、DTO、VO）
- 统一的 API 响应格式
- 健康检查端点 (/health)
- 用户管理 CRUD 示例
- Dockerfile 和 .dockerignore
- Makefile（build、test、run 命令）
- 完整的项目文档和使用示例

## [1.0.0] - 2025-10-31

### 新增
- 第一个正式版本
- 命令行工具 `scaffold-go generate`
- 支持通过 `-n` 参数指定项目名称
- 支持通过 `-o` 参数指定输出目录
- 生成完整的 Go Web 服务项目结构
- 自动创建所有必需的目录和文件
- 包含详细的 README 和使用文档

### 功能特性
- ✅ Web 框架：Gin v1.10.0
- ✅ 日志系统：Zap v1.27.0
- ✅ 配置管理：Viper v1.18.2
- ✅ 数据库 ORM：GORM v1.25.7
- ✅ MySQL 驱动：v1.5.4
- ✅ PostgreSQL 驱动：v1.5.6
- ✅ MVC 分层架构
- ✅ 统一响应格式
- ✅ Docker 支持
- ✅ Makefile 工具集

### 文档
- README.md - 项目主文档
- QUICKSTART.md - 快速开始指南
- examples/usage.md - 详细使用示例
- 生成项目的完整文档

## 未来计划

### [1.1.0] - 计划中

#### 新增
- [ ] 添加 JWT 认证模板
- [ ] 添加中间件示例（CORS、限流、认证）
- [ ] 支持选择数据库类型（MySQL/PostgreSQL/SQLite）
- [ ] 支持选择是否包含示例代码
- [ ] 添加 Swagger 文档生成
- [ ] 添加单元测试模板
- [ ] 支持 Redis 集成选项

#### 改进
- [ ] 优化模板结构
- [ ] 改进错误处理
- [ ] 添加更多配置选项
- [ ] 支持配置文件输入

### [1.2.0] - 计划中

#### 新增
- [ ] 支持微服务架构模板
- [ ] 添加 gRPC 支持
- [ ] 集成消息队列（RabbitMQ/Kafka）
- [ ] 添加定时任务示例
- [ ] 支持 Docker Compose 生成
- [ ] 添加 CI/CD 配置模板

#### 改进
- [ ] 性能优化
- [ ] 更好的文档
- [ ] 更多示例项目

### [2.0.0] - 未来版本

#### 新增
- [ ] 交互式生成（选择功能模块）
- [ ] Web UI 界面
- [ ] 插件系统
- [ ] 模板市场
- [ ] 云部署支持（K8s、云服务）

## 贡献指南

如果你有任何想法或建议，欢迎：

1. 提交 Issue 讨论新功能
2. Fork 项目并提交 Pull Request
3. 完善文档和示例
4. 分享使用经验

## 技术栈

### 命令行工具
- Go 1.21+
- Cobra - 命令行框架

### 生成的项目技术栈
- Gin - Web 框架
- Zap - 结构化日志
- Viper - 配置管理
- GORM - ORM
- MySQL/PostgreSQL - 数据库

## 反馈

如有问题或建议，请：
- 提交 Issue: https://github.com/yourusername/scaffold-go/issues
- 发送邮件: your-email@example.com

---

**感谢所有贡献者！** 🙏

