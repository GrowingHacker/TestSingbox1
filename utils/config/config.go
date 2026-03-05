package config

// =============================
// VLESS + REALITY (sing-box)
// =============================

type VlessReality struct {
	Listen   string
	Port     int
	Remark   string
	ServerIP string

	UUID string
	Flow string

	PrivateKey string
	PublicKey  string
	ShortID    string

	HandshakeServer string
	HandshakePort   int
}

func NewVlessReality() *VlessReality {
	return &VlessReality{
		Listen:   "::",
		Port:     37104,
		Remark:   "vless-reality",
		ServerIP: "",

		UUID: "89e13b49-e7e8-4c9f-9040-29ba29a6e95e",
		Flow: "xtls-rprx-vision",

		PrivateKey: "mbIi-ODCQ3xqGnsa5CwgOsZcbObumFgrIKMUyoQg_Bk",
		PublicKey:  "", // 启动时自动推导
		ShortID:    "a542d792",

		HandshakeServer: "www.bing.com",
		HandshakePort:   443,
	}
}

// =============================
// Hysteria2 (sing-box)
// =============================

type Hysteria2 struct {
	Listen   string
	Port     int
	Remark   string
	ServerIP string

	Password              string
	IgnoreClientBandwidth bool
	Masquerade            string

	CertificatePath string
	KeyPath         string
}

func NewHysteria2() *Hysteria2 {
	return &Hysteria2{
		Listen:   "::",
		Port:     27638,
		Remark:   "hysteria2",
		ServerIP: "",

		Password:              "S-g0oP36DShii1uPOnZDSEhp_wQghX6h68PgMivOmD4",
		IgnoreClientBandwidth: false,
		Masquerade:            "https://www.bing.com",

		CertificatePath: "./config/cert.pem",
		KeyPath:         "./config/key.pem",
	}
}
