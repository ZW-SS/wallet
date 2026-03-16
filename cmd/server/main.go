package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	pb "wallet/internal/grpc"
	"wallet/internal/service"
	"wallet/internal/storage"
)

func main() {
	// 初始化存储
	store := storage.NewInMemoryStore()
	// 创建钱包服务
	walletService := service.NewWalletService(store)

	// 创建 HTTP 服务器
	router := gin.Default()
	setupRoutes(router, walletService)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// 创建 gRPC 服务器
	grpcServer := grpc.NewServer()
	// 注册 gRPC 服务
	pb.RegisterWalletServiceServer(grpcServer, walletService)

	// 监听 gRPC 端口
	grpcListener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("监听 gRPC 端口失败: %v", err)
	}

	// 启动服务器
	go func() {
		log.Printf("REST API 服务启动在 :8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务器启动失败: %v", err)
		}
	}()

	go func() {
		log.Printf("gRPC 服务启动在 :9090")
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("gRPC 服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP 服务器强制关闭: %v", err)
	}

	grpcServer.GracefulStop()

	log.Println("服务器已退出")
}

// 设置路由
func setupRoutes(router *gin.Engine, svc *service.WalletService) {
	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API 路由组
	api := router.Group("/api/v1")
	{
		wallets := api.Group("/wallets")
		{
			// 创建钱包
			wallets.POST("", svc.HandleCreateWallet)
			// 查询钱包
			wallets.GET("/:id", svc.HandleGetWallet)
		}
		// 转账
		api.POST("/wallets/transfer", svc.HandleTransfer)
	}
}
