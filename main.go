package main

import (
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"github.com/ledemo/nps/server"
	"github.com/ledemo/nps/web"
)

func main() {
	controlAddr := flag.String("control", ":8024", "控制端口（npc 连接此端口注册）")
	tunnelAddr  := flag.String("tunnel", ":8025", "隧道数据端口（npc 建立数据隧道用）")
	webAddr     := flag.String("web", ":8080", "Web 管理界面端口")
	rulesFile   := flag.String("rules", "rules.json", "映射规则存储文件")
	smsURL      := flag.String("sms-url", "YOUR_SMS_API_URL", "短信 API 地址")
	smsToken    := flag.String("sms-token", "YOUR_SMS_TOKEN", "短信 API Token")
	logFile     := flag.String("log", "", "日志文件路径，不指定则只输出到终端")
	flag.Parse()

	// 初始化日志输出
	if *logFile != "" {
		f, err := os.OpenFile(*logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("打开日志文件失败: %v", err)
		}
		defer f.Close()
		log.SetOutput(io.MultiWriter(os.Stdout, f))
		log.Printf("[LOG] 同时写入文件: %s", *logFile)
	}

	// 初始化各组件
	manager := server.NewManager()

	store, err := server.NewStore(*rulesFile)
	if err != nil {
		log.Fatalf("加载规则文件失败: %v", err)
	}

	proxy := server.NewProxyServer(manager)
	tunnel := server.NewTunnelServer(manager)

	// 启动已保存的规则监听
	for _, rule := range store.ListRules() {
		if err := proxy.StartRule(rule); err != nil {
			log.Printf("[BOOT] 规则 [%s] 启动失败: %v", rule.ID, err)
		}
	}

	// 启动控制服务器
	go func() {
		if err := manager.ListenControl(*controlAddr); err != nil {
			log.Fatalf("控制端口启动失败: %v", err)
		}
	}()

	// 启动隧道数据服务器
	go func() {
		if err := tunnel.Listen(*tunnelAddr); err != nil {
			log.Fatalf("隧道端口启动失败: %v", err)
		}
	}()

	// 启动 Web 管理界面
	handler := web.NewHandler(manager, store, proxy, web.SMSConfig{
		APIURL: *smsURL,
		Token:  *smsToken,
	})
	log.Printf("[Web] 管理界面: http://localhost%s", *webAddr)
	if err := http.ListenAndServe(*webAddr, handler); err != nil {
		log.Fatalf("Web 服务器启动失败: %v", err)
	}
}
