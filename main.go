package main

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/providers/dns/cloudflare"
	"github.com/go-acme/lego/v4/registration"

	ginHelper "TestSingbox/gin"
	"TestSingbox/singboxHelper"
	"TestSingbox/utils/config"
)

// MyUser 实现 lego.User 接口
type MyUser struct {
	Email        string
	Registration *registration.Resource
	key          crypto.PrivateKey
}

func (u *MyUser) GetEmail() string                       { return u.Email }
func (u MyUser) GetRegistration() *registration.Resource { return u.Registration }
func (u *MyUser) GetPrivateKey() crypto.PrivateKey       { return u.key }

func main() {
	// --- 修复点 1: 变量定义必须在使用之前 ---
	// 配置您的域名、邮箱和 Token
	domain := "serv.honphiewon.eu.org"
	email := "honphiewon@gmail.com"
	cfToken := "oeWmsRX2mVDj_u712Eg8RGU5lu3pkebr7a1VNCs6"

	// --- 修复点 2: 移除 main 开头多余且错误的 obtainCertificate 调用 ---
	// 统一在下方的逻辑中调用

	vless := config.NewVlessReality()
	hy2 := config.NewHysteria2()

	// 1. 获取公网 IP
	log.Println("正在获取公网 IP...")
	ip, err := singboxHelper.GetPublicIP()
	if err != nil {
		log.Fatalf("获取公网 IP 失败: %v", err)
	}
	ip = strings.TrimSpace(ip)
	log.Printf("公网 IP: %s", ip)
	vless.ServerIP = ip
	hy2.ServerIP = ip

	// 2. 推导 VLESS PublicKey
	log.Println("正在推导 PublicKey...")
	pubKey, err := singboxHelper.DerivePublicKey(vless.PrivateKey)
	if err != nil {
		log.Fatalf("推导 PublicKey 失败: %v", err)
	}
	vless.PublicKey = pubKey
	log.Printf("PublicKey: %s", pubKey)

	// 3. 申请并配置 Let's Encrypt 证书
	log.Printf("正在检查/申请 %s 的 TLS 证书...", domain)

	// --- 修复点 3: 这里的参数必须和定义匹配，传入 cfToken ---
	err = obtainCertificate(domain, email, cfToken)
	if err != nil {
		log.Fatalf("证书申请失败: %v", err)
	}
	log.Println("TLS 证书准备就绪。")

	// 4. 启动 sing-box
	go func() {
		log.Println("启动 VLESS+Reality...")
		singboxHelper.SbRun(vless)
	}()

	go func() {
		log.Println("启动 Hysteria2...")
		singboxHelper.SbRun(hy2)
	}()

	time.Sleep(2 * time.Second)

	// 5. 启动 Gin Web
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	ginHelper.RegisterRoutes(r, vless, hy2)

	go func() {
		// 注意：这里的 :16558 如果你只有三个特定端口，记得改成你被分配的端口
		log.Printf("Web 服务启动，访问 http://%s:16558 查看节点信息", ip)
		if err := r.Run(":16558"); err != nil {
			log.Fatalf("Web 服务启动失败: %v", err)
		}
	}()

	// 6. 等待退出信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("收到退出信号，正在关闭...")
}

// obtainCertificate 使用 DNS-01 和 Cloudflare API 申请证书
func obtainCertificate(domain, email, cfToken string) error {
	certFile := "./config/cert.pem"
	keyFile := "./config/key.pem"

	// 检查本地证书是否存在
	if _, err := os.Stat(certFile); err == nil {
		if _, err := os.Stat(keyFile); err == nil {
			log.Println("本地已存在证书文件，跳过申请。")
			return nil
		}
	}

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}

	myUser := MyUser{Email: email, key: privateKey}
	legoConfig := lego.NewConfig(&myUser)
	legoConfig.CADirURL = lego.LEDirectoryProduction
	legoConfig.Certificate.KeyType = certcrypto.RSA2048

	client, err := lego.NewClient(legoConfig)
	if err != nil {
		return err
	}

	// 配置 Cloudflare DNS Provider
	cfConfig := cloudflare.NewDefaultConfig()
	cfConfig.AuthToken = cfToken

	provider, err := cloudflare.NewDNSProviderConfig(cfConfig)
	if err != nil {
		return err
	}

	err = client.Challenge.SetDNS01Provider(provider)
	if err != nil {
		return err
	}

	reg, err := client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return err
	}
	myUser.Registration = reg

	request := certificate.ObtainRequest{
		Domains: []string{domain},
		Bundle:  true,
	}
	certificates, err := client.Certificate.Obtain(request)
	if err != nil {
		return err
	}

	err = os.WriteFile(certFile, certificates.Certificate, 0644)
	if err != nil {
		return err
	}
	err = os.WriteFile(keyFile, certificates.PrivateKey, 0600)
	if err != nil {
		return err
	}

	log.Println("成功通过 DNS-01 申请并保存 Let's Encrypt 证书！")
	return nil
}
