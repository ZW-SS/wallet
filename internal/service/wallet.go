package service

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "wallet/internal/grpc"
	"wallet/internal/storage"
)

// WalletService 钱包服务
// 同时实现 REST API Handler 和 gRPC Server
type WalletService struct {
	store storage.Store
	pb.UnimplementedWalletServiceServer
}

// NewWalletService 创建钱包服务
func NewWalletService(store storage.Store) *WalletService {
	return &WalletService{store: store}
}

// ========== REST API 请求/响应结构体 ==========

// CreateWalletResponse 创建钱包响应
type CreateWalletResponse struct {
	WalletID string  `json:"wallet_id"` // 钱包ID
	Balance  float64 `json:"balance"`   // 余额
}

// GetWalletResponse 获取钱包响应
type GetWalletResponse struct {
	WalletID string  `json:"wallet_id"` // 钱包ID
	Balance  float64 `json:"balance"`   // 余额
}

// TransferRequest 转账请求
type TransferRequest struct {
	FromWalletID string  `json:"from_wallet_id"` // 转出钱包ID
	ToWalletID   string  `json:"to_wallet_id"`   // 转入钱包ID
	Amount       float64 `json:"amount"`         // 转账金额
}

// TransferResponse 转账响应
type TransferResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 消息
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error string `json:"error"` // 错误信息
}

// ========== REST API Handler ==========

// HandleCreateWallet 处理创建钱包请求
func (s *WalletService) HandleCreateWallet(c *gin.Context) {
	// 生成唯一的 UUID 作为钱包ID
	walletID := uuid.New().String()

	// 调用存储层创建钱包
	wallet, err := s.store.CreateWallet(walletID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusCreated, CreateWalletResponse{
		WalletID: wallet.ID,
		Balance:  wallet.Balance,
	})
}

// HandleGetWallet 处理获取钱包请求
func (s *WalletService) HandleGetWallet(c *gin.Context) {
	// 从 URL 参数获取钱包ID
	walletID := c.Param("id")

	// 调用存储层获取钱包
	wallet, err := s.store.GetWallet(walletID)
	if err != nil {
		if errors.Is(err, storage.ErrWalletNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "钱包不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	// 返回钱包信息
	c.JSON(http.StatusOK, GetWalletResponse{
		WalletID: wallet.ID,
		Balance:  wallet.Balance,
	})
}

// HandleTransfer 处理转账请求
func (s *WalletService) HandleTransfer(c *gin.Context) {
	// 解析请求体
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	// 参数验证
	if req.FromWalletID == "" || req.ToWalletID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "转出钱包ID和转入钱包ID不能为空"})
		return
	}
	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "转账金额必须大于0"})
		return
	}

	// 调用存储层执行转账
	err := s.store.Transfer(req.FromWalletID, req.ToWalletID, req.Amount)
	if err != nil {
		// 根据错误类型设置合适的 HTTP 状态码
		statusCode := http.StatusInternalServerError

		switch {
		case errors.Is(err, storage.ErrWalletNotFound):
			statusCode = http.StatusNotFound
		case errors.Is(err, storage.ErrInsufficientFunds):
			statusCode = http.StatusBadRequest
		case errors.Is(err, storage.ErrInvalidAmount):
			statusCode = http.StatusBadRequest
		case errors.Is(err, storage.ErrSameWallet):
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, ErrorResponse{Error: err.Error()})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, TransferResponse{
		Success: true,
		Message: "转账成功",
	})
}

// ========== gRPC 服务实现 ==========

// CreateWallet gRPC 创建钱包
func (s *WalletService) CreateWallet(ctx context.Context, req *pb.CreateWalletRequest) (*pb.CreateWalletResponse, error) {
	// 生成 UUID
	walletID := uuid.New().String()

	// 创建钱包
	wallet, err := s.store.CreateWallet(walletID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.CreateWalletResponse{
		WalletId: wallet.ID,
		Balance:  wallet.Balance,
	}, nil
}

// GetWallet gRPC 获取钱包
func (s *WalletService) GetWallet(ctx context.Context, req *pb.GetWalletRequest) (*pb.GetWalletResponse, error) {
	// 获取钱包
	wallet, err := s.store.GetWallet(req.WalletId)
	if err != nil {
		if errors.Is(err, storage.ErrWalletNotFound) {
			return nil, status.Error(codes.NotFound, "钱包不存在")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.GetWalletResponse{
		WalletId: wallet.ID,
		Balance:  wallet.Balance,
	}, nil
}

// Transfer gRPC 转账
func (s *WalletService) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferResponse, error) {
	// 参数验证
	if req.FromWalletId == "" || req.ToWalletId == "" {
		return nil, status.Error(codes.InvalidArgument, "钱包ID不能为空")
	}
	if req.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "金额必须大于0")
	}

	// 执行转账
	err := s.store.Transfer(req.FromWalletId, req.ToWalletId, req.Amount)
	if err != nil {
		// 根据错误类型返回对应的 gRPC 状态码
		var statusCode codes.Code
		switch {
		case errors.Is(err, storage.ErrWalletNotFound):
			statusCode = codes.NotFound
		case errors.Is(err, storage.ErrInsufficientFunds):
			statusCode = codes.FailedPrecondition
		case errors.Is(err, storage.ErrInvalidAmount):
			statusCode = codes.InvalidArgument
		case errors.Is(err, storage.ErrSameWallet):
			statusCode = codes.InvalidArgument
		default:
			statusCode = codes.Internal
		}
		return nil, status.Error(statusCode, err.Error())
	}

	return &pb.TransferResponse{
		Success: true,
		Message: "转账成功",
	}, nil
}
