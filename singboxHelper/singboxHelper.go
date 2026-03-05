// Package singboxHelper 为 sing-box v1.12.22 提供封装
package singboxHelper

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	sbJson "github.com/sagernet/sing/common/json" // ✅ 使用 sing 自己的扩展 JSON 库
)

// =============================
// Helper
// =============================

type Helper struct {
	config  *option.Options
	service *box.Box
	cancel  context.CancelFunc
	mu      sync.Mutex
	running bool
}

func NewFromJSON(jsonStr string) (*Helper, error) {
	var options option.Options

	// ✅ 先创建带 registry 的 context，再用它来解析 JSON
	ctx := include.Context(context.Background())
	if err := sbJson.UnmarshalContext(ctx, []byte(jsonStr), &options); err != nil {
		return nil, fmt.Errorf("解析配置 JSON 失败: %w", err)
	}

	// debug：确认无误后可删除
	debug, _ := json.MarshalIndent(options, "", "  ")
	log.Printf("解析后的 options:\n%s", string(debug))

	return &Helper{config: &options}, nil
}

func NewFromFile(path string) (*Helper, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	return NewFromJSON(string(data))
}

func (h *Helper) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.running {
		return fmt.Errorf("服务已经在运行")
	}

	baseCtx, cancel := context.WithCancel(context.Background())

	success := false
	defer func() {
		if !success {
			cancel()
		}
	}()

	// 使用 include.Context() 将所有内置协议的 registry 注入到 context 中
	ctx := include.Context(baseCtx)

	service, err := box.New(box.Options{
		Context: ctx,
		Options: *h.config,
	})
	if err != nil {
		return fmt.Errorf("创建服务失败: %w", err)
	}

	if err = service.Start(); err != nil {
		return fmt.Errorf("启动服务失败: %w", err)
	}

	h.service = service
	h.cancel = cancel
	h.running = true
	success = true
	return nil
}

func (h *Helper) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.running || h.service == nil {
		return fmt.Errorf("服务未运行")
	}

	if err := h.service.Close(); err != nil {
		return fmt.Errorf("停止服务失败: %w", err)
	}

	if h.cancel != nil {
		h.cancel()
	}

	h.running = false
	h.service = nil
	return nil
}

func (h *Helper) IsRunning() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.running
}

// =============================
// 工具函数
// =============================

// DerivePublicKey 从 base64url 编码的 X25519 私钥推导公钥
func DerivePublicKey(privateKeyB64 string) (string, error) {
	privBytes, err := base64.RawURLEncoding.DecodeString(privateKeyB64)
	if err != nil {
		return "", fmt.Errorf("私钥 base64 解码失败: %w", err)
	}

	curve := ecdh.X25519()
	privKey, err := curve.NewPrivateKey(privBytes)
	if err != nil {
		return "", fmt.Errorf("私钥解析失败: %w", err)
	}

	pubBytes := privKey.PublicKey().Bytes()
	return base64.RawURLEncoding.EncodeToString(pubBytes), nil
}

// GetPublicIP 获取本机公网 IP
func GetPublicIP() (string, error) {
	apis := []string{
		"https://api.ipify.org",
		"https://ip.sb",
		"https://ifconfig.me",
	}

	for _, api := range apis {
		ip, err := fetchIP(api)
		if err == nil && ip != "" {
			return ip, nil
		}
	}

	return "", fmt.Errorf("无法获取公网 IP，所有接口均失败")
}

// fetchIP 向单个 API 发起请求并返回 IP 字符串
func fetchIP(api string) (string, error) {
	resp, err := http.Get(api)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
