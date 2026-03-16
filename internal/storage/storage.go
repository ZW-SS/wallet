package storage

import (
	"errors"
	"sync"
)

// 错误定义
var (
	ErrWalletNotFound    = errors.New("钱包不存在")
	ErrInsufficientFunds = errors.New("余额不足")
	ErrInvalidAmount     = errors.New("金额无效")
	ErrSameWallet        = errors.New("不能向自己转账")
)

// Wallet 钱包结构体
type Wallet struct {
	ID      string  `json:"id"`      // 钱包ID
	Balance float64 `json:"balance"` // 余额
}

// Store 存储接口
type Store interface {
	CreateWallet(id string) (*Wallet, error)            // 创建钱包
	GetWallet(id string) (*Wallet, error)               // 获取钱包
	Transfer(fromID, toID string, amount float64) error // 转账
}

// InMemoryStore 内存存储实现
type InMemoryStore struct {
	mu      sync.RWMutex       // 读写锁，保证线程安全
	wallets map[string]*Wallet // 钱包存储 map
}

// NewInMemoryStore 创建新的内存存储
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		wallets: make(map[string]*Wallet),
	}
}

// CreateWallet 创建钱包
func (s *InMemoryStore) CreateWallet(id string) (*Wallet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查钱包是否已存在
	if _, exists := s.wallets[id]; exists {
		return nil, errors.New("钱包已存在")
	}

	// 创建新钱包，初始余额为 0
	wallet := &Wallet{
		ID:      id,
		Balance: 0,
	}
	s.wallets[id] = wallet
	return wallet, nil
}

// GetWallet 获取钱包
func (s *InMemoryStore) GetWallet(id string) (*Wallet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	wallet, exists := s.wallets[id]
	if !exists {
		return nil, ErrWalletNotFound
	}
	return wallet, nil
}

// Transfer 转账操作
// 使用锁保证并发安全，确保转账操作的原子性
func (s *InMemoryStore) Transfer(fromID, toID string, amount float64) error {
	// 验证金额
	if amount <= 0 {
		return ErrInvalidAmount
	}
	// 不能给自己转账
	if fromID == toID {
		return ErrSameWallet
	}

	// 加锁，保证线程安全
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查源钱包是否存在
	fromWallet, exists := s.wallets[fromID]
	if !exists {
		return ErrWalletNotFound
	}

	// 检查目标钱包是否存在
	toWallet, exists := s.wallets[toID]
	if !exists {
		return ErrWalletNotFound
	}

	// 检查余额是否充足
	if fromWallet.Balance < amount {
		return ErrInsufficientFunds
	}

	// 执行转账（原子操作）
	fromWallet.Balance -= amount
	toWallet.Balance += amount

	return nil
}
