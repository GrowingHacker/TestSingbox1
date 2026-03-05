package gin

import (
	"fmt"
	htmlTpl "html/template"
	"net/http"
	"reflect"
	textTpl "text/template"

	"TestSingbox/utils/config"

	"github.com/gin-gonic/gin"
)

type LinkData struct {
	Name   string
	Link   string
	QRCode string
}

var _ = reflect.TypeOf(LinkData{})

// func qrBase64(content string) string {
// 	png, err := qrcode.Encode(content, qrcode.Medium, 256)
// 	if err != nil {
// 		return ""
// 	}
// 	return base64.StdEncoding.EncodeToString(png)
// }

func buildVlessLink(c *config.VlessReality) string {
	return fmt.Sprintf(
		"vless://%s@%s:%d?encryption=none&flow=%s&security=reality&sni=%s&fp=chrome&pbk=%s&sid=%s&type=tcp&headerType=none#%s",
		c.UUID,
		c.ServerIP,
		c.Port,
		c.Flow,
		c.HandshakeServer,
		c.PublicKey,
		c.ShortID,
		c.Remark,
	)
}

func buildHysteria2Link(c *config.Hysteria2) string {
	return fmt.Sprintf(
		"hysteria2://%s@%s:%d?security=tls&sni=www.bing.com&alpn=h3&insecure=1#%s",
		c.Password,
		c.ServerIP,
		c.Port,
		c.Remark,
	)
}

const loginTemplate = `<!DOCTYPE html>
<html lang="zh">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Api管理系统</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: #1a2035;
      display: flex;
      justify-content: center;
      align-items: center;
      height: 100vh;
      overflow: hidden;
    }
    .bg {
      position: fixed;
      top: 0; left: 0; right: 0; bottom: 0;
      background: linear-gradient(135deg, #1a2035 0%, #1e3a5f 50%, #1a2035 100%);
      z-index: 0;
    }
    .bg::before {
      content: '';
      position: absolute;
      top: -50%; left: -50%;
      width: 200%; height: 200%;
      background: radial-gradient(ellipse at center, rgba(64,150,255,0.08) 0%, transparent 60%);
    }
    .container {
      position: relative;
      z-index: 1;
      width: 400px;
    }
    .logo-wrap {
      text-align: center;
      margin-bottom: 32px;
    }
    .logo-icon {
      width: 56px;
      height: 56px;
      background: linear-gradient(135deg, #4096ff, #1677ff);
      border-radius: 14px;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      font-size: 28px;
      margin-bottom: 12px;
      box-shadow: 0 8px 24px rgba(64,150,255,0.35);
    }
    .logo-title {
      font-size: 22px;
      font-weight: 600;
      color: #fff;
      letter-spacing: 1px;
    }
    .logo-sub {
      font-size: 12px;
      color: rgba(255,255,255,0.4);
      margin-top: 4px;
      letter-spacing: 2px;
      text-transform: uppercase;
    }
    .card {
      background: rgba(255,255,255,0.05);
      border: 1px solid rgba(255,255,255,0.1);
      backdrop-filter: blur(20px);
      border-radius: 16px;
      padding: 40px;
      box-shadow: 0 20px 60px rgba(0,0,0,0.4);
    }
    .card-title {
      font-size: 16px;
      color: rgba(255,255,255,0.6);
      margin-bottom: 28px;
      text-align: center;
      letter-spacing: 1px;
    }
    .input-wrap {
      position: relative;
      margin-bottom: 16px;
    }
    .input-icon {
      position: absolute;
      left: 14px;
      top: 50%;
      transform: translateY(-50%);
      color: rgba(255,255,255,0.3);
      font-size: 16px;
    }
    input {
      width: 100%;
      padding: 12px 14px 12px 42px;
      background: rgba(255,255,255,0.07);
      border: 1px solid rgba(255,255,255,0.12);
      border-radius: 10px;
      font-size: 14px;
      color: #fff;
      outline: none;
      transition: all 0.2s;
    }
    input::placeholder { color: rgba(255,255,255,0.25); }
    input:focus {
      border-color: #4096ff;
      background: rgba(64,150,255,0.08);
      box-shadow: 0 0 0 3px rgba(64,150,255,0.15);
    }
    button {
      width: 100%;
      padding: 13px;
      background: linear-gradient(135deg, #4096ff, #1677ff);
      color: #fff;
      border: none;
      border-radius: 10px;
      font-size: 15px;
      font-weight: 500;
      cursor: pointer;
      margin-top: 8px;
      transition: all 0.2s;
      letter-spacing: 1px;
      box-shadow: 0 4px 16px rgba(64,150,255,0.35);
    }
    button:hover { transform: translateY(-1px); box-shadow: 0 6px 20px rgba(64,150,255,0.45); }
    button:active { transform: translateY(0); }
    button:disabled { background: rgba(255,255,255,0.15); box-shadow: none; cursor: not-allowed; transform: none; }
    .error {
      color: #ff6b6b;
      font-size: 13px;
      margin-bottom: 16px;
      text-align: center;
      display: none;
      background: rgba(255,77,79,0.1);
      border: 1px solid rgba(255,77,79,0.2);
      border-radius: 8px;
      padding: 8px;
    }
    .footer {
      text-align: center;
      margin-top: 24px;
      font-size: 12px;
      color: rgba(255,255,255,0.2);
    }
  </style>
</head>
<body>
  <div class="bg"></div>
  <div class="container">
    <div class="logo-wrap">
      <div class="logo-icon">⚙️</div>
      <div class="logo-title">Api管理系统</div>
      <div class="logo-sub">System Management Console</div>
    </div>
    <div class="card">
      <div class="card-title">请输入您的账号信息</div>
      <p class="error" id="error">账号或密码错误，请重试</p>
      <div class="input-wrap">
        <span class="input-icon">👤</span>
        <input type="text" id="username" placeholder="请输入账号" autocomplete="username" />
      </div>
      <div class="input-wrap">
        <span class="input-icon">🔒</span>
        <input type="password" id="password" placeholder="请输入密码" autocomplete="current-password" />
      </div>
      <button id="btn" onclick="doLogin()">登 录</button>
    </div>
    <div class="footer">© 2025 System Management Platform. All rights reserved.</div>
  </div>
  <script>
    async function doLogin() {
      const btn = document.getElementById('btn');
      btn.disabled = true;
      btn.innerText = '验证中...';
      const username = document.getElementById('username').value;
      const password = document.getElementById('password').value;
      try {
        const res = await fetch('/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username, password })
        });
        const data = await res.json();
        if (!data.success) {
          document.getElementById('error').style.display = 'block';
        } else {
          localStorage.setItem('token', data.token);
          window.location.href = '/index';
        }
      } catch(e) {
        document.getElementById('error').style.display = 'block';
      } finally {
        btn.disabled = false;
        btn.innerText = '登 录';
      }
    }

    document.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') doLogin();
    });
  </script>
</body>
</html>`

var htmlTemplate = `<!DOCTYPE html>
<html lang="zh">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>节点信息</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; background: #f5f5f5; padding: 24px; }
    h1 { font-size: 20px; color: #333; margin-bottom: 24px; }
    .card { background: #fff; border-radius: 12px; padding: 20px; margin-bottom: 20px; box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
    .card h2 { font-size: 16px; color: #555; margin-bottom: 16px; border-bottom: 1px solid #eee; padding-bottom: 10px; }
    .link-box { background: #f8f8f8; border-radius: 8px; padding: 12px; font-family: monospace; font-size: 12px; word-break: break-all; color: #333; cursor: pointer; transition: background 0.2s; }
    .link-box:hover { background: #e8f4ff; }
    .copy-hint { font-size: 11px; color: #aaa; margin-top: 6px; }
    .qr-wrap { margin-top: 16px; text-align: center; }
    .qr-wrap canvas { border: 1px solid #eee; border-radius: 8px; }
    .copied { color: #52c41a; font-size: 12px; margin-top: 6px; display: none; }
  </style>
</head>
<body>
  <h1>🚀 节点信息</h1>
  {{range .}}
  <div class="card">
    <h2>{{.Name}}</h2>
    <div class="link-box" data-link="{{.Link}}" onclick="copyLink(this)">{{.Link}}</div>
    <p class="copy-hint">点击复制链接</p>
    <p class="copied">✓ 已复制</p>
    {{if .QRCode}}
    <div class="qr-wrap">
      <canvas class="qr-canvas" data-link="{{.Link}}"></canvas>
    </div>
    {{end}}
  </div>
  {{end}}
` + `<script src="https://cdn.jsdelivr.net/npm/qrcode/build/qrcode.min.js"></script>` + `
  <script>
    function copyLink(el) {
      var link = el.getAttribute('data-link');
      navigator.clipboard.writeText(link).then(function() {
        var hint = el.nextElementSibling;
        var copied = hint.nextElementSibling;
        copied.style.display = 'block';
        setTimeout(function() { copied.style.display = 'none'; }, 2000);
      });
    }

    document.querySelectorAll('.qr-canvas').forEach(function(canvas) {
      QRCode.toCanvas(canvas, canvas.getAttribute('data-link'), { width: 200 }, function(err) {
        if (err) console.error(err);
      });
    });
  </script>
</body>
</html>`

func RegisterRoutes(r *gin.Engine, vless *config.VlessReality, hy2 *config.Hysteria2) {
	r.GET("/", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusFound, "/login")
	})

	r.GET("/index", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusFound, "/login")
	})

	r.GET("/login", func(ctx *gin.Context) {
		t, _ := htmlTpl.New("login").Parse(loginTemplate)
		ctx.Header("Content-Type", "text/html; charset=utf-8")
		t.Execute(ctx.Writer, nil)
	})

	r.POST("/login", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"success": false, "message": "账号或密码错误"})
	})

	r.GET("/getMyLinks", func(ctx *gin.Context) {
		var links []LinkData

		if vless != nil {
			link := buildVlessLink(vless)
			links = append(links, LinkData{
				Name:   "VLESS + Reality",
				Link:   link,
				QRCode: "1",
			})
		}

		if hy2 != nil {
			link := buildHysteria2Link(hy2)
			links = append(links, LinkData{
				Name:   "Hysteria2",
				Link:   link,
				QRCode: "1",
			})
		}

		if len(links) == 0 {
			ctx.String(http.StatusOK, "暂无节点配置")
			return
		}

		t, err := textTpl.New("links").Parse(htmlTemplate)
		if err != nil {
			fmt.Println("模板解析错误:", err)
			ctx.String(http.StatusInternalServerError, "模板解析失败")
			return
		}

		ctx.Header("Content-Type", "text/html; charset=utf-8")
		if err = t.Execute(ctx.Writer, links); err != nil {
			fmt.Println("模板执行错误:", err)
		}
	})
}
