package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"gocode/internal/controller"
	"gocode/internal/middleware"
	"gocode/internal/model"
	"gocode/pkg/config"
	"gocode/pkg/database"
	"gocode/pkg/logger"
	"gocode/pkg/response"
)

func main() {
	// 1. 加载配置文件
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 2. 初始化日志
	if err := logger.InitLogger(&cfg.Log); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	logger.GetLogger().Info("日志初始化成功")

	// 3. 初始化数据库
	if err := database.InitDatabase(&cfg.Database); err != nil {
		logger.GetLogger().Fatalf("初始化数据库失败: %v", err)
	}
	logger.GetLogger().Info("数据库连接成功")

	// 4. 执行数据库迁移
	if err := database.AutoMigrate(&model.User{}, &model.Product{}); err != nil {
		logger.GetLogger().Fatalf("数据库迁移失败: %v", err)
	}
	logger.GetLogger().Info("数据库迁移完成")

	// 5. 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 6. 初始化路由
	router := setupRouter()

	// 7. 启动HTTP服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// 8. 优雅关闭
	go func() {
		logger.GetLogger().Infof("服务启动成功，监听端口: %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.GetLogger().Fatalf("服务启动失败: %v", err)
		}
	}()

	// 9. 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.GetLogger().Info("正在关闭服务...")

	// 10. 优雅关闭，最多等待30秒
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.GetLogger().Errorf("服务关闭异常: %v", err)
	}

	// 11. 关闭数据库连接
	if err := database.CloseDB(); err != nil {
		logger.GetLogger().Errorf("关闭数据库连接失败: %v", err)
	}

	logger.GetLogger().Info("服务已关闭")
}

// setupRouter 设置路由
func setupRouter() *gin.Engine {
	router := gin.New()

	// 注册全局中间件
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	// 健康检查接口
	router.GET("/ping", func(c *gin.Context) {
		response.Success(c, gin.H{
			"message": "pong",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{
			"status": "healthy",
			"time":   time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	// API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// 用户路由
		userCtrl := controller.NewUserController()
		users := v1.Group("/users")
		{
			users.POST("", userCtrl.Create)
			users.GET("/:id", userCtrl.GetByID)
			users.GET("", userCtrl.List)
			users.PUT("/:id", userCtrl.Update)
			users.DELETE("/:id", userCtrl.Delete)
		}

		// 产品路由
		productCtrl := controller.NewProductController()
		products := v1.Group("/products")
		{
			products.POST("", productCtrl.Create)
			products.GET("/:id", productCtrl.GetByID)
			products.GET("", productCtrl.List)
			products.PUT("/:id", productCtrl.Update)
			products.DELETE("/:id", productCtrl.Delete)
		}
	}

	return router
}
