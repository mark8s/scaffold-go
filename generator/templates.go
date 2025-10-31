package generator

// goModTemplate go.mod 模板
const goModTemplate = `module {{.ModuleName}}

go 1.21

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/spf13/viper v1.18.2
	github.com/swaggo/files v1.0.1
	github.com/swaggo/gin-swagger v1.6.0
	github.com/swaggo/swag v1.16.3
	go.uber.org/zap v1.27.0
	gorm.io/driver/mysql v1.5.4
	gorm.io/driver/postgres v1.5.6
	gorm.io/driver/sqlite v1.5.5
	gorm.io/gorm v1.25.7
)
`

// mainTemplate main.go 模板
const mainTemplate = `package main

import (
	"{{.ModuleName}}/cmd/server"
	_ "{{.ModuleName}}/docs"
	"{{.ModuleName}}/pkg/config"
	"{{.ModuleName}}/pkg/database"
	"{{.ModuleName}}/pkg/logger"
)

// @title           {{.ProjectName}} API
// @version         1.0
// @description     基于 Gin、Zap、Viper、GORM 的标准化 Go Web 服务
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// 初始化配置
	config.Init()

	// 初始化日志
	logger.Init()

	// 初始化数据库
	database.Init()

	// 启动服务器
	server.Run()
}
`

// serverTemplate cmd/server/server.go 模板
const serverTemplate = `package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{.ModuleName}}/internal/router"
	"{{.ModuleName}}/pkg/config"
	"{{.ModuleName}}/pkg/logger"
)

// Run 启动服务器
func Run() {
	// 创建路由
	r := router.Setup()

	// 配置服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.GetConfig().Server.Port),
		Handler: r,
	}

	// 启动服务器
	go func() {
		logger.Info("启动服务器",
			"port", config.GetConfig().Server.Port,
			"mode", config.GetConfig().Server.Mode,
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("服务器启动失败", "error", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务器强制关闭", "error", err)
	}

	logger.Info("服务器已关闭")
}
`

// healthControllerTemplate health controller 模板
const healthControllerTemplate = `package controller

import (
	"github.com/gin-gonic/gin"
	"{{.ModuleName}}/pkg/database"
	"{{.ModuleName}}/pkg/response"
)

// HealthController 健康检查控制器
type HealthController struct{}

// NewHealthController 创建健康检查控制器
func NewHealthController() *HealthController {
	return &HealthController{}
}

// Health 健康检查
// @Summary      健康检查
// @Description  检查服务和数据库连接状态
// @Tags         系统
// @Produce      json
// @Success      200  {object}  response.Response{data=object{status=string,database=string}}
// @Failure      200  {object}  response.Response
// @Router       /health [get]
func (h *HealthController) Health(c *gin.Context) {
	// 检查数据库连接
	db := database.GetDB()
	sqlDB, err := db.DB()
	if err != nil {
		response.Error(c, "数据库连接失败")
		return
	}

	if err := sqlDB.Ping(); err != nil {
		response.Error(c, "数据库 ping 失败")
		return
	}

	response.Success(c, gin.H{
		"status":   "ok",
		"database": "connected",
	})
}
`

// userControllerTemplate user controller 模板
const userControllerTemplate = `package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"{{.ModuleName}}/internal/dto"
	"{{.ModuleName}}/internal/service"
	"{{.ModuleName}}/pkg/response"
)

// UserController 用户控制器
type UserController struct {
	userService service.UserService
}

// NewUserController 创建用户控制器
func NewUserController() *UserController {
	return &UserController{
		userService: service.NewUserService(),
	}
}

// Create 创建用户
// @Summary      创建用户
// @Description  创建一个新用户
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateUserRequest  true  "创建用户请求"
// @Success      200      {object}  response.Response{data=vo.UserVO}
// @Failure      200      {object}  response.Response
// @Router       /api/v1/users [post]
func (u *UserController) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMessage(c, "参数错误", err.Error())
		return
	}

	userVO, err := u.userService.CreateUser(&req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, userVO)
}

// GetByID 根据 ID 获取用户
// @Summary      获取用户详情
// @Description  根据用户 ID 获取用户详细信息
// @Tags         用户管理
// @Produce      json
// @Param        id   path      int  true  "用户 ID"
// @Success      200  {object}  response.Response{data=vo.UserVO}
// @Failure      200  {object}  response.Response
// @Router       /api/v1/users/{id} [get]
func (u *UserController) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.ErrorWithMessage(c, "参数错误", "无效的用户 ID")
		return
	}

	userVO, err := u.userService.GetUserByID(uint(id))
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, userVO)
}

// List 获取用户列表
// @Summary      获取用户列表
// @Description  分页获取用户列表
// @Tags         用户管理
// @Produce      json
// @Param        page       query     int  false  "页码"      default(1)
// @Param        page_size  query     int  false  "每页数量"  default(10)
// @Success      200        {object}  response.Response{data=object{list=[]vo.UserVO,total=int,page=int,page_size=int}}
// @Failure      200        {object}  response.Response
// @Router       /api/v1/users [get]
func (u *UserController) List(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := u.userService.ListUsers(page, pageSize)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":      users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Update 更新用户
// @Summary      更新用户
// @Description  更新用户信息
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        id       path      int                    true  "用户 ID"
// @Param        request  body      dto.UpdateUserRequest  true  "更新用户请求"
// @Success      200      {object}  response.Response{data=vo.UserVO}
// @Failure      200      {object}  response.Response
// @Router       /api/v1/users/{id} [put]
func (u *UserController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.ErrorWithMessage(c, "参数错误", "无效的用户 ID")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMessage(c, "参数错误", err.Error())
		return
	}

	userVO, err := u.userService.UpdateUser(uint(id), &req)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, userVO)
}

// Delete 删除用户
// @Summary      删除用户
// @Description  根据 ID 删除用户
// @Tags         用户管理
// @Produce      json
// @Param        id   path      int  true  "用户 ID"
// @Success      200  {object}  response.Response
// @Failure      200  {object}  response.Response
// @Router       /api/v1/users/{id} [delete]
func (u *UserController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.ErrorWithMessage(c, "参数错误", "无效的用户 ID")
		return
	}

	if err := u.userService.DeleteUser(uint(id)); err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}
`

// userServiceTemplate user service 模板
const userServiceTemplate = `package service

import (
	"errors"

	"{{.ModuleName}}/internal/dto"
	"{{.ModuleName}}/internal/model"
	"{{.ModuleName}}/internal/vo"
	"{{.ModuleName}}/pkg/database"
)

// UserService 用户服务接口
type UserService interface {
	// 创建用户
	CreateUser(req *dto.CreateUserRequest) (*vo.UserVO, error)
	// 根据 ID 获取用户
	GetUserByID(id uint) (*vo.UserVO, error)
	// 获取用户列表
	ListUsers(page, pageSize int) ([]*vo.UserVO, int64, error)
	// 更新用户
	UpdateUser(id uint, req *dto.UpdateUserRequest) (*vo.UserVO, error)
	// 删除用户
	DeleteUser(id uint) error
}

// userServiceImpl 用户服务实现
type userServiceImpl struct{}

// NewUserService 创建用户服务
func NewUserService() UserService {
	return &userServiceImpl{}
}

// CreateUser 创建用户
func (s *userServiceImpl) CreateUser(req *dto.CreateUserRequest) (*vo.UserVO, error) {
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password, // 实际项目中应该加密密码
	}

	db := database.GetDB()
	if err := db.Create(user).Error; err != nil {
		return nil, err
	}

	return s.toVO(user), nil
}

// GetUserByID 根据 ID 获取用户
func (s *userServiceImpl) GetUserByID(id uint) (*vo.UserVO, error) {
	var user model.User
	db := database.GetDB()
	if err := db.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	return s.toVO(&user), nil
}

// ListUsers 获取用户列表
func (s *userServiceImpl) ListUsers(page, pageSize int) ([]*vo.UserVO, int64, error) {
	var users []model.User
	var total int64

	db := database.GetDB()

	// 获取总数
	if err := db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	// 转换为 VO
	vos := make([]*vo.UserVO, len(users))
	for i, user := range users {
		vos[i] = s.toVO(&user)
	}

	return vos, total, nil
}

// UpdateUser 更新用户
func (s *userServiceImpl) UpdateUser(id uint, req *dto.UpdateUserRequest) (*vo.UserVO, error) {
	var user model.User
	db := database.GetDB()

	if err := db.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 更新字段
	updates := map[string]interface{}{}
	if req.Username != nil {
		updates["username"] = *req.Username
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}

	if len(updates) > 0 {
		if err := db.Model(&user).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return s.toVO(&user), nil
}

// DeleteUser 删除用户
func (s *userServiceImpl) DeleteUser(id uint) error {
	db := database.GetDB()
	result := db.Delete(&model.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("用户不存在")
	}
	return nil
}

// toVO 转换为 VO
func (s *userServiceImpl) toVO(user *model.User) *vo.UserVO {
	return &vo.UserVO{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
`

// userModelTemplate user model 模板
const userModelTemplate = `package model

import (
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	gorm.Model
	Username string ` + "`gorm:\"uniqueIndex;not null;size:50\" json:\"username\"`" + `
	Email    string ` + "`gorm:\"uniqueIndex;not null;size:100\" json:\"email\"`" + `
	Password string ` + "`gorm:\"not null;size:255\" json:\"-\"`" + `
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
`

// userDtoTemplate user dto 模板
const userDtoTemplate = `package dto

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string ` + "`json:\"username\" binding:\"required,min=3,max=50\"`" + `
	Email    string ` + "`json:\"email\" binding:\"required,email\"`" + `
	Password string ` + "`json:\"password\" binding:\"required,min=6\"`" + `
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Username *string ` + "`json:\"username\" binding:\"omitempty,min=3,max=50\"`" + `
	Email    *string ` + "`json:\"email\" binding:\"omitempty,email\"`" + `
}
`

// userVoTemplate user vo 模板
const userVoTemplate = `package vo

import "time"

// UserVO 用户视图对象
type UserVO struct {
	ID        uint      ` + "`json:\"id\"`" + `
	Username  string    ` + "`json:\"username\"`" + `
	Email     string    ` + "`json:\"email\"`" + `
	CreatedAt time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`json:\"updated_at\"`" + `
}
`

// routerTemplate router 模板
const routerTemplate = `package router

import (
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"{{.ModuleName}}/internal/controller"
	"{{.ModuleName}}/pkg/config"
	"{{.ModuleName}}/pkg/logger"
)

// Setup 设置路由
func Setup() *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(config.GetConfig().Server.Mode)

	r := gin.New()

	// 中间件
	r.Use(gin.Recovery())
	r.Use(loggerMiddleware())

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 健康检查
	healthCtrl := controller.NewHealthController()
	r.GET("/health", healthCtrl.Health)

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 用户路由
		userCtrl := controller.NewUserController()
		users := api.Group("/users")
		{
			users.POST("", userCtrl.Create)
			users.GET("/:id", userCtrl.GetByID)
			users.GET("", userCtrl.List)
			users.PUT("/:id", userCtrl.Update)
			users.DELETE("/:id", userCtrl.Delete)
		}
	}

	return r
}

// loggerMiddleware 日志中间件
func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 开始时间
		start := time.Now()

		// 处理请求
		c.Next()

		// 记录日志
		duration := time.Since(start)
		logger.Info("HTTP 请求",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", duration.String(),
			"ip", c.ClientIP(),
		)
	}
}
`

// configTemplate config 模板
const configTemplate = `package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

var cfg *Config

// Config 配置结构
type Config struct {
	Server   ServerConfig   ` + "`mapstructure:\"server\"`" + `
	Database DatabaseConfig ` + "`mapstructure:\"database\"`" + `
	Logger   LoggerConfig   ` + "`mapstructure:\"logger\"`" + `
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int    ` + "`mapstructure:\"port\"`" + `
	Mode string ` + "`mapstructure:\"mode\"`" + `
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string ` + "`mapstructure:\"driver\"`" + `
	Host     string ` + "`mapstructure:\"host\"`" + `
	Port     int    ` + "`mapstructure:\"port\"`" + `
	Username string ` + "`mapstructure:\"username\"`" + `
	Password string ` + "`mapstructure:\"password\"`" + `
	Database string ` + "`mapstructure:\"database\"`" + `
	Charset  string ` + "`mapstructure:\"charset\"`" + `
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level      string ` + "`mapstructure:\"level\"`" + `
	OutputPath string ` + "`mapstructure:\"output_path\"`" + `
}

// Init 初始化配置
func Init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// 支持环境变量
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("警告: 读取配置文件失败: %v, 使用默认配置", err)
	}

	// 解析配置
	cfg = &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		log.Fatalf("解析配置失败: %v", err)
	}
}

// setDefaults 设置默认值
func setDefaults() {
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")

	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 3306)
	viper.SetDefault("database.username", "root")
	viper.SetDefault("database.password", "")
	viper.SetDefault("database.database", "data.db")
	viper.SetDefault("database.charset", "utf8mb4")

	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.output_path", "logs/app.log")
}

// GetConfig 获取配置
func GetConfig() *Config {
	return cfg
}
`

// databaseTemplate database 模板
const databaseTemplate = `package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"{{.ModuleName}}/internal/model"
	"{{.ModuleName}}/pkg/config"
)

var db *gorm.DB

// Init 初始化数据库
func Init() {
	cfg := config.GetConfig()

	var dialector gorm.Dialector

	switch cfg.Database.Driver {
	case "sqlite":
		// SQLite 数据库
		dialector = sqlite.Open(cfg.Database.Database)

	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			cfg.Database.Username,
			cfg.Database.Password,
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.Database,
			cfg.Database.Charset,
		)
		dialector = mysql.Open(dsn)

	case "postgres", "postgresql":
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.Username,
			cfg.Database.Password,
			cfg.Database.Database,
		)
		dialector = postgres.Open(dsn)

	default:
		log.Fatalf("不支持的数据库驱动: %s", cfg.Database.Driver)
	}

	var err error
	db, err = gorm.Open(dialector, &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 配置连接池（SQLite 不需要）
	if cfg.Database.Driver != "sqlite" {
		sqlDB, err := db.DB()
		if err != nil {
			log.Fatalf("获取数据库连接失败: %v", err)
		}

		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	// 自动迁移
	if err := autoMigrate(); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	log.Println("数据库初始化成功")
}

// autoMigrate 自动迁移
func autoMigrate() error {
	return db.AutoMigrate(
		&model.User{},
	)
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return db
}
`

// loggerTemplate logger 模板
const loggerTemplate = `package logger

import (
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"{{.ModuleName}}/pkg/config"
)

var logger *zap.Logger

// Init 初始化日志
func Init() {
	cfg := config.GetConfig()

	// 创建日志目录
	if err := os.MkdirAll("logs", 0755); err != nil {
		log.Fatalf("创建日志目录失败: %v", err)
	}

	// 日志级别
	level := zapcore.InfoLevel
	switch cfg.Logger.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 输出到控制台和文件
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
	fileEncoder := zapcore.NewJSONEncoder(encoderConfig)

	// 输出到文件
	logFile, err := os.OpenFile(cfg.Logger.OutputPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("打开日志文件失败: %v", err)
	}

	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level),
		zapcore.NewCore(fileEncoder, zapcore.AddSync(logFile), level),
	)

	logger = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))

	log.Println("日志初始化成功")
}

// Debug 输出 debug 日志
func Debug(msg string, fields ...interface{}) {
	logger.Sugar().Debugw(msg, fields...)
}

// Info 输出 info 日志
func Info(msg string, fields ...interface{}) {
	logger.Sugar().Infow(msg, fields...)
}

// Warn 输出 warn 日志
func Warn(msg string, fields ...interface{}) {
	logger.Sugar().Warnw(msg, fields...)
}

// Error 输出 error 日志
func Error(msg string, fields ...interface{}) {
	logger.Sugar().Errorw(msg, fields...)
}

// Fatal 输出 fatal 日志并退出
func Fatal(msg string, fields ...interface{}) {
	logger.Sugar().Fatalw(msg, fields...)
}

// GetLogger 获取日志实例
func GetLogger() *zap.Logger {
	return logger
}
`

// responseTemplate response 模板
const responseTemplate = `package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         ` + "`json:\"code\"`" + `
	Message string      ` + "`json:\"message\"`" + `
	Data    interface{} ` + "`json:\"data,omitempty\"`" + `
}

// 响应码
const (
	CodeSuccess = 0
	CodeError   = 1
)

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

// Error 错误响应
func Error(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeError,
		Message: message,
	})
}

// ErrorWithMessage 自定义错误消息
func ErrorWithMessage(c *gin.Context, message, detail string) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeError,
		Message: message + ": " + detail,
	})
}

// ErrorWithCode 自定义错误码和消息
func ErrorWithCode(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}
`

// configYamlTemplate config.yaml 模板
const configYamlTemplate = `server:
  port: 8080
  mode: debug  # debug, release, test

database:
  driver: sqlite  # sqlite, mysql, postgres
  # SQLite 配置（driver 为 sqlite 时）
  database: data.db
  
  # MySQL/PostgreSQL 配置（driver 为 mysql 或 postgres 时）
  # host: localhost
  # port: 3306
  # username: root
  # password: root
  # database: myapp
  # charset: utf8mb4

logger:
  level: info  # debug, info, warn, error
  output_path: logs/app.log
`

// configExampleYamlTemplate config.example.yaml 模板
const configExampleYamlTemplate = `server:
  port: 8080
  mode: debug  # debug, release, test

database:
  driver: sqlite  # sqlite, mysql, postgres
  # SQLite 配置（driver 为 sqlite 时，开箱即用）
  database: data.db
  
  # MySQL 配置示例
  # driver: mysql
  # host: localhost
  # port: 3306
  # username: root
  # password: your_password
  # database: myapp
  # charset: utf8mb4
  
  # PostgreSQL 配置示例
  # driver: postgres
  # host: localhost
  # port: 5432
  # username: postgres
  # password: your_password
  # database: myapp

logger:
  level: info  # debug, info, warn, error
  output_path: logs/app.log
`

// envExampleTemplate .env.example 模板
const envExampleTemplate = `# 服务器配置
SERVER_PORT=8080
SERVER_MODE=debug

# 数据库配置
DATABASE_DRIVER=sqlite
DATABASE_DATABASE=data.db

# MySQL/PostgreSQL 配置（如需使用，取消注释）
# DATABASE_DRIVER=mysql
# DATABASE_HOST=localhost
# DATABASE_PORT=3306
# DATABASE_USERNAME=root
# DATABASE_PASSWORD=your_password
# DATABASE_DATABASE=myapp
# DATABASE_CHARSET=utf8mb4

# 日志配置
LOGGER_LEVEL=info
LOGGER_OUTPUT_PATH=logs/app.log
`

// gitignoreTemplate .gitignore 模板
const gitignoreTemplate = `# Binaries for programs and plugins
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary, built with 'go test -c'
*.test

# Output of the go coverage tool
*.out

# Go workspace file
go.work

# Dependency directories
vendor/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Application
logs/
*.log
configs/config.yaml
.env

# Build
bin/
dist/

# Swagger docs (auto-generated)
docs/

# SQLite database
*.db
*.sqlite
*.sqlite3
`

// dockerfileTemplate Dockerfile 模板
const dockerfileTemplate = `# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制 go.mod 和 go.sum
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs

# 设置时区
ENV TZ=Asia/Shanghai

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./main"]
`

// dockerignoreTemplate .dockerignore 模板
const dockerignoreTemplate = `.git
.gitignore
README.md
.vscode/
.idea/
*.swp
*.swo
*~
.DS_Store
Thumbs.db
logs/
*.log
.env
bin/
dist/
`

// makefileTemplate Makefile 模板
const makefileTemplate = `.PHONY: build test run clean docker-build docker-run swagger

# 项目名称
PROJECT_NAME={{.ProjectName}}

# Go 参数
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=$(PROJECT_NAME)

# 构建
build:
	$(GOBUILD) -o bin/$(BINARY_NAME) -v

# 测试
test:
	$(GOTEST) -v ./...

# 运行
run: swagger
	$(GOBUILD) -o bin/$(BINARY_NAME) -v
	./bin/$(BINARY_NAME)

# 清理
clean:
	rm -rf bin/
	rm -rf logs/
	rm -rf docs/

# 下载依赖
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# 生成 Swagger 文档
swagger:
	@echo "生成 Swagger 文档..."
	@which swag > /dev/null || (echo "请先安装 swag: go install github.com/swaggo/swag/cmd/swag@latest" && exit 1)
	swag init

# Docker 构建
docker-build:
	docker build -t $(PROJECT_NAME):latest .

# Docker 运行
docker-run:
	docker run -p 8080:8080 --name $(PROJECT_NAME) $(PROJECT_NAME):latest

# 开发模式（热重载需要安装 air: go install github.com/cosmtrek/air@latest）
dev: swagger
	air

# 格式化代码
fmt:
	$(GOCMD) fmt ./...

# 静态检查
lint:
	golangci-lint run

# 帮助
help:
	@echo "可用命令:"
	@echo "  make build        - 编译项目"
	@echo "  make test         - 运行测试"
	@echo "  make run          - 编译并运行（自动生成 Swagger 文档）"
	@echo "  make clean        - 清理构建文件"
	@echo "  make deps         - 下载依赖"
	@echo "  make swagger      - 生成 Swagger 文档"
	@echo "  make docker-build - 构建 Docker 镜像"
	@echo "  make docker-run   - 运行 Docker 容器"
	@echo "  make dev          - 开发模式（热重载）"
	@echo "  make fmt          - 格式化代码"
	@echo "  make lint         - 静态检查"
`

// readmeTemplate README.md 模板
const readmeTemplate = `# {{.ProjectName}}

基于 Gin、Zap、Viper、GORM 的标准化 Go Web 服务。

## 特性

- ✅ Web 框架：Gin
- ✅ 日志系统：Zap（结构化日志）
- ✅ 配置管理：Viper（支持配置文件和环境变量）
- ✅ 数据库 ORM：GORM（支持 MySQL、PostgreSQL）
- ✅ MVC 分层架构
- ✅ 统一响应格式
- ✅ Swagger API 文档
- ✅ 健康检查端点
- ✅ Docker 支持
- ✅ Makefile 工具

## 项目结构

` + "```" + `
.
├── cmd/                    # 命令入口
│   └── server/            # 服务器启动
├── configs/               # 配置文件
│   ├── config.yaml        # 配置文件
│   └── config.example.yaml # 配置示例
├── internal/              # 内部包
│   ├── controller/        # 控制器层
│   ├── service/           # 服务层
│   ├── model/             # 数据模型
│   ├── dto/               # 数据传输对象
│   ├── vo/                # 视图对象
│   └── router/            # 路由
├── pkg/                   # 公共包
│   ├── config/            # 配置管理
│   ├── database/          # 数据库
│   ├── logger/            # 日志
│   └── response/          # 统一响应
├── Dockerfile             # Docker 文件
├── Makefile              # Make 命令
├── go.mod                # Go 模块
└── main.go               # 入口文件
` + "```" + `

## 快速开始

### 前置要求

- Go 1.21+
- MySQL 5.7+ 或 PostgreSQL 12+

### 安装依赖

` + "```bash" + `
go mod tidy
` + "```" + `

### 配置

1. 复制配置文件：

` + "```bash" + `
cp configs/config.example.yaml configs/config.yaml
` + "```" + `

2. 修改 ` + "`configs/config.yaml`" + ` 中的配置，特别是数据库连接信息

3. 或者使用环境变量（环境变量会覆盖配置文件）：

` + "```bash" + `
export DATABASE_PASSWORD=your_password
` + "```" + `

### 运行

` + "```bash" + `
# 安装 swag（首次运行需要）
go install github.com/swaggo/swag/cmd/swag@latest

# 方式 1：使用 Makefile（推荐，自动生成 Swagger 文档）
make run

# 方式 2：直接运行
swag init  # 生成 Swagger 文档
go run main.go

# 方式 3：编译后运行
make build
./bin/{{.ProjectName}}
` + "```" + `

服务将在 http://localhost:8080 启动

### Swagger API 文档

服务启动后，访问以下 URL 查看 API 文档：

- Swagger UI: http://localhost:8080/swagger/index.html
- API 文档 JSON: http://localhost:8080/swagger/doc.json

` + "```bash" + `
# 生成/更新 Swagger 文档
make swagger

# 或直接使用 swag 命令
swag init
` + "```" + `

### 测试

` + "```bash" + `
make test
` + "```" + `

## API 接口

### 健康检查

` + "```bash" + `
GET /health
` + "```" + `

### 用户管理

` + "```bash" + `
# 创建用户
POST /api/v1/users
{
  "username": "test",
  "email": "test@example.com",
  "password": "password123"
}

# 获取用户
GET /api/v1/users/:id

# 用户列表
GET /api/v1/users?page=1&page_size=10

# 更新用户
PUT /api/v1/users/:id
{
  "username": "newname"
}

# 删除用户
DELETE /api/v1/users/:id
` + "```" + `

## 统一响应格式

` + "```json" + `
{
  "code": 0,
  "message": "success",
  "data": {}
}
` + "```" + `

- ` + "`code`" + `: 0 表示成功，其他表示失败
- ` + "`message`" + `: 响应消息
- ` + "`data`" + `: 响应数据

## Docker 部署

### 构建镜像

` + "```bash" + `
make docker-build
` + "```" + `

### 运行容器

` + "```bash" + `
docker run -d \
  -p 8080:8080 \
  -e DATABASE_PASSWORD=your_password \
  --name {{.ProjectName}} \
  {{.ProjectName}}:latest
` + "```" + `

### 使用 docker-compose

创建 ` + "`docker-compose.yml`" + `:

` + "```yaml" + `
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_HOST=mysql
      - DATABASE_PASSWORD=root
    depends_on:
      - mysql

  mysql:
    image: mysql:8.0
    environment:
      - MYSQL_ROOT_PASSWORD=root
      - MYSQL_DATABASE=myapp
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql

volumes:
  mysql-data:
` + "```" + `

运行：

` + "```bash" + `
docker-compose up -d
` + "```" + `

## 开发

### 热重载

安装 air:

` + "```bash" + `
go install github.com/cosmtrek/air@latest
` + "```" + `

运行：

` + "```bash" + `
make dev
` + "```" + `

### 代码格式化

` + "```bash" + `
make fmt
` + "```" + `

## 许可证

MIT
`
