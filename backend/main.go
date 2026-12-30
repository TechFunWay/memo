package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"memo/config"
	"memo/database"
	"memo/fnos"
	"memo/handlers"
	"memo/logger"
	"memo/middleware"
	"memo/services"
)

// 命令行参数
var (
	port          = flag.String("port", "8905", "服务端口")
	host          = flag.String("host", "", "监听地址：留空=仅本机回环+局域网 IPv4（不监听 IPv6 全地址）；0.0.0.0=全部地址（含 IPv6，公网可达）；127.0.0.1=仅本机（环境变量 HOST）")
	dataDir       = flag.String("data-dir", "./data", "数据目录路径")
	webDir        = flag.String("web-dir", "./static", "静态资源目录")
	resetAdmin    = flag.Bool("reset-admin", false, "重置管理员密码（需配合 -admin-pass 或 ADMIN_PASS 环境变量）")
	adminPass     = flag.String("admin-pass", "", "新密码（与 -reset-admin 配合使用）")
	fnOSApp       = flag.Bool("fnos-app", false, "以飞牛 fnOS 统一网关应用模式运行")
	gatewaySocket = flag.String("gateway-socket", "", "飞牛统一网关 Unix Socket 路径")
	gatewayPrefix = flag.String("gateway-prefix", "/app/techfunway-memo", "飞牛统一网关路径前缀")
	gatewayWebDir = flag.String("gateway-web-dir", "", "飞牛网关前缀版前端目录（默认与 web-dir 相同）")
)

// webDirCandidates 是「调用方没显式指定 -web-dir」时按顺序探测的前端目录。
//
// 发行压缩包把前端放在 www/ 里（不是默认的 ./static），不探测的话解包后直接运行
// 浏览器打开只有 404 —— 用户看不出是前端目录没找对（2026-12-02 实测反馈）。
var webDirCandidates = []string{"./static", "./www", "./ui", "./static/dist", "./"}

// resolveWebDir 在候选目录里找第一个含 index.html 的；都找不到时原样返回。
func resolveWebDir(preferred string) string {
	for _, dir := range webDirCandidates {
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			return dir
		}
	}
	return preferred
}

func main() {
	flag.Parse()
	if v := os.Getenv("HOST"); v != "" {
		*host = v
	}

	// 只有调用方没显式指定 -web-dir 时才自动探测：显式指定的一律照用。
	webDirExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "web-dir" {
			webDirExplicit = true
		}
	})
	if v := os.Getenv("WEB_DIR"); v != "" {
		*webDir = v
		webDirExplicit = true
	}
	if !webDirExplicit {
		*webDir = resolveWebDir(*webDir)
	}

	// 初始化日志
	if err := logger.InitLogger(*dataDir); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	sugarLogger := logger.GetSugarLogger()
	sugarLogger.Infof("🚀 备忘录 %s", config.AppVersion)
	sugarLogger.Infof("📁 Data directory: %s", *dataDir)
	sugarLogger.Infof("🌐 Web directory: %s", *webDir)

	// 初始化配置
	config.InitConfig(*dataDir)

	// 初始化数据库
	dbPath := filepath.Join(*dataDir, "db", "database.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		database.FreshDB = true
		sugarLogger.Warnf("⚠️  数据库文件不存在，将创建全新数据库：%s（若非首次安装，请检查数据目录是否挂载）", dbPath)
	}
	if err := database.InitDB(dbPath); err != nil {
		sugarLogger.Fatalf("❌ Failed to initialize database: %v", err)
	}
	sugarLogger.Infof("📄 Database path: %s", dbPath)

	// 初始化数据库表
	if err := database.InitTables(); err != nil {
		sugarLogger.Fatalf("❌ Failed to initialize tables: %v", err)
	}

	// 执行数据库升级
	sugarLogger.Info("🔄 Checking database upgrades...")
	upgradeSvc := services.NewUpgradeService(database.DB, config.AppVersion, *dataDir)
	if err := upgradeSvc.RunUpgrades(); err != nil {
		sugarLogger.Errorf("❌ Database upgrade failed: %v", err)
	}

	// 评估数据状态：识别"数据库被换成空库"的异常场景，供前端告警
	authSvc := &services.AuthService{}
	database.DetectDataState(authSvc.HasUsers())

	// 命令行重置管理员密码
	if *resetAdmin {
		pass := *adminPass
		if pass == "" {
			pass = os.Getenv("ADMIN_PASS")
		}
		if pass == "" {
			log.Fatal("❌ 请通过 -admin-pass 参数或 ADMIN_PASS 环境变量指定新密码")
		}
		authService := &services.AuthService{}
		// 前端密码已做 MD5 传输，但命令行输入的是明文，需要做一次 MD5
		hashedPass := services.MD5Hash(pass)
		if err := authService.AdminResetPassword(hashedPass); err != nil {
			log.Fatalf("❌ 重置管理员密码失败: %v", err)
		}
		sugarLogger.Info("✅ 管理员密码重置成功")
		os.Exit(0)
	}

	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)
	fnOSConfig := fnos.Config{Enabled: *fnOSApp, Socket: *gatewaySocket, Prefix: *gatewayPrefix}
	// 部署形态标识：仅用于匿名统计的平台分布
	handlers.StatsDeviceType = handlers.DetectDeviceType(fnOSConfig.Enabled)
	if *gatewayWebDir == "" {
		*gatewayWebDir = *webDir
	}
	directCfg := fnOSConfig
	directCfg.Enabled = false
	directCfg.Prefix = ""
	directRouter := NewRouter(directCfg, *webDir, database.DB)
	var gatewayRouter *gin.Engine
	if fnOSConfig.Enabled {
		gatewayCfg := fnOSConfig
		gatewayRouter = NewRouter(gatewayCfg, *gatewayWebDir, database.DB)
	}

	// 启动服务器
	sugarLogger.Infof("🌐 Server starting on port %s", *port)
	sugarLogger.Infof("📌 API endpoint: http://localhost:%s/api", *port)

	listeners, err := fnos.ListenHost(*host, *port, fnOSConfig)
	if err != nil {
		sugarLogger.Fatalf("❌ Server failed to listen: %v", err)
	}
	for _, listener := range listeners {
		defer listener.Close()
	}
	if fnOSConfig.Enabled {
		defer os.Remove(fnOSConfig.Socket)
	}

	servers := make([]*http.Server, 0, len(listeners))
	for _, listener := range listeners {
		var handler http.Handler = directRouter
		if listener.TrustedGateway {
			handler = gatewayRouter
		} else {
			handler = stripGatewayHeaders(directRouter)
		}
		server := fnos.NewHTTPServer(handler, listener.TrustedGateway)
		servers = append(servers, server)
		go func(server *http.Server, listener fnos.Listener) {
			if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
				sugarLogger.Errorf("Server error: %v", err)
			}
		}(server, listener)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, server := range servers {
		if err := server.Shutdown(ctx); err != nil {
			sugarLogger.Errorf("Server forced to shutdown: %v", err)
		}
	}
}

// NewRouter 为直连端口或飞牛网关构建独立路由，两个入口的 API 路径互不重叠。
func NewRouter(fnOSConfig fnos.Config, webDir string, db *sql.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"}, AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Accept", "Authorization", "X-App-Token"},
		ExposeHeaders: []string{"Content-Length"}, AllowCredentials: true,
	}))
	appGroup := r.Group("")
	if fnOSConfig.Enabled {
		appGroup = r.Group(strings.TrimSuffix(fnOSConfig.Prefix, "/"))
	}
	appGroup.Static("/uploads", config.UploadDir)
	api := appGroup.Group("/api")
	api.GET("/version", handlers.GetVersion)
	api.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"status": "ok"}}) })
	auth := api.Group("/auth")
	auth.POST("/register", handlers.Register)
	auth.POST("/login", handlers.Login)
	auth.GET("/check", handlers.CheckAuth)
	auth.GET("/has-users", handlers.CheckHasUsers)
	auth.GET("/security-question", handlers.GetSecurityQuestion)
	auth.POST("/verify-security", handlers.VerifySecurityAnswer)
	if fnOSConfig.Enabled {
		fnos.RegisterRoutes(auth.Group("/fnos"), db)
	}
	api.GET("/config/public", handlers.GetPublicConfig)
	api.GET("/config/system", handlers.GetSystemConfig)
	authorized := api.Group("")
	authorized.Use(middleware.AuthMiddleware())
	authorized.POST("/donate/support", handlers.DonateSupport)
	authorized.GET("/auth/me", handlers.GetCurrentUser)
	authorized.PUT("/auth/password", handlers.ChangePassword)
	authorized.PUT("/auth/profile", handlers.UpdateProfile)
	authorized.PUT("/auth/security-question", handlers.SetSecurityQuestion)
	authorized.GET("/auth/security-question/check", handlers.CheckSecurityQuestion)
	memos := authorized.Group("/memos")
	memos.GET("", handlers.GetMemos)
	memos.POST("", handlers.CreateMemo)
	memos.GET("/:id", handlers.GetMemo)
	memos.PUT("/:id", handlers.UpdateMemo)
	memos.DELETE("/:id", handlers.DeleteMemo)
	folders := authorized.Group("/folders")
	folders.GET("", handlers.GetFolders)
	folders.POST("", handlers.CreateFolder)
	folders.PUT("/:id", handlers.UpdateFolder)
	folders.DELETE("/:id", handlers.DeleteFolder)
	authorized.POST("/upload/image", handlers.UploadImage)
	users := authorized.Group("/users", middleware.AdminMiddleware())
	users.GET("", handlers.GetAllUsers)
	users.POST("", handlers.CreateUser)
	users.PUT("/:id", handlers.UpdateUser)
	users.POST("/:id/toggle", handlers.ToggleUserStatus)
	users.POST("/:id/reset-password", handlers.AdminResetUserPassword)
	users.DELETE("/:id", handlers.DeleteUser)
	configs := authorized.Group("/configs", middleware.AdminMiddleware())
	configs.GET("", handlers.GetConfigs)
	configs.POST("", handlers.UpdateConfig)
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		prefix := strings.TrimSuffix(fnOSConfig.Prefix, "/")
		if path == "/api" || strings.HasPrefix(path, "/api/") || (!fnOSConfig.Enabled && (path == "/app" || strings.HasPrefix(path, "/app/") || path == "/fnos-entry.html")) {
			c.Status(http.StatusNotFound)
			return
		}
		if fnOSConfig.Enabled {
			if path != prefix && !strings.HasPrefix(path, prefix+"/") {
				c.Status(http.StatusNotFound)
				return
			}
			path = strings.TrimPrefix(path, prefix)
			if path == "/api" || strings.HasPrefix(path, "/api/") {
				c.Status(http.StatusNotFound)
				return
			}
		}
		if path == "/manifest.webmanifest" {
			c.Header("Content-Type", "application/manifest+json")
		}
		staticPath := filepath.Join(webDir, strings.TrimPrefix(path, "/"))
		if info, err := os.Stat(staticPath); err == nil && !info.IsDir() {
			c.File(staticPath)
			return
		}
		c.File(filepath.Join(webDir, "index.html"))
	})
	return r
}

// stripGatewayHeaders 防止直连客户端伪造飞牛网关注入的身份头。
func stripGatewayHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name := range r.Header {
			if strings.HasPrefix(strings.ToLower(name), "x-trim-") {
				r.Header.Del(name)
			}
		}
		next.ServeHTTP(w, r)
	})
}
