package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"vps-manager/handler"
	"vps-manager/models"
	"vps-manager/service"
	"vps-manager/storage"
)

func main() {
	// 确定数据目录 - 使用项目根目录下的data文件夹，方便迁移
	currentDir := "."
	dataDir := filepath.Join(currentDir, "data")

	// 迁移旧数据（如果存在）
	if err := migrateOldData(dataDir); err != nil {
		log.Printf("数据迁移警告: %v (将继续使用新数据目录)", err)
	}

	// 初始化存储
	store, err := storage.NewJSONStore(dataDir)
	if err != nil {
		log.Fatalf("初始化存储失败: %v", err)
	}

	// 创建服务和处理器
	vpsService := service.NewVPSService(store)
	notificationService := service.NewNotificationService(store)
	h := handler.NewHandler(store, vpsService, notificationService)

	// 获取端口配置
	config, err := notificationService.GetNotificationConfig()
	if err != nil {
		log.Printf("获取配置失败: %v，使用默认端口:8080", err)
		config = &models.NotificationConfig{}
		config.Server.Port = ":8080"
	}
	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}

	// 注册API路由
	mux := http.NewServeMux()

	// API 端点
	mux.HandleFunc("/api/vps", h.ListVPS)
	mux.HandleFunc("/api/vps/create", h.CreateVPS)
	mux.HandleFunc("/api/vps/get", h.GetVPS)
	mux.HandleFunc("/api/vps/update", h.UpdateVPS)
	mux.HandleFunc("/api/vps/delete", h.DeleteVPS)
	mux.HandleFunc("/api/reminders", h.CheckReminders)
	mux.HandleFunc("/api/config", h.GetNotificationConfig)
	mux.HandleFunc("/api/config/save", h.SaveNotificationConfig)
	mux.HandleFunc("/api/config/test-telegram", h.TestTelegramNotification)
	mux.HandleFunc("/api/config/test-dingtalk", h.TestDingTalkNotification)

	// 认证相关API
	mux.HandleFunc("/api/auth/login", h.Login)
	mux.HandleFunc("/api/auth/logout", h.Logout)
	mux.HandleFunc("/api/auth/me", h.GetCurrentUser)
	mux.HandleFunc("/api/auth/change-password", h.ChangePassword)

	// 静态文件和HTML页面
	mux.HandleFunc("/", serveIndex(store))

	// 启动服务器
	port := config.Server.Port
	fmt.Printf("VPS管理系统启动在 http://localhost%s\n", port)
	fmt.Printf("数据保存在: %s\n", dataDir)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// migrateOldData 迁移旧数据目录到新的数据目录
func migrateOldData(newDataDir string) error {
	// 获取用户home目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	oldDataDir := filepath.Join(homeDir, ".vps-manager")

	// 检查旧目录是否存在
	if _, err := os.Stat(oldDataDir); os.IsNotExist(err) {
		return nil // 旧目录不存在，无需迁移
	}

	// 检查新目录是否存在，如果不存在则创建
	if _, err := os.Stat(newDataDir); os.IsNotExist(err) {
		if err := os.MkdirAll(newDataDir, 0755); err != nil {
			return fmt.Errorf("创建新数据目录失败: %w", err)
		}
	}

	// 需要迁移的文件列表
	filesToMigrate := []string{
		"vps.json",
		"config.json",
		"users.json",
		"sessions.json",
	}

	// 迁移每个文件
	for _, filename := range filesToMigrate {
		oldPath := filepath.Join(oldDataDir, filename)
		newPath := filepath.Join(newDataDir, filename)

		// 检查旧文件是否存在
		if _, err := os.Stat(oldPath); os.IsNotExist(err) {
			continue // 文件不存在，跳过
		}

		// 检查新文件是否已存在
		if _, err := os.Stat(newPath); err == nil {
			log.Printf("文件 %s 已存在于新目录，跳过迁移", filename)
			continue // 新文件已存在，跳过
		}

		// 复制文件
		data, err := os.ReadFile(oldPath)
		if err != nil {
			log.Printf("读取旧文件 %s 失败: %v", filename, err)
			continue
		}

		if err := os.WriteFile(newPath, data, 0644); err != nil {
			log.Printf("写入新文件 %s 失败: %v", filename, err)
			continue
		}

		log.Printf("已迁移文件: %s", filename)
	}

	log.Printf("数据迁移完成，旧数据目录: %s, 新数据目录: %s", oldDataDir, newDataDir)
	return nil
}

func serveIndex(store storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// 检查用户是否已登录
		isLoggedIn := checkAuth(store, r)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if isLoggedIn {
			fmt.Fprint(w, getHTML())
		} else {
			fmt.Fprint(w, getLoginHTML())
		}
	}
}

// checkAuth 检查用户是否已登录
func checkAuth(store storage.Store, r *http.Request) bool {
	cookie, err := r.Cookie("vps_session")
	if err != nil {
		return false
	}

	session, err := store.GetSession(cookie.Value)
	if err != nil {
		return false
	}

	// 检查会话是否过期
	if session.ExpiresAt.Before(time.Now()) {
		store.DeleteSession(cookie.Value)
		return false
	}

	return true
}

// getLoginHTML 返回登录页面HTML
func getLoginHTML() string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>VPS管理系统 - 登录</title>
    <!-- Bootstrap 5 -->
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.2/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/font/bootstrap-icons.min.css" rel="stylesheet">
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }

        .login-container {
            width: 100%;
            max-width: 400px;
        }

        .login-card {
            background: white;
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.1);
            overflow: hidden;
        }

        .login-header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            text-align: center;
        }

        .login-header h1 {
            font-size: 24px;
            margin-bottom: 5px;
        }

        .login-header p {
            opacity: 0.8;
            font-size: 14px;
        }

        .login-body {
            padding: 30px;
        }

        .alert {
            margin-bottom: 20px;
            display: none;
        }

        .form-group {
            margin-bottom: 20px;
        }

        .form-group label {
            display: block;
            margin-bottom: 8px;
            color: #333;
            font-weight: 500;
        }

        .form-control {
            width: 100%;
            padding: 12px;
            border: 1px solid #e0e0e0;
            border-radius: 4px;
            font-size: 14px;
            transition: border-color 0.3s;
        }

        .form-control:focus {
            outline: none;
            border-color: #667eea;
            box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
        }

        .btn-login {
            width: 100%;
            padding: 12px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 4px;
            font-size: 16px;
            font-weight: 500;
            cursor: pointer;
            transition: opacity 0.3s;
        }

        .btn-login:hover {
            opacity: 0.9;
        }

        .btn-login:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }

        .loading {
            display: none;
            text-align: center;
            color: #999;
            margin-top: 10px;
        }

        .default-credentials {
            margin-top: 20px;
            padding: 15px;
            background: #f8f9fa;
            border-radius: 4px;
            font-size: 13px;
            color: #666;
        }

        .default-credentials strong {
            color: #333;
        }
    </style>
</head>
<body>
    <div class="login-container">
        <div class="login-card">
            <div class="login-header">
                <h1>VPS 管理系统</h1>
                <p>请登录以继续</p>
            </div>

            <div class="login-body">
                <div id="alertBox" class="alert alert-danger"></div>

                <form id="loginForm">
                    <div class="form-group">
                        <label for="username">用户名</label>
                        <input type="text" id="username" class="form-control" placeholder="请输入用户名" required>
                    </div>

                    <div class="form-group">
                        <label for="password">密码</label>
                        <input type="password" id="password" class="form-control" placeholder="请输入密码" required>
                    </div>

                    <button type="submit" class="btn-login" id="loginBtn">
                        登录
                    </button>
                    <div id="loading" class="loading">
                        <i class="bi bi-arrow-repeat spin"></i> 登录中...
                    </div>
                </form>

                <div class="default-credentials">
                    <strong>默认登录凭证：</strong><br>
                    用户名: <code>admin</code><br>
                    密码: <code>admin123</code>
                </div>
            </div>
        </div>
    </div>

    <script>
        document.getElementById('loginForm').addEventListener('submit', function(e) {
            e.preventDefault();
            login();
        });

        function login() {
            const username = document.getElementById('username').value.trim();
            const password = document.getElementById('password').value.trim();
            const loginBtn = document.getElementById('loginBtn');
            const loading = document.getElementById('loading');
            const alertBox = document.getElementById('alertBox');

            // 验证输入
            if (!username || !password) {
                showAlert('请输入用户名和密码', 'danger');
                return;
            }

            // 显示加载状态
            loginBtn.disabled = true;
            loading.style.display = 'block';

            // 发送登录请求
            fetch('/api/auth/login', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({username, password})
            })
            .then(response => response.json())
            .then(data => {
                if (data.code === 200) {
                    // 登录成功，刷新页面
                    window.location.href = '/';
                } else {
                    showAlert(data.message || '登录失败', 'danger');
                }
            })
            .catch(error => {
                showAlert('登录请求失败: ' + error.message, 'danger');
            })
            .finally(() => {
                // 恢复按钮状态
                loginBtn.disabled = false;
                loading.style.display = 'none';
            });
        }

        function showAlert(message, type) {
            const alertBox = document.getElementById('alertBox');
            alertBox.textContent = message;
            alertBox.className = 'alert alert-' + type;
            alertBox.style.display = 'block';

            // 5秒后自动隐藏
            setTimeout(() => {
                alertBox.style.display = 'none';
            }, 5000);
        }
    </script>
</body>
</html>`
}

func getHTML() string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>VPS管理系统</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }

        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: white;
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.1);
            overflow: hidden;
        }

        header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        header h1 {
            font-size: 28px;
        }

        .header-actions {
            display: flex;
            gap: 10px;
        }

        main {
            padding: 30px;
        }

        section {
            margin-bottom: 40px;
        }

        section h2 {
            margin-bottom: 20px;
            color: #333;
        }

        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
            gap: 20px;
        }

        .vps-card {
            background: white;
            border: 1px solid #e0e0e0;
            border-radius: 8px;
            padding: 20px;
            transition: transform 0.3s, box-shadow 0.3s;
        }

        .vps-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
        }

        .vps-card h3 {
            color: #333;
            margin-bottom: 10px;
        }

        .vps-card p {
            color: #666;
            margin: 8px 0;
            font-size: 14px;
        }

        .vps-card .cost {
            font-size: 16px;
            font-weight: bold;
            color: #667eea;
        }

        .vps-card .expire-info {
            background: #f5f5f5;
            padding: 10px;
            border-radius: 4px;
            margin: 10px 0;
            font-size: 14px;
        }

        .vps-card .expire-info.warning {
            background: #fff3cd;
            color: #856404;
        }

        .vps-card .expire-info.danger {
            background: #f8d7da;
            color: #721c24;
        }

        .vps-card .actions {
            display: flex;
            gap: 10px;
            margin-top: 15px;
        }

        .vps-card .actions button {
            flex: 1;
        }

        .btn {
            padding: 10px 15px;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            transition: background 0.3s;
        }

        .btn:hover {
            opacity: 0.9;
        }

        .btn-primary {
            background: #667eea;
            color: white;
        }

        .btn-primary:hover {
            background: #5568d3;
        }

        .btn-danger {
            background: #f75454;
            color: white;
        }

        .btn-danger:hover {
            background: #e63d3d;
        }

        .btn-info {
            background: #17a2b8;
            color: white;
        }

        .btn-info:hover {
            background: #138496;
        }

        .btn-secondary {
            background: #6c757d;
            color: white;
        }

        .btn-secondary:hover {
            background: #5a6268;
        }

        .alert {
            padding: 15px;
            margin-bottom: 20px;
            border-radius: 4px;
        }

        .alert-info {
            background: #d1ecf1;
            color: #0c5460;
            border: 1px solid #bee5eb;
        }

        .alert-success {
            background: #d4edda;
            color: #155724;
            border: 1px solid #c3e6cb;
        }

        .alert-danger {
            background: #f8d7da;
            color: #721c24;
            border: 1px solid #f5c6cb;
        }

        .modal {
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.5);
            display: flex;
            align-items: center;
            justify-content: center;
            z-index: 1000;
        }

        .modal-content {
            background: white;
            padding: 30px;
            border-radius: 8px;
            width: 90%;
            max-width: 500px;
            box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
            max-height: 90vh;
            overflow-y: auto;
        }

        .close {
            float: right;
            font-size: 28px;
            font-weight: bold;
            cursor: pointer;
            color: #999;
        }

        .close:hover {
            color: #000;
        }

        .form-group {
            margin-bottom: 15px;
        }

        .form-group label {
            display: block;
            margin-bottom: 5px;
            color: #333;
            font-weight: 500;
        }

        .form-group input[type="text"],
        .form-group input[type="email"],
        .form-group input[type="url"],
        .form-group input[type="number"],
        .form-group input[type="date"],
        .form-group select,
        .form-group textarea {
            width: 100%;
            padding: 10px;
            border: 1px solid #e0e0e0;
            border-radius: 4px;
            font-size: 14px;
        }

        .form-group textarea {
            resize: vertical;
            min-height: 80px;
        }

        fieldset {
            border: 1px solid #e0e0e0;
            padding: 15px;
            border-radius: 4px;
            margin-bottom: 15px;
        }

        legend {
            padding: 0 10px;
            color: #333;
        }

        .form-actions {
            display: flex;
            gap: 10px;
            justify-content: flex-end;
            margin-top: 20px;
        }

        .loading {
            text-align: center;
            padding: 40px;
            color: #999;
        }

        .empty {
            text-align: center;
            padding: 40px;
            color: #999;
        }

        /* Tab样式 */
        .tabs {
            margin-top: 20px;
        }

        .tab-buttons {
            display: flex;
            border-bottom: 2px solid #e0e0e0;
            margin-bottom: 20px;
        }

        .tab-btn {
            padding: 10px 20px;
            border: none;
            background: none;
            cursor: pointer;
            font-size: 14px;
            color: #666;
            border-bottom: 3px solid transparent;
            transition: all 0.3s;
        }

        .tab-btn:hover {
            color: #667eea;
        }

        .tab-btn.active {
            color: #667eea;
            border-bottom-color: #667eea;
            font-weight: 500;
        }

        .tab-content {
            display: none;
        }

        .tab-content.active {
            display: block;
        }

        #telegramConfig, #dingtalkConfig {
            opacity: 1;
            transition: opacity 0.3s;
        }

        #telegramConfig.disabled, #dingtalkConfig.disabled {
            opacity: 0.4;
            pointer-events: none;
        }

        small {
            display: block;
            color: #999;
            font-size: 12px;
            margin-top: 5px;
        }

        small a {
            color: #667eea;
            text-decoration: none;
        }

        small a:hover {
            text-decoration: underline;
        }
    </style>
    <!-- Bootstrap 5 -->
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.2/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/font/bootstrap-icons.min.css" rel="stylesheet">
</head>
<body>
    <div class="container">
        <header>
            <h1>VPS 管理系统</h1>
            <div class="header-actions">
                <button onclick="logout()" class="btn btn-danger">退出登录</button>
                <button onclick="showConfigModal()" class="btn">⚙️ 设置</button>
                <button onclick="showChangePasswordModal()" class="btn btn-warning">修改密码</button>
                <button onclick="showAddModal()" class="btn btn-primary">+ 添加VPS</button>
                <button onclick="checkReminders()" class="btn btn-info">检查提醒</button>
            </div>
        </header>

        <main>
            <div id="alertBox" class="alert alert-info" style="display: none;"></div>

            <!-- 统计卡片 -->
            <section class="stats mb-4">
                <h2 class="mb-3">概览</h2>
                <div class="row g-3">
                    <div class="col-md-4">
                        <div class="card border-primary">
                            <div class="card-body text-center">
                                <h3 class="card-title text-primary" id="totalServers">0</h3>
                                <p class="card-text">服务器总数</p>
                                <i class="bi bi-server fs-1 text-primary opacity-50"></i>
                            </div>
                        </div>
                    </div>
                    <div class="col-md-4">
                        <div class="card border-success">
                            <div class="card-body text-center">
                                <h3 class="card-title text-success" id="monthlyCost">0</h3>
                                <p class="card-text">月度总支出</p>
                                <i class="bi bi-currency-dollar fs-1 text-success opacity-50"></i>
                            </div>
                        </div>
                    </div>
                    <div class="col-md-4">
                        <div class="card border-warning">
                            <div class="card-body text-center">
                                <h3 class="card-title text-warning" id="expiringSoon">0</h3>
                                <p class="card-text">即将到期 (3天内)</p>
                                <i class="bi bi-calendar-x fs-1 text-warning opacity-50"></i>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            <!-- VPS列表 -->
            <section class="vps-list">
                <h2>VPS列表</h2>
                <div class="table-responsive">
                    <table class="table table-hover align-middle">
                        <thead class="table-light">
                            <tr>
                                <th>名称</th>
                                <th>成本</th>
                                <th>到期日期</th>
                                <th>URL</th>
                                <th>描述</th>
                                <th>操作</th>
                            </tr>
                        </thead>
                        <tbody id="vpsList">
                            <tr><td colspan="6" class="text-center py-4"><div class="loading">加载中...</div></td></tr>
                        </tbody>
                    </table>
                </div>
            </section>

            <!-- 到期提醒 -->
            <section class="reminders" style="display: none;">
                <h2>即将到期 (3天内)</h2>
                <div id="remindersList" class="grid">
                </div>
            </section>
        </main>
    </div>

    <!-- 添加/编辑VPS对话框 -->
    <div id="modal" class="modal" style="display: none;">
        <div class="modal-content">
            <span class="close" onclick="closeModal()">&times;</span>
            <h2 id="modalTitle">添加VPS</h2>
            <form id="vpsForm">
                <div class="form-group">
                    <label for="name">名称:</label>
                    <input type="text" id="name" required>
                </div>
                <div class="form-group">
                    <label for="cost">成本:</label>
                    <input type="number" id="cost" step="0.01" required>
                </div>
                <div class="form-group">
                    <label for="currency">货币:</label>
                    <select id="currency">
                        <option value="USD">USD</option>
                        <option value="EUR">EUR</option>
                        <option value="CNY">CNY</option>
                        <option value="CAD">CAD</option>
                    </select>
                </div>
                <div class="form-group">
                    <label for="url">URL:</label>
                    <input type="url" id="url">
                </div>
                <div class="form-group">
                    <label for="description">描述:</label>
                    <textarea id="description"></textarea>
                </div>

                <fieldset>
                    <legend>到期方式</legend>
                    <div class="form-group">
                        <label>
                            <input type="radio" name="expireType" value="fixed"> 固定到期日期
                        </label>
                        <input type="date" id="expireDate" style="display: none;">
                    </div>
                    <div class="form-group">
                        <label>
                            <input type="radio" name="expireType" value="monthly"> 每月到期日
                        </label>
                        <input type="number" id="monthlyExpireDay" min="1" max="31" style="display: none;">
                    </div>
                </fieldset>

                <div class="form-actions">
                    <button type="button" onclick="closeModal()" class="btn">取消</button>
                    <button type="submit" class="btn btn-primary">保存</button>
                </div>
            </form>
        </div>
    </div>

    <!-- 通知配置对话框 -->
    <div id="configModal" class="modal" style="display: none;">
        <div class="modal-content" style="max-width: 600px;">
            <span class="close" onclick="closeConfigModal()">&times;</span>
            <h2>通知配置</h2>

            <div class="tabs">
                <div class="tab-buttons">
                    <button class="tab-btn active" onclick="switchTab('server')">服务器</button>
                    <button class="tab-btn" onclick="switchTab('telegram')">Telegram</button>
                    <button class="tab-btn" onclick="switchTab('dingtalk')">钉钉</button>
                    <button class="tab-btn" onclick="switchTab('exchange')">汇率API</button>
                </div>

                <!-- 服务器配置Tab -->
                <div id="serverTab" class="tab-content active">
                    <div class="form-group">
                        <label for="serverPort">服务器端口:</label>
                        <input type="text" id="serverPort" placeholder=":8080">
                        <small>格式: :端口号，例如:8080。修改后需要重启服务器生效。</small>
                    </div>
                </div>

                <!-- Telegram Tab -->
                <div id="telegramTab" class="tab-content">
                    <div class="form-group">
                        <label>
                            <input type="checkbox" id="telegramEnabled" onchange="toggleTelegramConfig()"> 启用Telegram通知
                        </label>
                    </div>

                    <div id="telegramConfig">
                        <div class="form-group">
                            <label for="telegramBotToken">Bot Token:</label>
                            <input type="text" id="telegramBotToken" placeholder="123456:ABC-DEF...">
                            <small>从 <a href="https://t.me/BotFather" target="_blank">@BotFather</a> 获取</small>
                        </div>

                        <div class="form-group">
                            <label for="telegramChatId">Chat ID:</label>
                            <input type="text" id="telegramChatId" placeholder="123456789">
                        </div>

                        <div class="form-group">
                            <label for="telegramReminderDay">提醒天数:</label>
                            <input type="number" id="telegramReminderDay" value="3" min="1" max="30">
                        </div>

                        <button onclick="testTelegramNotification()" class="btn">发送测试消息</button>
                    </div>
                </div>

                <!-- 钉钉Tab -->
                <div id="dingtalkTab" class="tab-content">
                    <div class="form-group">
                        <label>
                            <input type="checkbox" id="dingtalkEnabled" onchange="toggleDingTalkConfig()"> 启用钉钉通知
                        </label>
                    </div>

                    <div id="dingtalkConfig">
                        <div class="form-group">
                            <label for="dingtalkWebhook">Webhook URL:</label>
                            <input type="url" id="dingtalkWebhook" placeholder="https://oapi.dingtalk.com/robot/send?access_token=...">
                            <small>从钉钉群设置 → 智能群助手 → 自定义机器人获取</small>
                        </div>

                        <div class="form-group">
                            <label for="dingtalkSecret">加签密钥 (可选):</label>
                            <input type="text" id="dingtalkSecret" placeholder="SEC...">
                            <small>推荐配置加签以提高安全性</small>
                        </div>

                        <div class="form-group">
                            <label for="dingtalkReminderDay">提醒天数:</label>
                            <input type="number" id="dingtalkReminderDay" value="3" min="1" max="30">
                        </div>

                        <button onclick="testDingTalkNotification()" class="btn">发送测试消息</button>
                    </div>
                </div>

                <!-- 汇率API Tab -->
                <div id="exchangeTab" class="tab-content">
                    <div class="form-group">
                        <label for="exchangeApiKey">Fixer API密钥:</label>
                        <input type="text" id="exchangeApiKey" placeholder="">
                        <small>从 <a href="https://apilayer.com/marketplace/fixer-api" target="_blank">Fixer API</a> 获取免费API密钥（免费版每月100次请求）</small>
                    </div>
                    <div class="form-group">
                        <label for="exchangeBaseCurrency">统计显示货币:</label>
                        <select id="exchangeBaseCurrency">
                            <option value="CNY">CNY（人民币）</option>
                            <option value="USD">USD（美元）</option>
                            <option value="EUR">EUR（欧元）</option>
                            <option value="CAD">CAD（加元）</option>
                            <option value="GBP">GBP（英镑）</option>
                            <option value="JPY">JPY（日元）</option>
                        </select>
                        <small>月度总支出的显示货币（不影响汇率计算）</small>
                    </div>
                    <div class="form-group">
                        <label for="exchangeCacheDuration">缓存时间(小时):</label>
                        <input type="number" id="exchangeCacheDuration" value="24" min="1" max="720">
                        <small>汇率缓存时间，避免频繁请求API</small>
                    </div>
                    <div class="form-group">
                        <button onclick="ExchangeRateService.forceRefresh();showAlert('汇率刷新中...', 'info');" class="btn">立即刷新汇率</button>
                    </div>
                </div>
            </div>

            <div class="form-actions">
                <button type="button" onclick="closeConfigModal()" class="btn">取消</button>
                <button type="button" onclick="saveNotificationConfig()" class="btn btn-primary">保存配置</button>
            </div>
        </div>
    </div>

    <!-- 修改密码对话框 -->
    <div id="changePasswordModal" class="modal" style="display: none;">
        <div class="modal-content" style="max-width: 500px;">
            <span class="close" onclick="closeChangePasswordModal()">&times;</span>
            <h2>修改密码</h2>

            <form id="changePasswordForm">
                <div class="form-group">
                    <label for="currentPassword">当前密码:</label>
                    <input type="password" id="currentPassword" required>
                </div>

                <div class="form-group">
                    <label for="newPassword">新密码:</label>
                    <input type="password" id="newPassword" required>
                    <small>密码长度至少6位</small>
                </div>

                <div class="form-group">
                    <label for="confirmPassword">确认新密码:</label>
                    <input type="password" id="confirmPassword" required>
                </div>

                <div class="form-actions">
                    <button type="button" onclick="closeChangePasswordModal()" class="btn">取消</button>
                    <button type="submit" class="btn btn-primary">修改密码</button>
                </div>
            </form>
        </div>
    </div>

    <script>
        let currentEditId = null;

        document.addEventListener('DOMContentLoaded', function() {
            // 页面加载时先加载汇率配置，然后初始化汇率服务
            fetch('/api/config')
                .then(response => response.json())
                .then(data => {
                    const config = data.data;
                    if (config.exchange) {
                        ExchangeRateService.updateConfig(
                            config.exchange.apiKey,
                            config.exchange.baseCurrency,
                            config.exchange.cacheDurationHours
                        );
                    }
                    // 配置加载完成后初始化汇率服务
                    ExchangeRateService.init();
                })
                .catch(error => {
                    console.warn('加载汇率配置失败:', error.message);
                    // 即使配置加载失败也初始化（使用默认值）
                    ExchangeRateService.init();
                });

            // 加载VPS列表
            loadVPSList();

            // 到期方式选择事件
            document.querySelectorAll('input[name="expireType"]').forEach(function(radio) {
                radio.addEventListener('change', function(e) {
                    const expireDate = document.getElementById('expireDate');
                    const monthlyExpireDay = document.getElementById('monthlyExpireDay');
                    if (e.target.value === 'fixed') {
                        expireDate.style.display = 'block';
                        monthlyExpireDay.style.display = 'none';
                        monthlyExpireDay.value = '';
                    } else {
                        expireDate.style.display = 'none';
                        monthlyExpireDay.style.display = 'block';
                        expireDate.value = '';
                    }
                });
            });

            // VPS表单提交事件
            document.getElementById('vpsForm').addEventListener('submit', function(e) {
                e.preventDefault();
                saveVPS();
            });

            // 密码修改表单提交事件
            document.getElementById('changePasswordForm').addEventListener('submit', function(e) {
                e.preventDefault();
                changePassword();
            });
        });

        function loadVPSList() {
            fetch('/api/vps')
                .then(response => response.json())
                .then(data => {
                    const listContainer = document.getElementById('vpsList');
                    const vpsList = data.data || [];

                    // 更新统计信息
                    updateStats(vpsList);

                    if (vpsList.length === 0) {
                        listContainer.innerHTML = '<tr><td colspan="6" class="text-center py-4"><div class="empty">暂无VPS，点击"添加VPS"创建</div></td></tr>';
                        return;
                    }
                    listContainer.innerHTML = vpsList.map(vps => {
                        const nextExpire = getNextExpireDate(vps);
                        const daysLeft = calculateDaysLeft(nextExpire);
                        let expireClass = '';
                        if (daysLeft !== null) {
                            if (daysLeft <= 3) expireClass = 'text-danger';
                            else if (daysLeft <= 7) expireClass = 'text-warning';
                        }
                        return '<tr>' +
                               '<td><strong>' + vps.name + '</strong></td>' +
                               '<td>' + vps.cost + ' ' + vps.currency + '</td>' +
                               '<td class="' + expireClass + '">' + (nextExpire || '未设置') + (daysLeft !== null ? ' (' + daysLeft + '天)' : '') + '</td>' +
                               '<td>' + (vps.url ? '<a href="' + vps.url + '" target="_blank">' + vps.url + '</a>' : '-') + '</td>' +
                               '<td>' + (vps.description || '-') + '</td>' +
                               '<td>' +
                               '<button onclick="editVPS(\'' + vps.id + '\')" class="btn btn-sm btn-outline-secondary me-1">编辑</button>' +
                               '<button onclick="deleteVPS(\'' + vps.id + '\')" class="btn btn-sm btn-outline-danger">删除</button>' +
                               '</td>' +
                               '</tr>';
                    }).join('');
                })
                .catch(error => showAlert('加载VPS失败: ' + error.message, 'danger'));
        }

        function calculateDaysLeft(dateStr) {
            if (!dateStr) return null;
            // 解析到期日，设置为本地时间00:00:00
            const expire = new Date(dateStr + 'T00:00:00');
            // 获取当前日期（忽略时间）
            const now = new Date();
            const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
            // 计算天数差（到期日 - 今天）
            const diff = expire - today;
            const days = Math.ceil(diff / (1000 * 60 * 60 * 24));
            return days >= 0 ? days : null;
        }

        function getNextExpireDate(vps) {
            if (vps.expireDate) {
                return vps.expireDate;
            }
            if (vps.monthlyExpireDay) {
                const day = vps.monthlyExpireDay;
                const now = new Date();
                // 创建只包含日期的now对象（忽略时间）
                const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
                // 创建本月的到期日
                let nextExpire = new Date(now.getFullYear(), now.getMonth(), day);
                // 如果本月到期日已过去（严格小于今天），则跳到下个月
                if (nextExpire < today) {
                    nextExpire = new Date(now.getFullYear(), now.getMonth() + 1, day);
                }
                // 返回本地日期格式 YYYY-MM-DD
                const year = nextExpire.getFullYear();
                const month = String(nextExpire.getMonth() + 1).padStart(2, '0');
                const date = String(nextExpire.getDate()).padStart(2, '0');
                return year + '-' + month + '-' + date;
            }
            return null;
        }

        // 汇率服务 - 优先使用API获取实时汇率，失败时使用硬编码汇率
        const ExchangeRateService = {
            apiKey: '',
            targetCurrency: 'CNY',  // 目标显示货币
            cacheDuration: 24 * 60 * 60 * 1000, // 24小时缓存
            rates: null,
            lastFetchTime: null,
            lastApiKey: '',  // 记录上次使用的API key

            // 硬编码汇率（降级方案，基于EUR）
            fallbackRates: {
                'EUR': 1.0,
                'USD': 1.08,
                'CNY': 7.85,
                'CAD': 1.47,
                'GBP': 0.86,
                'JPY': 162.5,
                'AUD': 1.65,
                'HKD': 8.45
            },

            // 初始化汇率
            init: function() {
                this.loadFromCache();
                // 如果没有汇率、缓存过期、或API key变更，重新获取
                if (!this.rates || this.isCacheExpired() || this.lastApiKey !== this.apiKey) {
                    this.fetchRates();
                }
            },

            // 从API获取汇率（Fixer免费版只支持EUR作为base）
            fetchRates: function() {
                if (!this.apiKey) {
                    console.warn('未配置汇率API密钥，使用默认汇率');
                    this.useFallbackRates();
                    return;
                }

                const apiUrl = 'https://api.apilayer.com/fixer/latest?base=EUR&symbols=USD,CNY,CAD,GBP,JPY,AUD,HKD,EUR';

                fetch(apiUrl, {
                    method: 'GET',
                    headers: {
                        'apikey': this.apiKey
                    }
                })
                .then(response => response.json())
                .then(data => {
                    if (data.success && data.rates) {
                        this.rates = data.rates;
                        this.rates['EUR'] = 1.0;  // 确保EUR基准存在
                        this.lastFetchTime = Date.now();
                        this.lastApiKey = this.apiKey;
                        this.saveToCache();
                        console.log('汇率已从API更新:', this.rates);
                        // 刷新统计显示
                        loadVPSList();
                    } else {
                        console.warn('API返回错误:', data.error?.info || '未知错误');
                        this.useFallbackRates();
                    }
                })
                .catch(error => {
                    console.warn('汇率API请求失败:', error.message);
                    this.useFallbackRates();
                });
            },

            // 使用硬编码汇率
            useFallbackRates: function() {
                this.rates = { ...this.fallbackRates };
                this.lastFetchTime = Date.now();
                this.saveToCache();
                console.log('使用默认汇率');
            },

            // 保存到localStorage
            saveToCache: function() {
                try {
                    const cacheData = {
                        rates: this.rates,
                        timestamp: this.lastFetchTime,
                        apiKey: this.apiKey
                    };
                    localStorage.setItem('vps_exchange_rates', JSON.stringify(cacheData));
                } catch (e) {
                    console.warn('保存汇率缓存失败:', e.message);
                }
            },

            // 从localStorage加载
            loadFromCache: function() {
                try {
                    const cached = localStorage.getItem('vps_exchange_rates');
                    if (cached) {
                        const data = JSON.parse(cached);
                        this.rates = data.rates;
                        this.lastFetchTime = data.timestamp;
                        this.lastApiKey = data.apiKey || '';
                    }
                } catch (e) {
                    console.warn('加载汇率缓存失败:', e.message);
                }
            },

            // 检查缓存是否过期
            isCacheExpired: function() {
                if (!this.lastFetchTime) return true;
                return (Date.now() - this.lastFetchTime) > this.cacheDuration;
            },

            // 获取汇率（相对于EUR）
            getRate: function(currency) {
                if (!this.rates) {
                    this.useFallbackRates();
                }
                return this.rates[currency] || this.rates['USD'] || 1.0;
            },

            // 转换任意货币到目标货币（默认CNY）
            convert: function(amount, fromCurrency, toCurrency) {
                if (fromCurrency === toCurrency) return amount;

                const fromRate = this.getRate(fromCurrency);
                const toRate = this.getRate(toCurrency);

                // 先转换为EUR，再转换为目标货币
                const eurAmount = amount / fromRate;
                return eurAmount * toRate;
            },

            // 转换货币到CNY（用于统计）
            convertToCNY: function(amount, currency) {
                return this.convert(amount, currency, 'CNY');
            },

            // 转换货币到USD（保持兼容）
            convertToUSD: function(amount, currency) {
                return this.convert(amount, currency, 'USD');
            },

            // 更新配置
            updateConfig: function(apiKey, targetCurrency, cacheDurationHours) {
                const apiKeyChanged = apiKey && apiKey !== this.apiKey;

                this.apiKey = apiKey || '';
                this.targetCurrency = targetCurrency || 'CNY';
                if (cacheDurationHours) {
                    this.cacheDuration = cacheDurationHours * 60 * 60 * 1000;
                }

                // 如果API key变更，强制刷新汇率
                if (apiKeyChanged) {
                    console.log('API密钥已更新，重新获取汇率');
                    this.fetchRates();
                }
            },

            // 强制刷新汇率
            forceRefresh: function() {
                this.lastFetchTime = null;
                this.fetchRates();
            }
        };

        // 货币转换函数：使用汇率服务
        function convertToUSD(amount, currency) {
            return ExchangeRateService.convertToUSD(amount, currency);
        }

        function updateStats(vpsList) {
            if (!vpsList || vpsList.length === 0) {
                document.getElementById('totalServers').textContent = '0';
                document.getElementById('monthlyCost').textContent = '0';
                document.getElementById('expiringSoon').textContent = '0';
                return;
            }

            // 服务器总数
            const totalServers = vpsList.length;
            document.getElementById('totalServers').textContent = totalServers;

            // 获取目标显示货币
            const targetCurrency = ExchangeRateService.targetCurrency || 'CNY';

            // 月度总支出 - 将所有货币转换为目标货币后计算总和
            const totalCost = vpsList.reduce((sum, vps) => {
                return sum + ExchangeRateService.convert(vps.cost, vps.currency, targetCurrency);
            }, 0);
            // 格式化显示，保留2位小数
            document.getElementById('monthlyCost').textContent = totalCost.toFixed(2) + ' ' + targetCurrency;

            // 即将到期（3天内）的VPS数量
            let expiringCount = 0;
            vpsList.forEach(vps => {
                const nextExpire = getNextExpireDate(vps);
                const daysLeft = calculateDaysLeft(nextExpire);
                if (daysLeft !== null && daysLeft <= 3) {
                    expiringCount++;
                }
            });
            document.getElementById('expiringSoon').textContent = expiringCount;
        }

        function showAddModal() {
            currentEditId = null;
            document.getElementById('modalTitle').textContent = '添加VPS';
            document.getElementById('vpsForm').reset();
            document.getElementById('modal').style.display = 'flex';
        }

        function closeModal() {
            document.getElementById('modal').style.display = 'none';
            document.getElementById('vpsForm').reset();
            currentEditId = null;
        }

        function editVPS(id) {
            fetch('/api/vps/get?id=' + id)
                .then(response => response.json())
                .then(data => {
                    const vps = data.data;
                    document.getElementById('modalTitle').textContent = '编辑VPS';
                    document.getElementById('name').value = vps.name;
                    document.getElementById('cost').value = vps.cost;
                    document.getElementById('currency').value = vps.currency;
                    document.getElementById('url').value = vps.url;
                    document.getElementById('description').value = vps.description;

                    if (vps.expireDate) {
                        document.querySelector('input[value="fixed"]').checked = true;
                        document.getElementById('expireDate').style.display = 'block';
                        document.getElementById('monthlyExpireDay').style.display = 'none';
                        document.getElementById('expireDate').value = vps.expireDate;
                    } else if (vps.monthlyExpireDay) {
                        document.querySelector('input[value="monthly"]').checked = true;
                        document.getElementById('expireDate').style.display = 'none';
                        document.getElementById('monthlyExpireDay').style.display = 'block';
                        document.getElementById('monthlyExpireDay').value = vps.monthlyExpireDay;
                    }
                    currentEditId = id;
                    document.getElementById('modal').style.display = 'flex';
                })
                .catch(error => showAlert('加载VPS失败: ' + error.message, 'danger'));
        }

        function saveVPS() {
            const name = document.getElementById('name').value;
            const cost = parseFloat(document.getElementById('cost').value);
            const currency = document.getElementById('currency').value;
            const url = document.getElementById('url').value;
            const description = document.getElementById('description').value;

            const expireType = document.querySelector('input[name="expireType"]:checked');
            if (!expireType) {
                showAlert('请选择到期方式', 'danger');
                return;
            }

            let expireDate = null;
            let monthlyExpireDay = null;

            if (expireType.value === 'fixed') {
                expireDate = document.getElementById('expireDate').value;
                if (!expireDate) {
                    showAlert('请设置固定到期日期', 'danger');
                    return;
                }
            } else {
                monthlyExpireDay = parseInt(document.getElementById('monthlyExpireDay').value);
                if (!monthlyExpireDay || monthlyExpireDay < 1 || monthlyExpireDay > 31) {
                    showAlert('请设置有效的每月到期日（1-31）', 'danger');
                    return;
                }
            }

            const body = {
                name: name,
                cost: cost,
                currency: currency,
                url: url,
                description: description
            };
            if (expireDate) body.expireDate = expireDate;
            if (monthlyExpireDay) body.monthlyExpireDay = monthlyExpireDay;

            const method = currentEditId ? 'PUT' : 'POST';
            const url_path = currentEditId ? '/api/vps/update?id=' + currentEditId : '/api/vps/create';

            fetch(url_path, {
                method: method,
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify(body)
            })
            .then(response => response.json())
            .then(data => {
                if (data.code === 201 || data.code === 200) {
                    showAlert(currentEditId ? 'VPS已更新' : 'VPS已创建', 'success');
                    closeModal();
                    loadVPSList();
                } else {
                    showAlert(data.message || '保存失败', 'danger');
                }
            })
            .catch(error => showAlert('保存失败: ' + error.message, 'danger'));
        }

        function deleteVPS(id) {
            if (!confirm('确定要删除这个VPS吗？')) return;
            fetch('/api/vps/delete?id=' + id, {method: 'DELETE'})
                .then(response => response.json())
                .then(data => {
                    if (data.code === 200) {
                        showAlert('VPS已删除', 'success');
                        loadVPSList();
                    } else {
                        showAlert(data.message || '删除失败', 'danger');
                    }
                })
                .catch(error => showAlert('删除失败: ' + error.message, 'danger'));
        }

        function checkReminders() {
            fetch('/api/reminders')
                .then(response => response.json())
                .then(data => {
                    if (!data.data || data.data.length === 0) {
                        showAlert('暂无到期提醒', 'info');
                        return;
                    }
                    const section = document.querySelector('.reminders');
                    const list = document.getElementById('remindersList');
                    list.innerHTML = data.data.map(reminder => '<div class="vps-card"><h3>' + reminder.name + '</h3><p><strong>到期日期:</strong> ' + reminder.expireDate + '</p><p><strong>剩余天数:</strong> <span style="color: red; font-weight: bold;">' + reminder.daysLeft + (reminder.daysLeft <= 0 ? '天 (已到期)' : '天') + '</span></p><p><strong>成本:</strong> ' + reminder.cost + ' ' + reminder.currency + '</p><p><strong>URL:</strong> <a href="' + reminder.url + '" target="_blank">' + reminder.url + '</a></p></div>').join('');
                    section.style.display = 'block';
                    showAlert('发现 ' + data.data.length + ' 个即将到期的VPS', 'danger');
                })
                .catch(error => showAlert('检查提醒失败: ' + error.message, 'danger'));
        }

        function showAlert(message, type) {
            type = type || 'info';
            const alertBox = document.getElementById('alertBox');
            alertBox.textContent = message;
            alertBox.className = 'alert alert-' + type;
            alertBox.style.display = 'block';
            setTimeout(() => {
                alertBox.style.display = 'none';
            }, 5000);
        }

        // ===========================================
        // 配置管理相关函数
        // ===========================================

        function showConfigModal() {
            loadNotificationConfig();
            document.getElementById('configModal').style.display = 'flex';
        }

        function closeConfigModal() {
            document.getElementById('configModal').style.display = 'none';
        }

        function switchTab(tabName) {
            // 切换Tab按钮状态
            const buttons = document.querySelectorAll('.tab-btn');
            buttons.forEach(btn => btn.classList.remove('active'));
            event.target.classList.add('active');

            // 切换Tab内容
            const tabs = document.querySelectorAll('.tab-content');
            tabs.forEach(tab => tab.classList.remove('active'));
            if (tabName === 'server') {
                document.getElementById('serverTab').classList.add('active');
            } else if (tabName === 'telegram') {
                document.getElementById('telegramTab').classList.add('active');
            } else if (tabName === 'dingtalk') {
                document.getElementById('dingtalkTab').classList.add('active');
            } else if (tabName === 'exchange') {
                document.getElementById('exchangeTab').classList.add('active');
            }
        }

        function loadNotificationConfig() {
            fetch('/api/config')
                .then(response => response.json())
                .then(data => {
                    const config = data.data;

                    // 加载服务器配置
                    document.getElementById('serverPort').value = config.server?.port || ':8080';

                    // 加载Telegram配置
                    document.getElementById('telegramEnabled').checked = config.telegram.enabled || false;
                    document.getElementById('telegramBotToken').value = config.telegram.botToken || '';
                    document.getElementById('telegramChatId').value = config.telegram.chatId || '';
                    document.getElementById('telegramReminderDay').value = config.telegram.reminderDay || 3;

                    // 加载钉钉配置
                    document.getElementById('dingtalkEnabled').checked = config.dingtalk.enabled || false;
                    document.getElementById('dingtalkWebhook').value = config.dingtalk.webhookUrl || '';
                    document.getElementById('dingtalkSecret').value = config.dingtalk.secret || '';
                    document.getElementById('dingtalkReminderDay').value = config.dingtalk.reminderDay || 3;

                    // 加载汇率API配置
                    const exchangeApiKey = config.exchange?.apiKey ?? '';
                    const exchangeBaseCurrency = config.exchange?.baseCurrency || 'CNY';
                    const exchangeCacheDuration = config.exchange?.cacheDurationHours || 24;

                    document.getElementById('exchangeApiKey').value = exchangeApiKey;
                    document.getElementById('exchangeBaseCurrency').value = exchangeBaseCurrency;
                    document.getElementById('exchangeCacheDuration').value = exchangeCacheDuration;

                    // 更新汇率服务配置
                    ExchangeRateService.updateConfig(exchangeApiKey, exchangeBaseCurrency, exchangeCacheDuration);

                    // 更新配置区域禁用状态
                    toggleTelegramConfig();
                    toggleDingTalkConfig();
                })
                .catch(error => showAlert('加载配置失败: ' + error.message, 'danger'));
        }

        function toggleTelegramConfig() {
            const enabled = document.getElementById('telegramEnabled').checked;
            const config = document.getElementById('telegramConfig');
            const inputs = config.querySelectorAll('input, button');
            inputs.forEach(input => {
                if (input.id !== 'telegramEnabled') {
                    input.disabled = !enabled;
                }
            });
            config.classList.toggle('disabled', !enabled);
        }

        function toggleDingTalkConfig() {
            const enabled = document.getElementById('dingtalkEnabled').checked;
            const config = document.getElementById('dingtalkConfig');
            const inputs = config.querySelectorAll('input, button');
            inputs.forEach(input => {
                if (input.id !== 'dingtalkEnabled') {
                    input.disabled = !enabled;
                }
            });
            config.classList.toggle('disabled', !enabled);
        }

        function saveNotificationConfig() {
            const config = {
                serverPort: document.getElementById('serverPort').value,

                telegramEnabled: document.getElementById('telegramEnabled').checked,
                telegramBotToken: document.getElementById('telegramBotToken').value,
                telegramChatId: document.getElementById('telegramChatId').value,
                telegramReminderDay: parseInt(document.getElementById('telegramReminderDay').value) || 3,

                dingtalkEnabled: document.getElementById('dingtalkEnabled').checked,
                dingtalkWebhook: document.getElementById('dingtalkWebhook').value,
                dingtalkSecret: document.getElementById('dingtalkSecret').value,
                dingtalkReminderDay: parseInt(document.getElementById('dingtalkReminderDay').value) || 3,

                exchangeApiKey: document.getElementById('exchangeApiKey').value,
                exchangeBaseCurrency: document.getElementById('exchangeBaseCurrency').value,
                exchangeCacheDurationHours: parseInt(document.getElementById('exchangeCacheDuration').value) || 24
            };

            fetch('/api/config/save', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify(config)
            })
            .then(response => response.json())
            .then(data => {
                if (data.code === 200) {
                    showAlert('配置已保存', 'success');
                    closeConfigModal();
                } else {
                    showAlert(data.message || '保存失败', 'danger');
                }
            })
            .catch(error => showAlert('保存失败: ' + error.message, 'danger'));
        }

        function testTelegramNotification() {
            fetch('/api/config/test-telegram', {method: 'POST'})
                .then(response => response.json())
                .then(data => {
                    if (data.code === 200) {
                        showAlert('Telegram测试消息已发送', 'success');
                    } else {
                        showAlert(data.message || '发送失败', 'danger');
                    }
                })
                .catch(error => showAlert('发送失败: ' + error.message, 'danger'));
        }

        function testDingTalkNotification() {
            fetch('/api/config/test-dingtalk', {method: 'POST'})
                .then(response => response.json())
                .then(data => {
                    if (data.code === 200) {
                        showAlert('钉钉测试消息已发送', 'success');
                    } else {
                        showAlert(data.message || '发送失败', 'danger');
                    }
                })
                .catch(error => showAlert('发送失败: ' + error.message, 'danger'));
        }

        // 密码修改相关函数
        function showChangePasswordModal() {
            document.getElementById('changePasswordModal').style.display = 'flex';
            document.getElementById('changePasswordForm').reset();
        }

        function closeChangePasswordModal() {
            document.getElementById('changePasswordModal').style.display = 'none';
            document.getElementById('changePasswordForm').reset();
        }

        function changePassword() {
            const currentPassword = document.getElementById('currentPassword').value;
            const newPassword = document.getElementById('newPassword').value;
            const confirmPassword = document.getElementById('confirmPassword').value;

            // 验证输入
            if (!currentPassword || !newPassword || !confirmPassword) {
                showAlert('请填写所有字段', 'danger');
                return;
            }

            if (newPassword.length < 6) {
                showAlert('新密码长度至少6位', 'danger');
                return;
            }

            if (newPassword !== confirmPassword) {
                showAlert('新密码和确认密码不一致', 'danger');
                return;
            }

            // 发送请求
            fetch('/api/auth/change-password', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    currentPassword: currentPassword,
                    newPassword: newPassword
                })
            })
            .then(response => response.json())
            .then(data => {
                if (data.code === 200) {
                    showAlert('密码修改成功', 'success');
                    closeChangePasswordModal();
                    // 询问是否立即重新登录
                    if (confirm('密码修改成功，是否立即重新登录？')) {
                        logout(true); // 跳过二次确认
                    }
                } else {
                    showAlert(data.message || '密码修改失败', 'danger');
                }
            })
            .catch(error => showAlert('密码修改失败: ' + error.message, 'danger'));
        }

        function logout(skipConfirm = false) {
            if (!skipConfirm && !confirm('确定要退出登录吗？')) return;

            fetch('/api/auth/logout', {method: 'POST'})
                .then(response => response.json())
                .then(data => {
                    if (data.code === 200) {
                        showAlert('已退出登录', 'success');
                        // 刷新页面，将显示登录页面
                        setTimeout(() => {
                            window.location.href = '/';
                        }, 1000);
                    } else {
                        showAlert(data.message || '退出登录失败', 'danger');
                    }
                })
                .catch(error => showAlert('退出登录失败: ' + error.message, 'danger'));
        }
    </script>
    <!-- Bootstrap JS Bundle -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.2/dist/js/bootstrap.bundle.min.js"></script>
</body>
</html>`
}
