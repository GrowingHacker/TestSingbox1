package singboxHelper

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"TestSingbox/utils/config"
)

// =============================
// 配置生成
// =============================

func BuildVlessRealityJSON(c *config.VlessReality) (string, error) {
	if c.Port == 0 {
		return "", fmt.Errorf("Port 不能为 0，请显式设置 TCP 端口")
	}
	if c.UUID == "" {
		return "", fmt.Errorf("UUID 不能为空")
	}
	if c.PrivateKey == "" {
		return "", fmt.Errorf("PrivateKey 不能为空")
	}
	if c.HandshakeServer == "" {
		return "", fmt.Errorf("HandshakeServer 不能为空")
	}

	cfg := map[string]interface{}{
		"log": map[string]interface{}{
			"disabled":  true,
			"level":     "info",
			"timestamp": true,
		},
		"inbounds": []map[string]interface{}{
			{
				"type":        "vless",
				"tag":         c.Remark,
				"listen":      c.Listen,
				"listen_port": c.Port,
				"users": []map[string]interface{}{
					{
						"uuid": c.UUID,
						"flow": c.Flow,
					},
				},
				"tls": map[string]interface{}{
					"enabled":     true,
					"server_name": c.HandshakeServer,
					"reality": map[string]interface{}{
						"enabled": true,
						"handshake": map[string]interface{}{
							"server":      c.HandshakeServer,
							"server_port": c.HandshakePort,
						},
						"private_key": c.PrivateKey,
						"short_id":    []string{c.ShortID},
					},
				},
			},
		},
		"outbounds": []map[string]interface{}{
			{"type": "direct", "tag": "direct"},
		},
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化 VLESS 配置失败: %w", err)
	}
	return string(data), nil
}

func BuildHysteria2JSON(c *config.Hysteria2) (string, error) {
	if c.Port == 0 {
		return "", fmt.Errorf("Port 不能为 0，请显式设置 UDP 端口")
	}
	if c.Password == "" {
		return "", fmt.Errorf("Password 不能为空")
	}
	if c.CertificatePath == "" || c.KeyPath == "" {
		return "", fmt.Errorf("CertificatePath 和 KeyPath 不能为空")
	}

	masquerade := c.Masquerade
	if masquerade == "" {
		masquerade = "https://www.bing.com"
	}

	cfg := map[string]interface{}{
		"log": map[string]interface{}{
			"disabled":  true,
			"level":     "info",
			"timestamp": true,
		},
		"inbounds": []map[string]interface{}{
			{
				"type":                    "hysteria2",
				"tag":                     c.Remark,
				"listen":                  c.Listen,
				"listen_port":             c.Port,
				"masquerade":              masquerade,
				"ignore_client_bandwidth": c.IgnoreClientBandwidth,
				"users": []map[string]interface{}{
					{"password": c.Password},
				},
				"tls": map[string]interface{}{
					"enabled":          true,
					"alpn":             []string{"h3"},
					"certificate_path": c.CertificatePath,
					"key_path":         c.KeyPath,
				},
			},
		},
		"outbounds": []map[string]interface{}{
			{"type": "direct", "tag": "direct"},
		},
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化 Hysteria2 配置失败: %w", err)
	}
	return string(data), nil
}

// =============================
// SbRun
// =============================

func SbRun(cfg interface{}) {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	var configJSON string
	var listenAddr string
	var err error

	switch c := cfg.(type) {
	case *config.VlessReality:
		log.Printf("正在生成 VLESS+REALITY 配置 [%s]...", c.Remark)
		listenAddr = net.JoinHostPort(c.Listen, strconv.Itoa(c.Port))
		configJSON, err = BuildVlessRealityJSON(c)

	case *config.Hysteria2:
		log.Printf("正在生成 Hysteria2 配置 [%s]...", c.Remark)
		listenAddr = net.JoinHostPort(c.Listen, strconv.Itoa(c.Port))
		configJSON, err = BuildHysteria2JSON(c)

	default:
		log.Fatal("不支持的配置类型，请传入 *config.VlessReality 或 *config.Hysteria2")
	}

	if err != nil {
		log.Fatalf("生成配置失败: %v", err)
	}

	log.Printf("生成的配置:\n%s", configJSON)

	helper, err := NewFromJSON(configJSON)
	if err != nil {
		log.Fatalf("创建 helper 失败: %v", err)
	}

	if err := helper.Start(); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}

	log.Printf("服务已成功启动，监听地址: %s", listenAddr)
	log.Println("按 Ctrl+C 停止服务")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("收到停止信号，正在关闭服务...")
	if err := helper.Stop(); err != nil {
		log.Printf("停止服务时出现错误: %v", err)
	} else {
		log.Println("服务已成功停止")
	}

	time.Sleep(100 * time.Millisecond)
}
