# 果漾AI 内容创作平台 - Code Wiki

## 1. 项目概述

**果漾AI** 是一个开源多模态AI内容创作平台，提供统一的大模型接口网关，支持 Google Gemini、火山引擎 Seedream/Seedance 等模型进行图像和视频生成。

**项目定位**：为用户提供一站式AI内容创作体验，包含图像生成、视频生成、提示词优化、灵感广场等核心功能。

**在线体验**: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)

***

## 2. 技术架构

### 2.1 技术栈

| 层级     | 技术                  | 版本要求  |
| ------ | ------------------- | ----- |
| 前端框架   | Vue 3               | 3.x   |
| 前端状态管理 | Pinia               | -     |
| 前端路由   | Vue Router          | -     |
| 前端构建工具 | Vite                | -     |
| 后端框架   | Go Gin              | 1.21+ |
| ORM    | GORM                | -     |
| 数据库    | MySQL               | 8.0+  |
| 认证     | JWT                 | -     |
| AI供应商  | Google Gemini, 火山引擎 | -     |
| 对象存储   | 阿里云 OSS             | -     |

### 2.2 系统架构图

```
┌─────────────────────────────────────────────────────────────────────┐
│                          用户层                                    │
│  ┌─────────────┐          ┌─────────────┐          ┌─────────────┐ │
│  │   前端应用   │          │  管理后台   │          │   外部API   │ │
│  │   (Vue 3)   │          │  (Vue 3)    │          │ (OAuth/支付)│ │
│  └──────┬──────┘          └──────┬──────┘          └──────┬──────┘ │
└─────────┼────────────────────────┼────────────────────────┼─────────┘
          │                        │                        │
┌─────────▼────────────────────────▼────────────────────────▼─────────┐
│                        API 网关层 (Gin)                            │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐  │
│  │  Auth API   │ │ Generate API│ │Inspiration API│ │ Admin API  │  │
│  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘  │
└──────────────────────────┬──────────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────────┐
│                        业务逻辑层                                   │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐  │
│  │    Auth     │ │  Provider   │ │   Storage   │ │   Payment   │  │
│  │   (JWT)     │ │ (AI模型适配) │ │   (OSS)     │ │  (支付集成) │  │
│  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘  │
└──────────────────────────┬──────────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────────┐
│                        数据层                                      │
│                    MySQL 数据库                                    │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │ Users | Generations | InspirationPosts | CreditTransactions│   │
│  └─────────────────────────────────────────────────────────────┘   │
└───────────────────────────────────────────────────────────────────┘
```

### 2.3 模块职责说明

| 模块                                                 | 职责         | 关键文件                        |
| -------------------------------------------------- | ---------- | --------------------------- |
| **api** | HTTP请求处理，路由管理 | `internal/api/*.go`      |            |                             |
| **auth**                                           | JWT认证、密码加密 | `internal/auth/auth.go`     |
| **config**                                         | 环境变量配置读取   | `internal/config/config.go` |
| **db**                                             | 数据库模型与操作   | `internal/db/db.go`         |
| **provider** | AI供应商适配器 | `internal/provider/*.go` |            |                             |
| **storage**                                        | OSS存储操作    | `internal/storage/oss.go`   |
| **email**                                          | SMTP邮件服务   | `internal/email/email.go`   |
| **payment** | 支付集成 | `internal/payment/*.go`       |            |                             |

***

## 3. 项目结构

```
xiaoye-ai-main/
├── frontend/                    # Vue 3 前端应用
│   ├── public/                  # 静态资源
│   │   ├── images/              # 图片资源
│   │   ├── robots.txt           # 搜索引擎配置
│   │   └── sitemap.xml          # 站点地图
│   ├── src/
│   │   ├── views/               # 页面组件
│   │   │   ├── Generate.vue     # 生成页面
│   │   │   ├── Inspiration.vue  # 灵感广场
│   │   │   ├── Account.vue      # 用户账户
│   │   │   └── Tools.vue        # 工具页面
│   │   ├── components/          # 可复用组件
│   │   │   ├── AuthModal.vue    # 登录注册弹窗
│   │   │   ├── ComposerBar.vue  # 创作工具栏
│   │   │   └── ImageEditor.vue  # 图片编辑器
│   │   ├── composables/         # 组合式API
│   │   │   ├── useGenerate.js   # 生成相关逻辑
│   │   │   └── useInspiration.js # 灵感广场逻辑
│   │   ├── stores/              # Pinia状态管理
│   │   │   ├── user.js          # 用户状态
│   │   │   ├── generation.js    # 生成状态
│   │   │   └── locale.js        # 国际化状态
│   │   ├── locales/             # 国际化资源
│   │   │   ├── en.json          # 英文
│   │   │   └── zh.json          # 中文
│   │   ├── router/              # 路由配置
│   │   ├── App.vue              # 根组件
│   │   ├── main.js              # 入口文件
│   │   └── style.css            # 全局样式
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
├── frontend-admin/              # 管理后台（独立构建）
│   ├── src/
│   │   ├── components/
│   │   │   └── AdminReviewPage.vue # 审核页面
│   │   └── composables/
│   │       └── useAdminInspiration.js
│   └── package.json
├── backend/                     # Go后端服务
│   ├── cmd/                     # CLI工具
│   │   ├── keygen/              # 密钥生成工具
│   │   └── import_inspiration_full_json/ # 数据导入工具
│   ├── internal/
│   │   ├── api/                 # HTTP处理器
│   │   │   ├── admin/           # 管理后台API
│   │   │   ├── auth_handlers.go # 认证相关
│   │   │   ├── generate_handlers.go # 生成相关
│   │   │   ├── inspiration_handlers.go # 灵感广场
│   │   │   ├── generation_handlers.go # 生成历史
│   │   │   ├── middleware.go    # 中间件
│   │   │   └── types.go         # 类型定义
│   │   ├── auth/                # JWT认证
│   │   ├── config/              # 配置管理
│   │   ├── db/                  # 数据库模型
│   │   ├── email/               # 邮件服务
│   │   ├── payment/             # 支付集成
│   │   ├── provider/            # AI供应商适配器
│   │   │   ├── interface.go     # 接口定义
│   │   │   ├── gemini.go        # Google Gemini
│   │   │   ├── volcengine.go    # 火山引擎
│   │   │   └── video_interface.go # 视频接口
│   │   └── storage/             # OSS存储
│   ├── migrations/              # SQL迁移脚本
│   ├── .env.example             # 环境变量示例
│   ├── go.mod                   # Go依赖
│   ├── go.sum
│   └── main.go                  # 入口文件
├── docs/                        # 文档资源
├── LICENSE
└── README.md
```

***

## 4. 核心模块详解

### 4.1 后端入口与路由

**入口文件**: [backend/main.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/main.go)

```go
// 服务启动流程
1. 加载环境变量 (.env)
2. 初始化认证密钥 (auth.InitSecretKey())
3. 初始化数据库连接 (db.InitDB())
4. 初始化邮件服务 (email.InitEmail())
5. 初始化OSS存储 (storage.InitOSS())
6. 启动后台Worker (视频任务轮询、验证码清理、生成记录清理)
7. 配置CORS
8. 注册API路由
```

**路由结构**:

| 路由前缀                  | 功能     | 认证要求        |
| --------------------- | ------ | ----------- |
| `/api/pricing`        | 获取定价信息 | 公开          |
| `/api/models`         | 获取可用模型 | 公开          |
| `/api/auth/*`         | 认证接口   | 公开          |
| `/api/user/*`         | 用户相关   | JWT         |
| `/api/generate`       | 统一生成接口 | JWT         |
| `/api/inspirations/*` | 灵感广场   | 部分公开        |
| `/api/generations/*`  | 生成历史   | JWT         |
| `/api/admin/*`        | 管理后台   | Admin Token |

### 4.2 数据库模型

**核心模型定义**: [backend/internal/db/db.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/db/db.go)

| 模型                    | 说明    | 关键字段                              |
| --------------------- | ----- | --------------------------------- |
| **User**              | 用户信息  | ID, Email, Credits, InviteCode    |
| **Generation**        | 生成记录  | Prompt, Type, Status, Images      |
| **InspirationPost**   | 灵感帖子  | ShareID, Title, Prompt, MediaURLs |
| **CreditTransaction** | 钻石流水  | UserID, Delta, Type, BalanceAfter |
| **License**           | 密钥许可证 | ID, Balance, Status, RedeemedBy   |
| **InspirationLike**   | 点赞记录  | UserID, PostID                    |

**User 模型结构**:

```go
type User struct {
    ID              uint64     // 用户ID
    Email           string     // 邮箱
    PasswordHash    string     // 密码哈希
    Nickname        string     // 昵称
    Credits         int        // 可用钻石
    TotalRedeemed   int        // 累计兑换钻石
    UsageCount      int        // 使用次数
    InviteCode      string     // 邀请码
    InvitedBy       *uint64    // 邀请人ID
    CheckinStreak   int        // 连续签到天数
    LastCheckinDate *time.Time // 最后签到日期
}
```

### 4.2.1 遗漏的数据库表结构

#### API日志表 `api_logs`

| 字段名          | 类型           | 约束              | 说明       |
| ------------ | ------------ | --------------- | -------- |
| id           | BIGINT       | PRIMARY KEY     | 日志ID     |
| user_id      | VARCHAR(255) | INDEX           | 用户ID     |
| endpoint     | VARCHAR(255) | -               | API端点    |
| request_body | LONGTEXT     | -               | 请求体      |
| response_body | LONGTEXT    | -               | 响应体      |
| response_code | INT         | -               | HTTP响应码  |
| duration_ms  | INT          | -               | 耗时(毫秒)   |
| created_at   | DATETIME     | INDEX           | 创建时间     |

#### 图片记录表 `image_records` (遗留表)

| 字段名           | 类型           | 约束              | 说明           |
| ------------- | ------------ | --------------- | ------------ |
| id            | BIGINT       | PRIMARY KEY     | 记录ID         |
| license_id    | VARCHAR(255) | INDEX           | 许可证ID        |
| prompt        | LONGTEXT     | -               | 提示词          |
| mode          | VARCHAR(50)  | INDEX           | 模式           |
| model_id      | VARCHAR(100) | INDEX           | 模型ID         |
| image_size    | VARCHAR(50)  | -               | 图片尺寸         |
| input_images  | TEXT         | -               | 输入图片(JSON)   |
| output_images | TEXT         | -               | 输出图片(JSON)   |
| output_count  | INT          | DEFAULT 1       | 输出数量         |
| credits_spent | INT          | -               | 消耗积分         |
| status        | VARCHAR(50)  | -               | 状态           |
| error_message | TEXT         | -               | 错误信息         |
| created_at    | DATETIME     | INDEX           | 创建时间         |

> 注：此表为遗留表，用于兼容旧版功能。

#### 图片模板表 `image_templates`

| 字段名           | 类型           | 约束              | 说明      |
| ------------- | ------------ | --------------- | ------- |
| id            | BIGINT       | PRIMARY KEY     | 模板ID    |
| name          | VARCHAR(100) | -               | 模板名称    |
| icon          | VARCHAR(10)  | -               | 模板图标    |
| description   | VARCHAR(255) | -               | 模板描述    |
| prompt        | LONGTEXT     | -               | 模板提示词   |
| preview_image | LONGTEXT     | -               | 预览图片URL |
| before_image  | LONGTEXT     | -               | 前置图片URL |
| is_active     | BOOLEAN      | DEFAULT true    | 是否启用    |
| sort_order    | INT          | DEFAULT 0       | 排序顺序    |
| created_at    | DATETIME     | -               | 创建时间    |
| updated_at    | DATETIME     | -               | 更新时间    |

### 4.3 认证模块

**认证服务**: [backend/internal/auth/auth.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/auth/auth.go)

**核心功能**:

| 函数                     | 说明       | 返回值                   |
| ---------------------- | -------- | --------------------- |
| `InitSecretKey()`      | 初始化JWT密钥 | -                     |
| `GenerateUserToken()`  | 生成用户登录令牌 | token string, error   |
| `ValidateUserToken()`  | 验证用户令牌   | *UserClaims, error    |
| `GenerateLicenseKey()` | 生成许可证密钥  | token string, error   |
| `ValidateLicenseKey()` | 验证许可证密钥  | *LicenseClaims, error |
| `HashPassword()`       | 密码哈希     | hash string, error    |
| `CheckPassword()`      | 验证密码     | bool                  |

**JWT Token结构**:

```go
// 用户认证Claims
type UserClaims struct {
    UserID uint64 `json:"user_id"`
    Email  string `json:"email"`
    jwt.RegisteredClaims
}

// 许可证Claims
type LicenseClaims struct {
    ID      string `json:"id"`
    Credits int    `json:"credits"`
    jwt.RegisteredClaims
}
```

### 4.4 AI供应商适配器

**接口定义**: [backend/internal/provider/interface.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/provider/interface.go)

**核心接口**:

```go
// 图像生成器接口
type ImageGenerator interface {
    GenerateImage(prompt string, opts ImageOptions) (*ImageResult, error)
    Name() string
    ID() string
    Provider() string
    IsAvailable() bool
}

// 多图生成器接口（电商中心）
type MultiImageGenerator interface {
    ImageGenerator
    GenerateMultiImage(prompt string, inputImages []string, outputCount int, opts ImageOptions) (*MultiImageResult, error)
    SupportsMultiImage() bool
}
```

**已支持的AI模型**:

| 模型ID                             | 名称             | 供应商           |
| -------------------------------- | -------------- | ------------- |
| `gemini-3-pro-image-preview`     | Nanobanana Pro | Google Gemini |
| `gemini-3.1-flash-image-preview` | Nanobanana 2   | Google Gemini |
| `doubao-seedream-4-5`            | Seedream 4.5   | 火山引擎          |

**Gemini实现示例**: [backend/internal/provider/gemini.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/provider/gemini.go)

### 4.5 生成接口

**统一生成接口**: [backend/internal/api/generate_handlers.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/api/generate_handlers.go)

**生成流程**:

```
POST /api/generate
    │
    ├─ 验证用户身份
    ├─ 根据 type 路由:
    │   ├─ "image"    → handleUnifiedImageGenerate()
    │   ├─ "video"    → handleUnifiedVideoGenerate()
    │   └─ "ecommerce"→ handleUnifiedEcommerceGenerate()
    │
    ├─ 检查钻石余额
    ├─ 扣除钻石（事务）
    ├─ 创建生成记录
    └─ 异步执行生成任务
        ├─ 下载参考图片
        ├─ 调用AI供应商API
        ├─ 上传结果到OSS
        └─ 更新生成记录状态
```

**请求参数**:

```go
type UnifiedGenerateRequest struct {
    Type    string                 // image/video/ecommerce
    Model   string                 // 模型ID
    Prompt  string                 // 提示词
    Images  []string               // 参考图片URL
    Mask    string                 // 局部重绘遮罩
    Params  map[string]interface{} // 额外参数
}
```

### 4.6 灵感广场

**灵感广场API**: [backend/internal/api/inspiration_handlers.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/api/inspiration_handlers.go)

**核心功能**:

| API                                | 方法   | 说明       |
| ---------------------------------- | ---- | -------- |
| `/api/inspirations`                | GET  | 列出公开灵感帖子 |
| `/api/inspirations/:shareID`       | GET  | 获取单个帖子详情 |
| `/api/inspirations/:shareID/like`  | POST | 点赞帖子     |
| `/api/inspirations/:shareID/remix` | POST | 标记Remix  |
| `/api/inspirations/publish`        | POST | 发布新帖子    |
| `/api/inspirations/mine`           | GET  | 获取我的帖子   |

**帖子发布流程**:

```
1. 验证用户身份
2. 验证帖子内容（标题、描述、图片/视频）
3. 清理和规范化标签
4. 应用审核快照（自动审核或待审核）
5. 创建帖子记录（带唯一ShareID）
6. 同步标签关联
7. 记录审核日志
```

***

## 5. 前端状态管理

### 5.1 用户状态

**用户Store**: [frontend/src/stores/user.js](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/frontend/src/stores/user.js)

**状态字段**:

| 字段                      | 类型      | 说明       |
| ----------------------- | ------- | -------- |
| `isLoggedIn`            | boolean | 是否已登录    |
| `currentUser`           | object  | 当前用户信息   |
| `token`                 | string  | JWT令牌    |
| `showAuthModal`         | boolean | 是否显示登录弹窗 |
| `showRedeemModal`       | boolean | 是否显示兑换弹窗 |
| `dailyCheckinAvailable` | boolean | 是否可签到    |
| `checkinStreak`         | number  | 连续签到天数   |

**计算属性**:

| 属性                  | 说明                         |
| ------------------- | -------------------------- |
| `userCredits`       | 用户钻石余额                     |
| `userNickname`      | 用户昵称（优先显示nickname，否则用邮箱前缀） |
| `userAvatar`        | 用户头像（昵称首字母）                |
| `inviteCode`        | 邀请码                        |
| `nextCheckinReward` | 下次签到奖励                     |

**核心方法**:

| 方法                          | 说明                      |
| --------------------------- | ----------------------- |
| `init()`                    | 初始化，从localStorage恢复登录状态 |
| `fetchUserInfo()`           | 获取最新用户信息                |
| `loginSuccess(user, token)` | 登录成功处理                  |
| `logout()`                  | 退出登录                    |
| `dailyCheckin()`            | 每日签到                    |
| `bindEmail(email, code)`    | 绑定邮箱                    |

***

## 6. 配置与运行

### 6.1 环境变量配置

**配置文件**: `backend/.env`（参考 `backend/.env.example`）

**必填配置**:

| 变量               | 说明                    |
| ---------------- | --------------------- |
| `DB_USER`        | MySQL用户名              |
| `DB_PASSWORD`    | MySQL密码               |
| `DB_NAME`        | MySQL数据库名             |
| `JWT_SECRET`     | JWT签名密钥               |
| `GOOGLE_API_KEY` | Google Gemini API Key |

**可选配置**:

| 变量                  | 说明               | 默认值                 |
| ------------------- | ---------------- | ------------------- |
| `DB_HOST`           | MySQL主机          | localhost           |
| `DB_PORT`           | MySQL端口          | 3306                |
| `PORT`              | 后端服务端口           | 8092                |
| `ARK_API_KEY`       | 火山引擎API Key      | -                   |
| `DEEPSEEK_API_KEY`  | DeepSeek API Key | -                   |
| `OSS_ENDPOINT`      | 阿里云OSS Endpoint  | -                   |
| `OSS_ACCESS_KEY_ID` | OSS Access Key   | -                   |
| `OSS_BUCKET_NAME`   | OSS存储桶名          | -                   |
| `SMTP_HOST`         | SMTP服务器地址        | -                   |
| `ADMIN_TOKEN`       | 管理后台认证Token      | -                   |
| `CORS_ORIGINS`      | CORS允许来源         | localhost:5173,5174 |

### 6.2 启动方式

**后端启动**:

```bash
cd backend
cp .env.example .env
# 编辑 .env 填入配置
go run main.go
# 服务启动于 http://localhost:8092
```

**前端启动**:

```bash
cd frontend
npm install
npm run dev
# 服务启动于 http://localhost:5173
```

**管理后台启动**:

```bash
cd frontend-admin
npm install
npm run dev
# 服务启动于 http://localhost:5174
```

### 6.3 生产构建

```bash
# 前端构建
cd frontend && npm run build
# 产物: frontend/dist/

# 管理后台构建
cd frontend-admin && npm run build
# 产物: frontend-admin/dist/

# 后端构建
cd backend && go build -o server main.go
```

### 6.4 Nginx配置示例

```nginx
server {
    listen 443 ssl;
    server_name your-domain.com;

    # 前端
    location / {
        root /path/to/frontend/dist;
        try_files $uri $uri/ /index.html;
    }

    # 管理后台
    location /admin/ {
        root /path/to/frontend-admin/dist;
        try_files $uri $uri/ /index.html;
    }

    # 后端API
    location /api/ {
        proxy_pass http://127.0.0.1:8092;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

***

## 7. 核心业务流程

### 7.1 用户注册流程

```
用户输入邮箱 → 发送验证码 → 验证验证码 → 创建用户 → 赠送钻石 → 记录邀请关系 → 发送欢迎通知 → 返回JWT
```

**注册奖励**:

* 新用户注册获得 **10钻石**

* 邀请人获得 **10钻石/人**（上限500钻石）

### 7.2 图像生成流程

```
用户请求 → 验证身份 → 检查钻石 → 扣除钻石 → 创建记录 → 异步生成 → 上传结果 → 更新状态
```

**钻石消耗**:

* 标准生成：根据模型和分辨率计算

* 失败自动退款

### 7.3 每日签到流程

```
检查是否已签到 → 获取连续签到天数 → 计算奖励 → 更新钻石和签到记录 → 记录流水
```

**签到奖励规则**:

| 连续天数  | 奖励钻石 |
| ----- | ---- |
| Day 1 | 5    |
| Day 2 | 6    |
| Day 3 | 7    |
| Day 4 | 8    |
| Day 5 | 9    |
| Day 6 | 10   |
| Day 7 | 15   |

***

## 8. 数据库迁移

**迁移机制**: [backend/internal/db/db.go](file:///C:/Users/Administrator/Desktop/xiaoye-ai-main/xiaoye-ai-main/backend/internal/db/db.go)

**迁移流程**:

```
1. 检查 schema_migrations 表是否存在，不存在则创建
2. 扫描 migrations/ 目录下的 .sql 文件
3. 按文件名排序（数字前缀）
4. 跳过已应用的迁移
5. 逐文件执行SQL脚本
6. 成功后记录到 schema_migrations
```

**迁移文件命名规则**: `{序号}_{描述}.sql`

示例: `001_add_user_system.sql`, `002_add_invitation_system.sql`

***

## 9. 后台Worker

**后台任务**:

| Worker                       | 功能           | 执行频率 |
| ---------------------------- | ------------ | ---- |
| `StartVideoTaskPoller()`     | 轮询视频生成任务状态   | -    |
| `StartVerificationCleanup()` | 清理过期/已使用的验证码 | 每小时  |
| `StartGenerationCleanup()`   | 清理旧生成记录      | -    |

***

## 10. API端点汇总

### 10.1 认证接口

| 端点                                 | 方法   | 说明               |
| ---------------------------------- | ---- | ---------------- |
| `/api/auth/send-code`              | POST | 发送验证码            |
| `/api/auth/register`               | POST | 用户注册             |
| `/api/auth/login`                  | POST | 邮箱登录             |
| `/api/auth/reset-password`         | POST | 重置密码             |
| `/api/auth/oauth/linuxdo`          | GET  | Linux.do OAuth授权 |
| `/api/auth/oauth/linuxdo/callback` | POST | OAuth回调          |

### 10.2 用户接口

| 端点                               | 方法   | 说明       |
| -------------------------------- | ---- | -------- |
| `/api/user/me`                   | GET  | 获取当前用户信息 |
| `/api/user/redeem`               | POST | 兑换密钥     |
| `/api/user/daily-checkin`        | POST | 每日签到     |
| `/api/user/invitations`          | GET  | 获取邀请记录   |
| `/api/user/credits/transactions` | GET  | 获取钻石流水   |
| `/api/user/bind-email`           | POST | 绑定邮箱     |
| `/api/user/notifications`        | GET  | 获取通知列表   |

### 10.3 生成接口

| 端点                          | 方法   | 说明     |
| --------------------------- | ---- | ------ |
| `/api/generate`             | POST | 统一生成接口 |
| `/api/prompt/optimize`      | POST | 提示词优化  |
| `/api/tools/reverse-prompt` | POST | 反向提示词  |
| `/api/models`               | GET  | 获取可用模型 |
| `/api/pricing`              | GET  | 获取定价信息 |

### 10.4 生成历史

| 端点                           | 方法     | 说明       |
| ---------------------------- | ------ | -------- |
| `/api/generations`           | GET    | 列出我的生成记录 |
| `/api/generations/:id`       | GET    | 获取单个记录   |
| `/api/generations/:id`       | PUT    | 更新记录     |
| `/api/generations/:id/share` | POST   | 分享到灵感广场  |
| `/api/generations/:id/share` | DELETE | 取消分享     |
| `/api/generations/:id`       | DELETE | 删除记录     |

### 10.5 灵感广场

| 端点                                 | 方法     | 说明       |
| ---------------------------------- | ------ | -------- |
| `/api/inspirations`                | GET    | 列出公开帖子   |
| `/api/inspirations/liked`          | GET    | 列出我点赞的帖子 |
| `/api/inspirations/mine`           | GET    | 列出我的帖子   |
| `/api/inspirations/:shareID`       | GET    | 获取帖子详情   |
| `/api/inspirations/:shareID/like`  | POST   | 点赞       |
| `/api/inspirations/:shareID/like`  | DELETE | 取消点赞     |
| `/api/inspirations/:shareID/remix` | POST   | 标记Remix  |
| `/api/inspirations/publish`        | POST   | 发布帖子     |
| `/api/inspiration-tags`            | GET    | 获取标签列表   |

### 10.6 管理后台

| 端点                                   | 方法   | 说明      |
| ------------------------------------ | ---- | ------- |
| `/api/admin/inspirations`            | GET  | 获取待审核帖子 |
| `/api/admin/inspirations/:id/review` | POST | 审核帖子    |

***

## 11. 安全注意事项

### 11.1 JWT安全

* Token有效期：7天

* 使用HS256签名算法

* 密钥通过环境变量配置，不硬编码

### 11.2 密码安全

* 使用bcrypt算法（cost=14）

* 密码最小长度：6位

* 密码哈希不返回给前端

### 11.3 SQL注入防护

* 使用GORM的参数化查询

* 避免拼接SQL语句

### 11.4 权限控制

* 用户只能访问自己的资源

* 管理后台需要独立的ADMIN_TOKEN

* API调用频率限制（验证码1分钟1次）

***

## 12. 许可证

本项目基于 **AGPL-3.0** 协议开源。

> **注意**: 如果将修改后的版本部署为网络服务，必须向该服务的用户公开源代码。

