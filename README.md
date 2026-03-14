# Web 翻译系统

一个基于 Go + Vue3 的现代化 Web 翻译系统。

## 技术栈

### 后端
- **Go 1.24**
- **Gin** - Web 框架
- **GORM** - ORM 库
- **MySQL** - 数据库
- **Redis** - 缓存
- **LibreTranslate** - 翻译 API

### 前端
- **Vue 3**
- **Vite**
- **Element Plus** - UI 组件库
- **Axios** - HTTP 客户端
- **Pinia** - 状态管理
- **Vue Router** - 路由

## 功能特性

✅ 中文翻译成任意语言  
✅ 自动识别源语言  
✅ 翻译历史记录  
✅ Redis 缓存翻译结果  
✅ API 限流保护  
✅ JWT 用户认证  
✅ 批量翻译支持  

## 项目结构

```
trans/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   └── main.go            # 应用入口
│   ├── config/                # 配置文件
│   ├── model/                 # 数据模型
│   │   ├── entity/           # 数据库实体
│   │   └── dto/              # 数据传输对象
│   ├── dao/                   # 数据访问层
│   ├── service/               # 业务逻辑层
│   ├── controller/            # 控制器层
│   ├── middleware/            # 中间件
│   ├── router/                # 路由配置
│   └── storage/               # 数据库脚本
│
└── frontend/                   # Vue3 前端
    ├── src/
    │   ├── api/               # API 接口
    │   ├── components/        # 组件
    │   ├── views/             # 页面
    │   ├── stores/            # 状态管理
    │   ├── router/            # 路由
    │   └── utils/             # 工具函数
    └── package.json
```

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 18+
- MySQL 5.7+
- Redis 6.0+

### 后端启动

1. 进入后端目录
```bash
cd backend
```

2. 修改配置文件 `config/config.yaml`
```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: your_password
  dbname: translator

redis:
  host: localhost
  port: 6379
```

3. 初始化数据库
```bash
mysql -u root -p < storage/init.sql
```

4. 安装依赖并运行
```bash
go mod tidy
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动

### 前端启动

1. 进入前端目录
```bash
cd frontend
```

2. 安装依赖
```bash
npm install
```

3. 启动开发服务器
```bash
npm run dev
```

应用将在 `http://localhost:3000` 打开

## API 接口

### 翻译相关

- `POST /api/translate` - 单次翻译
- `POST /api/translate/batch` - 批量翻译
- `GET /api/translate/history` - 获取翻译历史（需认证）
- `DELETE /api/translate/history/:id` - 删除翻译历史（需认证）

### 用户认证

- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 用户登出
- `GET /api/auth/profile` - 获取用户信息（需认证）

## 数据库设计

### users 表
- id: 主键
- username: 用户名（唯一）
- password_hash: 密码哈希
- email: 邮箱
- created_at: 创建时间
- updated_at: 更新时间

### translation_histories 表
- id: 主键
- user_id: 用户 ID（外键）
- source_text: 原文
- translated_text: 译文
- source_lang: 源语言
- target_lang: 目标语言
- detected_lang: 检测到的语言
- created_at: 创建时间

## 安全特性

- **JWT 认证**: Token 有效期 7 天
- **API 限流**: 
  - 未登录用户：20 次/分钟
  - 已登录用户：200 次/分钟
- **密码加密**: 使用 bcrypt 加密存储
- **CORS**: 支持跨域请求

## 性能优化

- **Redis 缓存**: 翻译结果缓存 24 小时
- **数据库索引**: 优化查询性能
- **连接池**: MySQL 和 Redis 连接池管理

## 注意事项

1. 首次使用需要配置 LibreTranslate API
2. 确保 MySQL 和 Redis 服务正常运行
3. 生产环境请修改 JWT 密钥
4. 建议配置 HTTPS

## License

MIT
