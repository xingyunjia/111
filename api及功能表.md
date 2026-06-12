# 果漾AI 后端功能分析文档

## 一、项目概述

**果漾AI** 是一个开源多模态AI内容创作平台，提供统一的大模型接口网关，支持 Google Gemini、火山引擎 Seedream/Seedance 等模型进行图像和视频生成。

**项目定位**：为用户提供一站式AI内容创作体验，包含图像生成、视频生成、提示词优化、灵感广场等核心功能。

**在线体验**: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)

**技术栈**:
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

---

## 二、目录结构概览

```
backend/internal/
├── api/                    # API处理层
│   ├── admin/              # 管理员接口
│   │   ├── user_handlers.go
│   │   ├── inspiration_handlers.go
│   │   ├── middleware.go
│   │   └── types.go
│   ├── auth_handlers.go     # 用户认证
│   ├── generate_handlers.go # 统一生成接口
│   ├── generation_handlers.go # 生成记录管理
│   ├── inspiration_handlers.go # 灵感广场
│   ├── video_handlers.go    # 视频任务轮询
│   ├── payment_handlers.go  # 支付处理
│   ├── model_handlers.go    # 模型管理
│   ├── notification_handlers.go # 通知管理
│   ├── oauth_handlers.go    # OAuth认证
│   ├── pricing.go           # 定价策略
│   ├── prompt_optimize_handlers.go # 提示词优化
│   ├── resource_handlers.go # 资源管理
│   ├── reverse_prompt_handlers.go # 反向提示词
│   ├── ecommerce_handlers.go # 电商功能
│   ├── types.go             # 数据类型定义
│   ├── utils.go             # 工具函数
│   └── middleware.go        # 中间件
├── auth/                    # 认证服务
│   └── auth.go
├── config/                  # 配置管理
│   └── config.go
├── db/                      # 数据库模型
│   └── db.go
├── email/                   # 邮件服务
│   └── email.go
├── payment/                 # 支付服务
│   ├── linuxdo_credit.go
│   └── provider.go
├── provider/                # AI服务商接口
│   ├── interface.go
│   ├── video_interface.go
│   ├── volcengine.go
│   ├── volcengine_video.go
│   ├── dashscope_video.go
│   ├── gemini.go
│   └── google_video.go
└── storage/                 # 存储服务
    └── oss.go
```

---

## 三、API功能模块详细分析

### 3.1 用户认证模块 (`auth_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                             | 功能描述              | 涉及表                                                                        |
| ------ | ------ | -------------------------------- | ----------------- | -------------------------------------------------------------------------- |
| 发送验证码  | POST   | `/api/send-code`                 | 发送注册/登录/重置密码验证码   | `email_verifications`                                                      |
| 用户注册   | POST   | `/api/register`                  | 新用户注册，赠送10钻石      | `users`, `credit_transactions`, `invitation_records`, `user_notifications` |
| 密码重置   | POST   | `/api/reset-password`            | 通过验证码重置密码         | `users`, `email_verifications`                                             |
| 邮箱登录   | POST   | `/api/login`                     | 支持密码或验证码登录        | `users`                                                                    |
| 密钥兑换   | POST   | `/api/redeem-key`                | 兑换许可证密钥获取钻石       | `users`, `licenses`, `credit_transactions`                                 |
| 获取用户信息 | GET    | `/api/user/me`                   | 获取当前登录用户信息        | `users`                                                                    |
| 获取邀请记录 | GET    | `/api/user/invitations`          | 获取用户邀请记录和奖励       | `users`, `invitation_records`                                              |
| 获取钻石流水 | GET    | `/api/user/credits/transactions` | 查询钻石变动记录          | `credit_transactions`                                                      |
| 每日签到   | POST   | `/api/user/checkin`              | 每日签到领取钻石，连续签到奖励递增 | `users`, `credit_transactions`                                             |
| 绑定邮箱   | POST   | `/api/user/bind-email`           | OAuth用户绑定邮箱       | `users`, `email_verifications`                                             |

### 3.2 OAuth认证模块 (`oauth_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                                | 功能描述              | 涉及表    |
| ------ | ------ | ----------------------------------- | ----------------- | ------ |
| Linux.do授权 | GET    | `/api/auth/oauth/linuxdo`           | 跳转到Linux.do授权页面    | `users` |
| OAuth回调  | POST   | `/api/auth/oauth/linuxdo/callback`  | 处理OAuth回调，完成登录   | `users` |

### 3.3 AI生成模块 (`generate_handlers.go`)

| 功能名称 | HTTP方法 | 接口路径                             | 功能描述             | 涉及表                                           |
| ---- | ------ | -------------------------------- | ---------------- | --------------------------------------------- |
| 图片生成 | POST   | `/api/generate` (type=image)     | 文本生成图片、图片编辑、局部重绘 | `users`, `generations`, `credit_transactions` |
| 视频生成 | POST   | `/api/generate` (type=video)     | 文本生成视频，支持首尾帧控制   | `users`, `generations`, `credit_transactions` |
| 电商组图 | POST   | `/api/generate` (type=ecommerce) | 生成商品组图，支持5-15张输出 | `users`, `generations`, `credit_transactions` |

### 3.4 提示词优化模块 (`prompt_optimize_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                  | 功能描述          | 涉及表 |
| ------ | ------ | --------------------- | ------------- | ---- |
| 提示词优化 | POST   | `/api/prompt/optimize` | 优化提示词，提升生成质量 | -    |

### 3.5 反向提示词模块 (`reverse_prompt_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                     | 功能描述          | 涉及表 |
| ------ | ------ | ------------------------ | ------------- | ---- |
| 反向提示词 | POST   | `/api/tools/reverse-prompt` | 从图片提取提示词    | -    |

### 3.6 生成记录管理模块 (`generation_handlers.go`)

| 功能名称     | HTTP方法 | 接口路径                   | 功能描述           | 涉及表                                |
| -------- | ------ | ---------------------- | -------------- | ---------------------------------- |
| 获取生成记录列表 | GET    | `/api/generations`     | 查询用户的生成历史记录    | `generations`, `inspiration_posts` |
| 获取单条生成记录 | GET    | `/api/generations/:id` | 获取单个生成记录详情     | `generations`                      |
| 更新生成记录   | PUT    | `/api/generations/:id` | 更新生成记录（状态、收藏等） | `generations`                      |
| 删除生成记录   | DELETE | `/api/generations/:id` | 删除用户的生成记录      | `generations`                      |

### 3.7 灵感广场模块 (`inspiration_handlers.go`)

| 功能名称     | HTTP方法 | 接口路径                                    | 功能描述           | 涉及表                                                                                            |
| -------- | ------ | --------------------------------------- | -------------- | ---------------------------------------------------------------------------------------------- |
| 分享生成结果   | POST   | `/api/inspiration/share/:id`            | 将生成结果分享到灵感广场   | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags`, `inspiration_review_logs`    |
| 发布灵感     | POST   | `/api/inspiration/publish`              | 从生成记录或上传发布灵感   | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags`                               |
| 获取灵感列表   | GET    | `/api/inspirations`                     | 获取公开灵感列表（支持筛选） | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags` |
| 获取我点赞的灵感 | GET    | `/api/inspirations/liked`               | 获取当前用户点赞的灵感    | `inspiration_posts`, `inspiration_likes`, `users`                                              |
| 获取我的灵感   | GET    | `/api/inspirations/mine`                | 获取当前用户发布的灵感    | `inspiration_posts`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags`          |
| 获取单条灵感   | GET    | `/api/inspiration/:shareID`             | 获取单条公开灵感详情     | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags`                     |
| 获取点赞状态   | GET    | `/api/inspiration/:shareID/like-status` | 查询当前用户是否点赞该灵感  | `inspiration_posts`, `inspiration_likes`                                                       |
| 点赞灵感     | POST   | `/api/inspiration/:shareID/like`        | 点赞一条灵感         | `inspiration_posts`, `inspiration_likes`                                                       |
| 取消点赞     | POST   | `/api/inspiration/:shareID/unlike`      | 取消对灵感的点赞       | `inspiration_posts`, `inspiration_likes`                                                       |
| 取消分享     | POST   | `/api/inspiration/unshare/:id`          | 取消分享生成记录       | `inspiration_posts`                                                                            |
| 标记Remix  | POST   | `/api/inspiration/:shareID/remix`       | 记录灵感被Remix的次数  | `inspiration_posts`                                                                            |
| 获取标签列表   | GET    | `/api/inspiration/tags`                 | 获取可用标签列表       | `inspiration_tags`                                                                             |

### 3.8 视频任务轮询模块 (`video_handlers.go`)

| 功能名称     | 触发方式      | 功能描述                     | 涉及表                                  |
| -------- | --------- | ------------------------ | ------------------------------------ |
| 视频任务状态轮询 | 定时任务(10秒) | 扫描未完成的视频任务，查询服务商状态，更新数据库 | `generations`                        |
| 任务超时处理   | 轮询中检测     | 超过30分钟未完成的任务标记为失败并退还钻石   | `generations`, `credit_transactions` |

### 3.9 模型管理模块 (`model_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径       | 功能描述       | 涉及表 |
| ------ | ------ | ---------- | ---------- | ---- |
| 获取模型列表 | GET    | `/api/models` | 获取可用AI模型列表 | -    |

### 3.10 定价模块 (`pricing.go`)

| 功能名称     | HTTP方法 | 接口路径        | 功能描述       | 涉及表 |
| -------- | ------ | ----------- | ---------- | ---- |
| 获取定价信息 | GET    | `/api/pricing` | 获取服务定价信息 | -    |

### 3.11 通知管理模块 (`notification_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                  | 功能描述       | 涉及表                  |
| ------ | ------ | --------------------- | ---------- | -------------------- |
| 获取通知列表 | GET    | `/api/user/notifications` | 获取用户通知列表 | `user_notifications` |

### 3.12 支付模块 (`payment_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                                | 功能描述             | 涉及表                                              |
| ------ | ------ | ----------------------------------- | ---------------- | ------------------------------------------------ |
| 创建支付订单 | POST   | `/api/user/payment/create`          | 创建Linux.do积分支付订单 | `payment_orders`                                 |
| 支付回调处理 | GET    | `/api/payment/notify/linuxdo`       | 处理支付回调，完成订单      | `payment_orders`, `users`, `credit_transactions` |
| 查询订单状态 | GET    | `/api/user/payment/status/:orderNo` | 查询订单支付状态         | `payment_orders`                                 |
| 获取订单列表 | GET    | `/api/user/payment/orders`          | 获取用户的支付订单列表      | `payment_orders`                                 |

### 3.13 管理员模块 (`admin/`)

#### 用户管理 (`admin/user_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                   | 功能描述            | 涉及表                            |
| ------ | ------ | ---------------------- | --------------- | ------------------------------ |
| 获取用户列表 | GET    | `/api/admin/users`     | 分页查询用户列表，支持搜索筛选 | `users`                        |
| 更新用户信息 | PUT    | `/api/admin/users/:id` | 更新用户状态、昵称、钻石余额  | `users`, `credit_transactions` |

#### 灵感管理 (`admin/inspiration_handlers.go`)

| 功能名称     | HTTP方法 | 接口路径                                 | 功能描述          | 涉及表                                            |
| -------- | ------ | ------------------------------------ | ------------- | ---------------------------------------------- |
| 获取灵感审核列表 | GET    | `/api/admin/inspirations`            | 管理员查看灵感列表进行审核 | `inspiration_posts`, `users`                   |
| 审核灵感     | PUT    | `/api/admin/inspirations/:id/review` | 审核灵感（通过/拒绝）   | `inspiration_posts`, `inspiration_review_logs` |

---

## 四、AI供应商适配器

### 4.1 核心接口定义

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

### 4.2 已支持的AI模型

| 模型ID                             | 名称             | 供应商           |
| -------------------------------- | -------------- | ------------- |
| `gemini-3-pro-image-preview`     | Nanobanana Pro | Google Gemini |
| `gemini-3.1-flash-image-preview` | Nanobanana 2   | Google Gemini |
| `doubao-seedream-4-5`            | Seedream 4.5   | 火山引擎          |
| `doubao-seedance-1-5-pro-251215` | Seedance       | 火山引擎          |

---

## 五、数据库表结构详解

### 5.1 用户表 `users`

| 字段名               | 类型           | 约束               | 说明                |
| ----------------- | ------------ | ---------------- | ----------------- |
| id                | BIGINT       | PRIMARY KEY      | 用户ID              |
| email             | VARCHAR(255) | UNIQUE           | 邮箱地址              |
| password_hash     | VARCHAR(255) | -                | 密码哈希              |
| linuxdo_id        | VARCHAR(100) | UNIQUE           | Linux.do OAuth ID |
| nickname          | VARCHAR(100) | -                | 用户昵称              |
| avatar            | VARCHAR(500) | -                | 头像URL             |
| credits           | INT          | DEFAULT 0        | 可用钻石余额            |
| total_redeemed    | INT          | DEFAULT 0        | 累计兑换钻石            |
| usage_count       | INT          | DEFAULT 0        | 使用次数              |
| status            | VARCHAR(20)  | DEFAULT 'active' | 用户状态              |
| email_verified    | BOOLEAN      | DEFAULT false    | 邮箱是否验证            |
| invite_code       | VARCHAR(20)  | UNIQUE           | 邀请码               |
| invited_by        | BIGINT       | NULL             | 邀请人ID             |
| invite_count      | INT          | DEFAULT 0        | 邀请人数              |
| checkin_streak    | INT          | DEFAULT 0        | 连续签到天数            |
| last_checkin_date | DATE         | NULL             | 最后签到日期            |
| last_login_at     | DATETIME     | NULL             | 最后登录时间            |
| created_at        | DATETIME     | -                | 创建时间              |
| updated_at        | DATETIME     | -                | 更新时间              |

### 5.2 许可证表 `licenses`

| 字段名          | 类型          | 约束               | 说明                           |
| ------------ | ----------- | ---------------- | ---------------------------- |
| id           | VARCHAR(36) | PRIMARY KEY      | License ID                   |
| balance      | INT         | DEFAULT 0        | 剩余钻石                         |
| status       | VARCHAR(20) | DEFAULT 'active' | 状态(active/disabled/redeemed) |
| expires_at   | DATETIME    | NULL             | 过期时间                         |
| usage_count  | INT         | DEFAULT 0        | 使用次数                         |
| redeemed_by  | BIGINT      | NULL             | 兑换用户ID                       |
| redeemed_at  | DATETIME    | NULL             | 兑换时间                         |
| original_key | TEXT        | -                | 原始密钥                         |
| created_at   | DATETIME    | -                | 创建时间                         |
| updated_at   | DATETIME    | -                | 更新时间                         |

### 5.3 邮箱验证表 `email_verifications`

| 字段名        | 类型           | 约束            | 说明                            |
| ---------- | ------------ | ------------- | ----------------------------- |
| id         | BIGINT       | PRIMARY KEY   | 记录ID                          |
| email      | VARCHAR(255) | INDEX         | 邮箱地址                          |
| code       | VARCHAR(10)  | -             | 验证码                           |
| type       | VARCHAR(20)  | -             | 类型(register/login/reset/bind) |
| expires_at | DATETIME     | -             | 过期时间                          |
| used       | BOOLEAN      | DEFAULT false | 是否已使用                         |
| created_at | DATETIME     | -             | 创建时间                          |

### 5.4 钻石流水表 `credit_transactions`

| 字段名           | 类型           | 约束              | 说明        |
| ------------- | ------------ | --------------- | --------- |
| id            | BIGINT       | PRIMARY KEY     | 流水ID      |
| user_id       | BIGINT       | INDEX, NOT NULL | 用户ID      |
| delta         | INT          | NOT NULL        | 钻石变化量(正负) |
| balance_after | INT          | NOT NULL        | 变动后余额     |
| type          | VARCHAR(40)  | INDEX, NOT NULL | 交易类型      |
| source        | VARCHAR(40)  | INDEX           | 业务来源      |
| source_id     | VARCHAR(100) | INDEX           | 业务ID      |
| note          | VARCHAR(255) | -               | 备注        |
| created_at    | DATETIME     | INDEX           | 创建时间      |

**交易类型枚举：**
- `register_gift` - 注册赠送
- `invite_reward` - 邀请奖励
- `daily_checkin` - 每日签到
- `redeem` - 密钥兑换
- `generate_cost` - 生成消耗
- `online_payment` - 在线支付
- `admin_adjust` - 管理员调整

### 5.5 用户通知表 `user_notifications`

| 字段名        | 类型           | 约束              | 说明     |
| ---------- | ------------ | --------------- | ------ |
| id         | BIGINT       | PRIMARY KEY     | 通知ID   |
| user_id    | BIGINT       | INDEX, NOT NULL | 用户ID   |
| biz_key    | VARCHAR(100) | INDEX           | 业务唯一标识 |
| title      | VARCHAR(200) | NOT NULL        | 通知标题   |
| summary    | VARCHAR(500) | NOT NULL        | 通知摘要   |
| content    | TEXT         | -               | 通知内容   |
| is_read    | BOOLEAN      | DEFAULT false   | 是否已读   |
| created_at | DATETIME     | INDEX           | 创建时间   |
| updated_at | DATETIME     | -               | 更新时间   |

### 5.6 邀请记录表 `invitation_records`

| 字段名              | 类型           | 约束          | 说明     |
| ---------------- | ------------ | ----------- | ------ |
| id               | BIGINT       | PRIMARY KEY | 记录ID   |
| inviter_id       | BIGINT       | INDEX       | 邀请人ID  |
| invitee_id       | BIGINT       | INDEX       | 被邀请人ID |
| invitee_email    | VARCHAR(255) | -           | 被邀请人邮箱 |
| credits_rewarded | INT          | DEFAULT 10  | 奖励钻石数  |
| created_at       | DATETIME     | -           | 创建时间   |

### 5.7 生成记录表 `generations`

| 字段名              | 类型           | 约束                        | 说明              |
| ---------------- | ------------ | ------------------------- | --------------- |
| id               | BIGINT       | PRIMARY KEY               | 生成记录ID          |
| user_id          | BIGINT       | INDEX, NOT NULL           | 用户ID            |
| type             | VARCHAR(20)  | NOT NULL, DEFAULT 'image' | 类型(image/video) |
| prompt           | LONGTEXT     | NOT NULL                  | 提示词             |
| reference_images | TEXT         | -                         | 参考图片URL(JSON)   |
| params           | TEXT         | -                         | 参数JSON          |
| images           | TEXT         | -                         | 输出图片URLs(JSON)  |
| video_url        | VARCHAR(500) | -                         | 输出视频URL         |
| status           | VARCHAR(20)  | DEFAULT 'success', INDEX  | 状态              |
| credits_cost     | INT          | DEFAULT 0                 | 消耗钻石数           |
| error_msg        | TEXT         | -                         | 错误信息            |
| task_id          | VARCHAR(100) | INDEX                     | 服务商任务ID         |
| is_favorite      | BOOLEAN      | DEFAULT false, INDEX      | 是否收藏            |
| created_at       | DATETIME     | INDEX                     | 创建时间            |
| updated_at       | DATETIME     | -                         | 更新时间            |

**状态枚举：**
- `generating` - 生成中
- `success` - 成功
- `failed` - 失败
- `queued` - 排队中
- `running` - 运行中
- `pending` - 等待中
- `expired` - 过期

### 5.8 支付订单表 `payment_orders`

| 字段名               | 类型           | 约束                       | 说明     |
| ----------------- | ------------ | ------------------------ | ------ |
| id                | BIGINT       | PRIMARY KEY              | 订单ID   |
| user_id           | BIGINT       | INDEX, NOT NULL          | 用户ID   |
| order_no          | VARCHAR(64)  | UNIQUE, NOT NULL         | 订单号    |
| provider          | VARCHAR(30)  | INDEX, NOT NULL          | 支付服务商  |
| provider_trade_no | VARCHAR(100) | INDEX                    | 服务商交易号 |
| amount            | VARCHAR(20)  | NOT NULL                 | 金额     |
| diamonds          | INT          | NOT NULL                 | 兑换钻石数  |
| plan_name         | VARCHAR(50)  | -                        | 套餐名称   |
| status            | VARCHAR(20)  | DEFAULT 'pending', INDEX | 状态     |
| notify_data       | TEXT         | -                        | 回调数据   |
| paid_at           | DATETIME     | NULL                     | 支付时间   |
| created_at        | DATETIME     | INDEX                    | 创建时间   |
| updated_at        | DATETIME     | -                        | 更新时间   |

### 5.9 灵感帖子表 `inspiration_posts`

| 字段名                  | 类型            | 约束               | 说明                              |
| -------------------- | ------------- | ---------------- | ------------------------------- |
| id                   | BIGINT        | PRIMARY KEY      | 帖子ID                            |
| share_id             | VARCHAR(40)   | UNIQUE, NOT NULL | 公开分享ID                          |
| user_id              | BIGINT        | INDEX, NOT NULL  | 作者ID                            |
| source_generation_id | BIGINT        | UNIQUE           | 来源生成记录ID                        |
| source_type          | VARCHAR(20)   | INDEX, NOT NULL  | 来源类型(generation/upload)         |
| type                 | VARCHAR(20)   | INDEX, NOT NULL  | 类型(image/video)                 |
| title                | VARCHAR(200)  | -                | 标题                              |
| description          | VARCHAR(1000) | -                | 描述                              |
| prompt               | LONGTEXT      | -                | 公开提示词                           |
| params               | TEXT          | -                | 参数JSON                          |
| reference_images     | TEXT          | -                | 参考图片                            |
| media_urls           | TEXT          | -                | 媒体URLs(JSON)                    |
| cover_url            | VARCHAR(1000) | -                | 封面URL                           |
| status               | VARCHAR(20)   | INDEX, NOT NULL  | 可见状态(published/hidden)          |
| review_status        | VARCHAR(20)   | INDEX, NOT NULL  | 审核状态(approved/pending/rejected) |
| reviewed_by_source   | VARCHAR(50)   | -                | 审核来源                            |
| reviewed_by_id       | VARCHAR(100)  | -                | 审核者ID                           |
| reviewed_at          | DATETIME      | NULL             | 审核时间                            |
| view_count           | INT           | DEFAULT 0        | 浏览次数                            |
| like_count           | INT           | DEFAULT 0        | 点赞次数                            |
| remix_count          | INT           | DEFAULT 0        | Remix次数                         |
| published_at         | DATETIME      | INDEX            | 发布时间                            |
| created_at           | DATETIME      | INDEX            | 创建时间                            |
| updated_at           | DATETIME      | -                | 更新时间                            |

### 5.10 灵感点赞表 `inspiration_likes`

| 字段名        | 类型       | 约束              | 说明   |
| ---------- | -------- | --------------- | ---- |
| id         | BIGINT   | PRIMARY KEY     | 点赞ID |
| user_id    | BIGINT   | INDEX, NOT NULL | 用户ID |
| post_id    | BIGINT   | INDEX, NOT NULL | 帖子ID |
| created_at | DATETIME | INDEX           | 创建时间 |

### 5.11 灵感标签表 `inspiration_tags`

| 字段名         | 类型          | 约束               | 说明                 |
| ----------- | ----------- | ---------------- | ------------------ |
| id          | BIGINT      | PRIMARY KEY      | 标签ID               |
| name        | VARCHAR(50) | UNIQUE, NOT NULL | 标签名称               |
| slug        | VARCHAR(80) | UNIQUE, NOT NULL | 标准化标识              |
| status      | VARCHAR(20) | INDEX, NOT NULL  | 状态(active/blocked) |
| usage_count | INT         | DEFAULT 0        | 使用次数               |
| created_at  | DATETIME    | INDEX            | 创建时间               |
| updated_at  | DATETIME    | -                | 更新时间               |

### 5.12 帖子标签关联表 `inspiration_post_tags`

| 字段名        | 类型       | 约束              | 说明   |
| ---------- | -------- | --------------- | ---- |
| id         | BIGINT   | PRIMARY KEY     | 关联ID |
| post_id    | BIGINT   | INDEX, NOT NULL | 帖子ID |
| tag_id     | BIGINT   | INDEX, NOT NULL | 标签ID |
| created_at | DATETIME | INDEX           | 创建时间 |

### 5.13 审核日志表 `inspiration_review_logs`

| 字段名             | 类型            | 约束              | 说明    |
| --------------- | ------------- | --------------- | ----- |
| id              | BIGINT        | PRIMARY KEY     | 日志ID  |
| post_id         | BIGINT        | INDEX, NOT NULL | 帖子ID  |
| action          | VARCHAR(30)   | INDEX, NOT NULL | 操作类型  |
| from_status     | VARCHAR(20)   | -               | 原状态   |
| to_status       | VARCHAR(20)   | -               | 目标状态  |
| note            | VARCHAR(1000) | -               | 备注    |
| operator_source | VARCHAR(50)   | -               | 操作来源  |
| operator_id     | VARCHAR(100)  | -               | 操作者ID |
| created_at      | DATETIME      | INDEX           | 创建时间  |

---

## 六、功能模块与数据库表关系图

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         用户认证模块                                    │
├─────────────────────────────────────────────────────────────────────────┤
│  users ◄─────────────────────────────────────────────────────────────┤
│     │                                                                │
│     ├──► email_verifications (验证码)                               │
│     ├──► credit_transactions (钻石流水)                             │
│     ├──► invitation_records (邀请记录)                              │
│     ├──► user_notifications (通知)                                 │
│     └──► licenses (许可证)                                         │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                         AI生成模块                                     │
├─────────────────────────────────────────────────────────────────────────┤
│  generations ◄──────────────────────────────────────────────────────┤
│     │                                                               │
│     ├──► users (用户)                                              │
│     └──► credit_transactions (消耗记录)                             │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                         灵感广场模块                                   │
├─────────────────────────────────────────────────────────────────────────┤
│  inspiration_posts ◄─────────────────────────────────────────────────┤
│     │                                                                │
│     ├──► users (作者)                                               │
│     ├──► generations (来源生成记录)                                  │
│     ├──► inspiration_likes (点赞)                                  │
│     ├──► inspiration_post_tags (标签关联)                           │
│     │       └──► inspiration_tags (标签)                           │
│     └──► inspiration_review_logs (审核日志)                         │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────┐
│                         支付模块                                       │
├─────────────────────────────────────────────────────────────────────────┤
│  payment_orders ◄─────────────────────────────────────────────────────┤
│     │                                                                │
│     ├──► users (用户)                                               │
│     └──► credit_transactions (充值记录)                             │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 七、核心业务流程

### 7.1 用户注册流程

```
用户注册请求
       │
       ▼
验证邮箱格式
       │
       ▼
检查邮箱是否已注册
       │
       ▼
生成邀请码并确保唯一
       │
       ▼
密码加密存储
       │
       ▼
创建用户记录 (赠送10钻石)
       │
       ▼
记录钻石流水 (register_gift)
       │
       ▼
检查邀请码，如有邀请人：
       │   └─► 更新邀请人钻石和邀请次数
       │       └─► 创建邀请记录
       │           └─► 记录邀请奖励流水
       ▼
发送欢迎通知
       │
       ▼
生成JWT令牌返回
```

### 7.2 AI生成流程

```
生成请求
       │
       ▼
验证用户登录状态
       │
       ▼
验证钻石余额充足
       │
       ▼
扣除钻石 (乐观锁)
       │
       ▼
记录钻石消耗流水
       │
       ▼
创建生成记录 (状态: generating)
       │
       ▼
异步调用AI服务商生成
       │
       ├─成功─► 上传结果到OSS
       │           │
       │           ▼
       │      更新生成记录状态为success
       │
       └─失败─► 更新生成记录状态为failed
                   │
                   ▼
              退还钻石并记录流水
```

### 7.3 灵感分享流程

```
分享请求
       │
       ▼
验证生成记录属于当前用户
       │
       ▼
验证生成状态为成功
       │
       ▼
创建/更新灵感帖子
       │
       ▼
处理标签 (创建/关联)
       │
       ▼
创建审核日志
       │
       ▼
自动审核 (根据配置)
       │
       ├─自动通过─► review_status = approved
       │
       └─需人工审核─► review_status = pending
```

---

## 八、后台定时任务

| 任务名称    | 执行频率 | 功能描述           | 涉及表                   |
| ------- | ---- | -------------- | --------------------- |
| 验证码清理   | 每小时  | 清理已使用或过期的验证码记录 | `email_verifications` |
| 生成记录清理  | 每小时  | 删除30天前失败的生成记录  | `generations`         |
| API日志清理 | 每小时  | 删除3天前的API日志    | `api_logs`            |
| 视频任务轮询  | 每10秒 | 查询视频生成状态，更新结果  | `generations`         |

---

## 九、支付套餐配置

| 套餐名称    | 积分金额 | 钻石数量 |
| ------- | ---- | ---- |
| starter | 129  | 100  |
| popular | 559  | 500  |
| pro     | 999  | 1000 |

---

## 十、签到奖励规则

| 连续签到天数 | 奖励钻石 |
| ------ | ---- |
| 第1天    | 5    |
| 第2天    | 6    |
| 第3天    | 7    |
| 第4天    | 8    |
| 第5天    | 9    |
| 第6天    | 10   |
| 第7天    | 15   |

> 注：连续签到7天后重新开始循环，中断则从头计算。

---

## 十一、安全注意事项

### 11.1 JWT安全
- Token有效期：7天
- 使用HS256签名算法
- 密钥通过环境变量配置，不硬编码

### 11.2 密码安全
- 使用bcrypt算法（cost=14）
- 密码最小长度：6位
- 密码哈希不返回给前端

### 11.3 SQL注入防护
- 使用GORM的参数化查询
- 避免拼接SQL语句

### 11.4 权限控制
- 用户只能访问自己的资源
- 管理后台需要独立的ADMIN_TOKEN
- API调用频率限制（验证码1分钟1次）

---

## 十二、配置与运行

### 12.1 环境变量配置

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
| `OSS_ENDPOINT`      | 阿里云OSS Endpoint  | -                   |
| `ADMIN_TOKEN`       | 管理后台认证Token      | -                   |

### 12.2 启动方式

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

---

## 十三、许可证

本项目基于 **AGPL-3.0** 协议开源。

> **注意**: 如果将修改后的版本部署为网络服务，必须向该服务的用户公开源代码。