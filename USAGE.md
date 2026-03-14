# Web 翻译系统 - 使用指南

## 项目概述

这是一个完整的 Web 翻译系统，采用前后端分离架构，实现了完整的翻译、用户认证、历史记录管理等功能。

## 已完成功能

### ✅ 后端 (Go + Gin)

1. **Model 层**
   - Entity: User, TranslationHistory
   - DTO: 请求/响应数据结构

2. **DAO 层**
   - MySQL 连接管理（GORM）
   - Redis 连接管理
   - 数据访问对象：UserDAO, HistoryDAO, TranslateCache

3. **Service 层**
   - TranslateService: 翻译业务逻辑（含 Redis 缓存）
   - UserService: 用户注册/登录
   - LibreTranslateClient: 调用翻译 API

4. **Controller 层**
   - TranslateController: 翻译接口
   - UserController: 用户认证接口

5. **Middleware**
   - JWT 认证中间件
   - API 限流中间件（Redis 实现）
   - CORS 跨域中间件

6. **Router**
   - RESTful API 路由配置
   - 中间件绑定

### ✅ 前端 (Vue3 + ElementPlus)

1. **API 层**
   - translate.js: 翻译相关 API
   - auth.js: 用户认证 API

2. **状态管理 (Pinia)**
   - translateStore: 翻译状态
   - userStore: 用户状态

3. **组件**
   - LanguageSelector: 语言选择器
   - TranslatePanel: 翻译面板（左右布局）
   - HistoryList: 历史记录列表

4. **页面**
   - Home.vue: 主页面（类似 Google Translate UI）

## 快速启动

### 1. 环境准备

确保已安装：
- Go 1.24+
- Node.js 18+
- MySQL 5.7+
- Redis 6.0+

### 2. 数据库配置

```bash
# 进入后端目录
cd backend

# 创建数据库并执行初始化脚本
mysql -u root -p < storage/init.sql
```

### 3. 配置文件

编辑 `backend/config/config.yaml`:

```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: your_password  # 修改为你的密码
  dbname: translator

redis:
  host: localhost
  port: 6379
  
jwt:
  secret: change-this-secret-key-in-production  # 生产环境务必修改
```

### 4. 启动后端

```bash
cd backend
go mod tidy
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动

### 5. 启动前端

```bash
cd frontend
npm install
npm run dev
```

应用将在 `http://localhost:3000` 打开

## API 接口文档

### 翻译接口

#### POST /api/translate
单次翻译

**请求体**:
```json
{
  "text": "你好",
  "target": "en"
}
```

**响应**:
```json
{
  "code": 0,
  "data": {
    "translated_text": "Hello",
    "detected_lang": "zh"
  }
}
```

#### POST /api/translate/batch
批量翻译

**请求体**:
```json
{
  "texts": ["你好", "世界"],
  "target": "en"
}
```

#### GET /api/translate/history?page=1&pageSize=20
获取翻译历史（需认证）

#### DELETE /api/translate/history/:id
删除翻译历史（需认证）

### 用户认证接口

#### POST /api/auth/register
用户注册

**请求体**:
```json
{
  "username": "testuser",
  "password": "123456",
  "email": "test@example.com"
}
```

#### POST /api/auth/login
用户登录

**请求体**:
```json
{
  "username": "testuser",
  "password": "123456"
}
```

**响应**:
```json
{
  "code": 0,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

#### POST /api/auth/logout
用户登出

#### GET /api/auth/profile
获取用户信息（需认证）

## 核心特性说明

### 1. Redis 缓存

- **Key 格式**: `translate:{source_lang}:{target_lang}:{text_hash}`
- **TTL**: 24 小时
- **作用**: 避免重复翻译相同内容，提高响应速度

### 2. API 限流

- **未登录用户**: 20 次/分钟
- **已登录用户**: 200 次/分钟
- **实现**: Redis + 滑动窗口算法

### 3. JWT 认证

- **有效期**: 7 天（168 小时）
- **签名算法**: HS256
- **Token 传递**: Authorization Header (Bearer Token)

### 4. 自动语言检测

- 使用 LibreTranslate 的 auto 模式
- 自动识别源语言并返回 detected_lang

## 数据库表结构

### users 表
```sql
CREATE TABLE `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(50) NOT NULL UNIQUE,
  `password_hash` VARCHAR(255) NOT NULL,
  `email` VARCHAR(100),
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
);
```

### translation_histories 表
```sql
CREATE TABLE `translation_histories` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `source_text` TEXT NOT NULL,
  `translated_text` TEXT NOT NULL,
  `source_lang` VARCHAR(10) DEFAULT 'auto',
  `target_lang` VARCHAR(10) NOT NULL,
  `detected_lang` VARCHAR(10),
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`)
);
```

## 支持的语言

- 自动检测 (auto)
- 英语 (en)
- 中文 (zh)
- 日语 (ja)
- 韩语 (ko)
- 法语 (fr)
- 德语 (de)
- 西班牙语 (es)
- 俄语 (ru)
- 葡萄牙语 (pt)
- 意大利语 (it)
- 阿拉伯语 (ar)
- 泰语 (th)
- 越南语 (vi)

## 注意事项

### 安全
1. 生产环境必须修改 JWT Secret
2. 建议启用 HTTPS
3. 数据库密码不要硬编码在配置文件中

### 性能
1. Redis 缓存默认为 24 小时，可根据实际情况调整
2. 数据库表已添加必要索引
3. 连接池参数可根据服务器配置优化

### LibreTranslate API
1. 默认使用公共 API: https://libretranslate.com
2. 如有需要可以自建服务并修改配置
3. 公共 API 可能有速率限制，生产环境建议自建

## 故障排查

### 后端无法启动
1. 检查 MySQL 和 Redis 服务是否运行
2. 检查配置文件中的数据库连接信息
3. 查看日志输出定位具体错误

### 翻译失败
1. 检查网络连接（需要访问 LibreTranslate API）
2. 检查 LibreTranslate API 是否可用
3. 查看服务端日志

### 前端无法连接后端
1. 确认后端服务已启动（http://localhost:8080）
2. 检查 vite.config.js 中的代理配置
3. 清除浏览器缓存

## 下一步优化建议

1. **功能增强**
   - 添加语音朗读功能
   - 支持文本语言检测置信度显示
   - 添加收藏功能

2. **性能优化**
   - 实现批量翻译的并发处理
   - 添加 CDN 加速静态资源
   - 实现服务端负载均衡

3. **监控与日志**
   - 集成 Prometheus + Grafana 监控
   - 添加结构化日志
   - 实现分布式追踪

4. **安全加固**
   - 添加验证码防止暴力破解
   - 实现 Token 黑名单机制
   - 添加敏感词过滤

## 技术栈版本

- Go: 1.24
- Gin: v1.12.0
- GORM: v1.25.7
- Redis: v8.11.5
- Vue: 3.3.8
- Vite: 5.0.0
- Element Plus: 2.4.0
- Axios: 1.6.0

## License

MIT License
