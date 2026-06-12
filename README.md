# 果漾AI 内容创作平台

**在线体验: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)**

[中文](#功能特性) | [English](README_EN.md)

## 截图预览

| 灵感广场                                 | 生成界面                                      |
|--------------------------------------|-------------------------------------------|
| ![生成](docs/screenshots/generate.png) | ![灵感广场](docs/screenshots/inspiration.png) |

# 果漾AI 内容创作平台

**在线体验: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)**

[中文](#功能特性) | [English](README_EN.md)

## 截图预览

| 灵感广场                                 | 生成界面                                      |
|--------------------------------------|-------------------------------------------|
| ![生成](docs/screenshots/generate.png) | ![灵感广场](docs/screenshots/inspiration.png) |

## 功能特性

- **AI 图像生成** — 多模型切换 (Gemini, Seedream)，支持参考图，最高 4K 分辨率
- **AI 视频生成** — 文生视频 & 图生视频 (Seedance, Veo 3.1)，异步任务轮询
- **电商图片批量生成** — 模板化批量生成商品图
- **提示词优化** — 基于 DeepSeek 的 AI 提示词改写
- **反向提示词** — 从图片提取生成提示词
- **灵感广场** — 社区作品展示，点赞、Remix、审核
- **积分系统** — 密钥兑换、每日签到、邀请奖励、在线充值
- **用户系统** — 邮箱注册登录、Linux.do OAuth、邮箱绑定
- **国际化** — 中文 & 英文

---

## 📋 API功能表与数据库表结构

### 一、API功能模块详细分析

#### 1.1 用户认证模块 (`auth_handlers.go`)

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

#### 1.2 AI生成模块 (`generate_handlers.go`)

| 功能名称 | HTTP方法 | 接口路径                             | 功能描述             | 涉及表                                           |
| ---- | ------ | -------------------------------- | ---------------- | --------------------------------------------- |
| 图片生成 | POST   | `/api/generate` (type=image)     | 文本生成图片、图片编辑、局部重绘 | `users`, `generations`, `credit_transactions` |
| 视频生成 | POST   | `/api/generate` (type=video)     | 文本生成视频，支持首尾帧控制   | `users`, `generations`, `credit_transactions` |
| 电商组图 | POST   | `/api/generate` (type=ecommerce) | 生成商品组图，支持5-15张输出 | `users`, `generations`, `credit_transactions` |

#### 1.3 灵感广场模块 (`inspiration_handlers.go`)

| 功能名称     | HTTP方法 | 接口路径                                    | 功能描述           | 涉及表                                                                                            |
| -------- | ------ | --------------------------------------- | -------------- | ---------------------------------------------------------------------------------------------- |
| 分享生成结果   | POST   | `/api/inspiration/share/:id`            | 将生成结果分享到灵感广场   | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags`, `inspiration_review_logs`    |
| 发布灵感     | POST   | `/api/inspiration/publish`              | 从生成记录或上传发布灵感   | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags`                               |
| 获取灵感列表   | GET    | `/api/inspirations`                     | 获取公开灵感列表（支持筛选） | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags` |
| 获取我点赞的灵感 | GET    | `/api/inspirations/liked`               | 获取当前用户点赞的灵感    | `inspiration_posts`, `inspiration_likes`, `users`                                              |
| 获取我的灵感   | GET    | `/api/inspirations/mine`                | 获取当前用户发布的灵感    | `inspiration_posts`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags`          |
| 获取单条灵感   | GET    | `/api/inspiration/:shareID`             | 获取单条公开灵感详情     | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags`                     |
| 点赞灵感     | POST   | `/api/inspiration/:shareID/like`        | 点赞一条灵感         | `inspiration_posts`, `inspiration_likes`                                                       |
| 标记Remix  | POST   | `/api/inspiration/:shareID/remix`       | 记录灵感被Remix的次数  | `inspiration_posts`                                                                            |
| 获取标签列表   | GET    | `/api/inspiration/tags`                 | 获取可用标签列表       | `inspiration_tags`                                                                             |

#### 1.4 视频生成模块 - 支持13个模型

| 功能名称   | HTTP方法 | 接口路径           | 功能描述       | 涉及表 |
| ------ | ------ | -------------- | ---------- | ---- |
| 获取模型列表 | GET    | `/api/models`   | 获取可用AI模型列表 | -    |
| 获取定价信息 | GET    | `/api/pricing` | 获取服务定价信息 | -    |
| 视频任务轮询 | 定时任务 | 每10秒           | 查询视频生成状态  | `generations` |

#### 1.5 支付模块 (`payment_handlers.go`)

| 功能名称   | HTTP方法 | 接口路径                                | 功能描述             | 涉及表                                              |
| ------ | ------ | ----------------------------------- | ---------------- | ------------------------------------------------ |
| 创建支付订单 | POST   | `/api/user/payment/create`          | 创建Linux.do积分支付订单 | `payment_orders`                                 |
| 支付回调处理 | GET    | `/api/payment/notify/linuxdo`       | 处理支付回调，完成订单      | `payment_orders`, `users`, `credit_transactions` |
| 查询订单状态 | GET    | `/api/user/payment/status/:orderNo` | 查询订单支付状态         | `payment_orders`                                 |

#### 1.6 管理员模块 (`admin/`)

| 功能名称     | HTTP方法 | 接口路径                                 | 功能描述          | 涉及表                                            |
| -------- | ------ | ------------------------------------ | ------------- | ---------------------------------------------- |
| 获取用户列表 | GET    | `/api/admin/users`                   | 分页查询用户列表，支持搜索筛选 | `users`                                        |
| 更新用户信息 | PUT    | `/api/admin/users/:id`               | 更新用户状态、昵称、钻石余额  | `users`, `credit_transactions`                |
| 获取灵感审核列表 | GET    | `/api/admin/inspirations`            | 管理员查看灵感列表进行审核 | `inspiration_posts`, `users`                   |
| 审核灵感     | PUT    | `/api/admin/inspirations/:id/review` | 审核灵感（通过/拒绝）   | `inspiration_posts`, `inspiration_review_logs` |

---

### 二、数据库表结构详解

#### 2.1 用户表 `users`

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

#### 2.2 许可证表 `licenses`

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

#### 2.3 邮箱验证表 `email_verifications`

| 字段名        | 类型           | 约束            | 说明                            |
| ---------- | ------------ | ------------- | ----------------------------- |
| id         | BIGINT       | PRIMARY KEY   | 记录ID                          |
| email      | VARCHAR(255) | INDEX         | 邮箱地址                          |
| code       | VARCHAR(10)  | -             | 验证码                           |
| type       | VARCHAR(20)  | -             | 类型(register/login/reset/bind) |
| expires_at | DATETIME     | -             | 过期时间                          |
| used       | BOOLEAN      | DEFAULT false | 是否已使用                         |
| created_at | DATETIME     | -             | 创建时间                          |

#### 2.4 钻石流水表 `credit_transactions`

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

**交易类型枚举：** `register_gift`, `invite_reward`, `daily_checkin`, `redeem`, `generate_cost`, `online_payment`, `admin_adjust`

#### 2.5 用户通知表 `user_notifications`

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

#### 2.6 邀请记录表 `invitation_records`

| 字段名              | 类型           | 约束          | 说明     |
| ---------------- | ------------ | ----------- | ------ |
| id               | BIGINT       | PRIMARY KEY | 记录ID   |
| inviter_id       | BIGINT       | INDEX       | 邀请人ID  |
| invitee_id       | BIGINT       | INDEX       | 被邀请人ID |
| invitee_email    | VARCHAR(255) | -           | 被邀请人邮箱 |
| credits_rewarded | INT          | DEFAULT 10  | 奖励钻石数  |
| created_at       | DATETIME     | -           | 创建时间   |

#### 2.7 生成记录表 `generations`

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

**状态枚举：** `generating`, `success`, `failed`, `queued`, `running`, `pending`, `expired`

#### 2.8 支付订单表 `payment_orders`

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

#### 2.9 灵感帖子表 `inspiration_posts`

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
| media_urls           | TEXT          | -                | 媒体URLs(JSON)                    |
| cover_url            | VARCHAR(1000) | -                | 封面URL                           |
| status               | VARCHAR(20)   | INDEX, NOT NULL  | 可见状态(published/hidden)          |
| review_status        | VARCHAR(20)   | INDEX, NOT NULL  | 审核状态(approved/pending/rejected) |
| view_count           | INT           | DEFAULT 0        | 浏览次数                            |
| like_count           | INT           | DEFAULT 0        | 点赞次数                            |
| remix_count          | INT           | DEFAULT 0        | Remix次数                         |
| published_at         | DATETIME      | INDEX            | 发布时间                            |
| created_at           | DATETIME      | INDEX            | 创建时间                            |
| updated_at           | DATETIME      | -                | 更新时间                            |

#### 2.10 灵感点赞表 `inspiration_likes`

| 字段名        | 类型       | 约束              | 说明   |
| ---------- | -------- | --------------- | ---- |
| id         | BIGINT   | PRIMARY KEY     | 点赞ID |
| user_id    | BIGINT   | INDEX, NOT NULL | 用户ID |
| post_id    | BIGINT   | INDEX, NOT NULL | 帖子ID |
| created_at | DATETIME | INDEX           | 创建时间 |

#### 2.11 灵感标签表 `inspiration_tags`

| 字段名         | 类型          | 约束               | 说明                 |
| ----------- | ----------- | ---------------- | ------------------ |
| id          | BIGINT      | PRIMARY KEY      | 标签ID               |
| name        | VARCHAR(50) | UNIQUE, NOT NULL | 标签名称               |
| slug        | VARCHAR(80) | UNIQUE, NOT NULL | 标准化标识              |
| status      | VARCHAR(20) | INDEX, NOT NULL  | 状态(active/blocked) |
| usage_count | INT         | DEFAULT 0        | 使用次数               |
| created_at  | DATETIME    | INDEX            | 创建时间               |
| updated_at  | DATETIME    | -                | 更新时间               |

#### 2.12 帖子标签关联表 `inspiration_post_tags`

| 字段名        | 类型       | 约束              | 说明   |
| ---------- | -------- | --------------- | ---- |
| id         | BIGINT   | PRIMARY KEY     | 关联ID |
| post_id    | BIGINT   | INDEX, NOT NULL | 帖子ID |
| tag_id     | BIGINT   | INDEX, NOT NULL | 标签ID |
| created_at | DATETIME | INDEX           | 创建时间 |

#### 2.13 审核日志表 `inspiration_review_logs`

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

#### 2.14 API日志表 `api_logs`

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

#### 2.15 图片记录表 `image_records` (遗留表)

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

#### 2.16 图片模板表 `image_templates`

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

---

### 三、签到奖励规则

| 连续签到天数 | 奖励钻石 |
| ------ | ---- |
| 第1天    | 5    |
| 第2天    | 6    |
| 第3天    | 7    |
| 第4天    | 8    |
| 第5天    | 9    |
| 第6天    | 10   |
| 第7天    | 15   |

---

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3, Naive UI, Pinia, Vue Router, Vite |
| 后端 | Go (Gin), GORM, MySQL, JWT |
| AI 供应商 | Google Gemini, 火山引擎 (豆包) |
| 存储 | 阿里云 OSS |
| 管理后台 | Vue 3 SPA (独立构建) |

## 项目结构

```
.
├── frontend/                # Vue 3 前端应用
│   └── src/
│       ├── views/           # 页面
│       ├── components/      # 可复用组件
│       ├── composables/     # 组合式 API hooks
│       ├── stores/          # Pinia 状态管理
│       ├── locales/         # 国际化 (zh/en)
│       └── router/
├── frontend-admin/          # 管理后台审核面板
├── backend/
│   ├── cmd/                 # CLI 工具 (密钥生成等)
│   ├── internal/
│   │   ├── api/             # HTTP 处理器 & 中间件
│   │   ├── api/admin/       # 管理后台 API
│   │   ├── auth/            # JWT 认证
│   │   ├── config/          # 环境配置
│   │   ├── db/              # 数据库模型 & 初始化
│   │   ├── email/           # SMTP 邮件服务
│   │   ├── payment/         # 支付集成
│   │   ├── provider/        # AI 供应商适配器
│   │   └── storage/         # OSS 存储
│   └── migrations/          # SQL 迁移脚本
└── LICENSE
```

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- 阿里云 OSS 存储桶 (用于媒体存储)
- 至少一个 AI 供应商 API Key (Google Gemini 或火山引擎)

### 后端

```bash
cd backend
cp .env.example .env    # 编辑 .env 填入你的配置
go run main.go          # 启动于 :8092
```

### 前端

```bash
cd frontend
npm install
npm run dev             # 启动于 http://localhost:5173
```

### 管理后台

```bash
cd frontend-admin
npm install
npm run dev             # 启动于 http://localhost:5174
```

## 配置说明

所有配置通过环境变量管理。复制 `backend/.env.example` 为 `backend/.env` 并填入对应值。

### 必填项

| 变量 | 说明 |
|------|------|
| `DB_USER` | MySQL 用户名 |
| `DB_PASSWORD` | MySQL 密码 |
| `DB_NAME` | MySQL 数据库名 |
| `JWT_SECRET` | JWT 签名密钥 (使用强随机字符串) |
| `GOOGLE_API_KEY` | Google Gemini API Key ([获取](https://aistudio.google.com/app/apikey)) |

### 可选项

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `DB_HOST` | MySQL 主机 | `localhost` |
| `DB_PORT` | MySQL 端口 | `3306` |
| `PORT` | 后端服务端口 | `8092` |
| `HTTP_PROXY` | 外部 API 调用代理 | - |
| `ARK_API_KEY` | 火山引擎 API Key (Seedream/Seedance) | - |
| `DEEPSEEK_API_KEY` | DeepSeek API Key (提示词优化) | - |
| `DEEPSEEK_BASE_URL` | DeepSeek API 基础地址 | `https://api.deepseek.com` |
| `DEEPSEEK_MODEL` | DeepSeek 模型名 | `deepseek-chat` |
| `PROMPT_OPTIMIZE_CREDITS` | 提示词优化消耗积分 | `1` |
| `OSS_ENDPOINT` | 阿里云 OSS Endpoint | - |
| `OSS_ACCESS_KEY_ID` | OSS Access Key ID | - |
| `OSS_ACCESS_KEY_SECRET` | OSS Access Key Secret | - |
| `OSS_BUCKET_NAME` | OSS 存储桶名 | - |
| `OSS_REGION` | OSS 地域 | - |
| `OSS_PUBLIC_DOMAIN` | OSS 自定义域名 | - |
| `SMTP_HOST` | SMTP 服务器地址 | - |
| `SMTP_PORT` | SMTP 端口 | - |
| `SMTP_USER` | SMTP 用户名 | - |
| `SMTP_PASSWORD` | SMTP 密码 / 授权码 | - |
| `SMTP_FROM_EMAIL` | 发件人邮箱 | - |
| `SMTP_FROM_NAME` | 发件人名称 | - |
| `ADMIN_TOKEN` | 管理后台认证 Token | - |
| `INSPIRATION_AUTO_APPROVE` | 灵感帖子自动审核通过 | `false` |
| `CORS_ORIGINS` | CORS 允许来源 (逗号分隔) | `http://localhost:5173,http://localhost:5174` |
| `LINUXDO_CLIENT_ID` | Linux.do OAuth Client ID | - |
| `LINUXDO_CLIENT_SECRET` | Linux.do OAuth Client Secret | - |
| `OAUTH_REDIRECT_URL` | OAuth 回调地址 | - |
| `LINUXDO_CREDIT_PID` | Linux.do Credit 商户 ID | - |
| `LINUXDO_CREDIT_KEY` | Linux.do Credit 商户密钥 | - |
| `LINUXDO_CREDIT_NOTIFY_URL` | 支付回调地址 | - |
| `LINUXDO_CREDIT_RETURN_URL` | 支付完成跳转地址 | - |

## 数据库

后端使用 GORM 自动迁移，首次启动时自动创建表结构。`backend/migrations/` 目录下的 SQL 脚本供参考和手动变更使用。

## 部署

### 生产构建

```bash
# 前端
cd frontend && npm run build        # 产物: frontend/dist/

# 管理后台
cd frontend-admin && npm run build  # 产物: frontend-admin/dist/

# 后端
cd backend && go build -o server main.go
```

### Nginx 配置示例

```nginx
server {
    listen 443 ssl;
    server_name your-domain.com;

    # 前端
    location / {
        root /path/to/frontend/dist;
        try_files $uri $uri/ /index.html;
    }

    # 后端 API
    location /api/ {
        proxy_pass http://127.0.0.1:8092;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

生产环境在 `.env` 中设置 `CORS_ORIGINS=https://your-domain.com`。

## 参与贡献

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 发起 Pull Request

## 未来功能

- **画布支持** — 可视化画布编辑器，支持图层操作、局部重绘与自由拼接

## 致谢

感谢 [Linux.do](https://linux.do) 社区的交流与支持，项目的许多想法和改进都来自社区成员的反馈。

## 开源协议

本项目基于 [AGPL-3.0](LICENSE) 协议开源。如果你将修改后的版本部署为网络服务，必须向该服务的用户公开源代码。
