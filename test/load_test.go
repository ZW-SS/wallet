package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Config 压测配置
type Config struct {
	URL      string        // 服务地址
	Workers  int           // 并发数
	Duration time.Duration // 持续时间
}

// Result 压测结果
type Result struct {
	Success   int64         // 成功数
	Failed    int64         // 失败数
	TotalTime time.Duration // 总耗时
	Requests  int64         // 总请求数
}

func main() {
	// 压测配置
	config := Config{
		URL:      "http://localhost:8080",
		Workers:  50,
		Duration: 10 * time.Second,
	}

	fmt.Println("=== 钱包服务压测 ===")
	fmt.Printf("并发数: %d\n", config.Workers)
	fmt.Printf("持续时间: %v\n", config.Duration)
	fmt.Printf("服务地址: %s\n\n", config.URL)

	// 检查服务是否运行
	resp, err := http.Get(config.URL + "/health")
	if err != nil || resp.StatusCode != 200 {
		fmt.Println("错误: 服务未启动！")
		fmt.Println("请先运行: go run ./cmd/server")
		return
	}
	resp.Body.Close()
	fmt.Println("服务运行中...")

	// 创建测试钱包
	fmt.Println("\n创建测试钱包...")
	wallet1 := createWallet(config.URL)
	wallet2 := createWallet(config.URL)
	fmt.Printf("钱包1: %s\n", wallet1)
	fmt.Printf("钱包2: %s\n", wallet2)

	// 注意：由于没有充值接口，我们需要通过修改代码或 gRPC 来添加初始余额
	fmt.Println("\n提示: 由于没有充值接口，需要通过 gRPC 或修改代码添加初始余额才能测试转账")

	// 运行并发转账测试
	fmt.Println("\n开始并发转账测试...")
	result := runLoadTest(config, wallet1, wallet2)

	// 输出结果
	fmt.Println("\n========== 压测结果 ==========")
	fmt.Printf("总请求数: %d\n", result.Requests)
	fmt.Printf("成功: %d\n", result.Success)
	fmt.Printf("失败: %d\n", result.Failed)
	if result.TotalTime.Seconds() > 0 {
		fmt.Printf("TPS: %.2f req/s\n", float64(result.Requests)/result.TotalTime.Seconds())
	}
	fmt.Printf("耗时: %v\n", result.TotalTime)

	// 验证最终余额
	fmt.Println("\n========== 最终余额 ==========")
	w1 := getWallet(config.URL, wallet1)
	w2 := getWallet(config.URL, wallet2)
	fmt.Printf("钱包1 (%s): %.2f\n", wallet1, w1.Balance)
	fmt.Printf("钱包2 (%s): %.2f\n", wallet2, w2.Balance)
}

// createWallet 创建钱包
func createWallet(url string) string {
	resp, err := http.Post(url+"/api/v1/wallets", "application/json", bytes.NewBuffer([]byte("{}")))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result["wallet_id"].(string)
}

// Wallet 钱包结构
type Wallet struct {
	WalletID string  `json:"wallet_id"`
	Balance  float64 `json:"balance"`
}

// getWallet 获取钱包信息
func getWallet(url, walletID string) Wallet {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/wallets/%s", url, walletID))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var w Wallet
	json.NewDecoder(resp.Body).Decode(&w)
	return w
}

// runLoadTest 运行负载测试
func runLoadTest(config Config, fromWallet, toWallet string) Result {
	var result Result
	var wg sync.WaitGroup

	start := time.Now()

	// 启动多个并发 worker
	for i := 0; i < config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(config, &result, fromWallet, toWallet)
		}()
	}

	wg.Wait()
	result.TotalTime = time.Since(start)
	result.Requests = result.Success + result.Failed

	return result
}

// worker 并发 worker
func worker(config Config, result *Result, fromWallet, toWallet string) {
	client := &http.Client{Timeout: 5 * time.Second}
	endTime := time.Now().Add(config.Duration)

	url := config.URL + "/api/v1/wallets/transfer"

	for time.Now().Before(endTime) {
		body := fmt.Sprintf(`{"from_wallet_id":"%s","to_wallet_id":"%s","amount":1}`, fromWallet, toWallet)
		resp, err := client.Post(url, "application/json", bytes.NewBufferString(body))

		if err != nil {
			atomic.AddInt64(&result.Failed, 1)
			continue
		}
		resp.Body.Close()

		if resp.StatusCode == 200 {
			atomic.AddInt64(&result.Success, 1)
		} else {
			atomic.AddInt64(&result.Failed, 1)
		}
	}
}
