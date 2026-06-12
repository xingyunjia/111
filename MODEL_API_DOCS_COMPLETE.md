# 果漾AI - 模型与API完整接入文档

---

## 📋 功能表与数据库表结构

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

## 📚 目录
1. [模型列表总览](#模型列表总览)
2. [火山引擎模型详解](#火山引擎模型详解)
3. [API调用指南](#api调用指南)
4. [模型选择建议](#模型选择建议)
5. [快速开始](#快速开始)
6. [错误处理](#错误处理)
7. [常见问题](#常见问题)

---

## 模型列表总览

项目支持来自以下提供商的AI模型：

| 提供商 | 模型数量 | 主要功能 | 状态 |
|-------|--------|--------|------|
| **火山引擎** | 13 个 | 文生视频、图生视频、视频编辑、文生图 | ✅ 已集成 |
| **Google** | 2 个 | 文生图、多模态理解 | ✅ 已集成 |
| **阿里云百炼** | 支持中 | 视频生成、图像生成 | 🚧 开发中 |

---

## 火山引擎模型详解

### 一览表

| 模型ID | 名称 | 功能类型 | 描述 |
|-------|------|--------|------|
| `doubao-seedance-1-5-pro-251215` | Seedance-1.5 | 文生视频 | 基础文生视频模型 |
| `doubao-seedance-2-0-260128` | Seedance-2.0 | 文生视频 | 升级版，更强的文本理解 |
| `doubao-seedance-2-0-fast-260128` | Seedance-2.0 Fast | 文生视频 | 快速版本 |
| `doubao-seedream-5-0-260128` | Seedream-5.0 | 文生图 | 高质量文生图 |
| `happyhorse-1.0-t2v` | HappyHorse-1.0-T2V | 文生视频 | 动画风格视频生成 |
| `happyhorse-1.0-i2v` | HappyHorse-1.0-I2V | 图生视频 | 图片转视频 |
| `happyhorse-1.0-r2v` | HappyHorse-1.0-R2V | 参考生视频 | 支持最多9张参考图 |
| `happyhorse-1.0-video-edit` | HappyHorse-1.0-Video-Edit | 视频编辑 | 文本指令编辑视频 |
| `wan2.7-t2v` | 万相2.7-T2V | 文生视频 | 电影级文生视频 |
| `wan2.7-i2v` | 万相2.7-I2V | 图生视频 | 高质量图生视频 |
| `wan2.7-r2v` | 万相2.7-R2V | 参考生视频 | 支持混合参考输入 |
| `wan2.7-videoedit` | 万相2.7-VideoEdit | 视频编辑 | 高级视频编辑 |
| `wan2.6-t2i` | 万相2.6-T2I | 文生图 | 电影级文生图 |

### 模型分类详解

#### 1️⃣ 文生视频 (Text-to-Video)

将文字描述转换为视频。适合创意内容、宣传视频、故事展示。

**支持的模型**:
- **wan2.7-t2v** ⭐ 最新最强
  - 演绎能力全面升级
  - 文戏情感细腻自然
  - 动作戏激烈逼真
  - 适合：电影预告、广告创意、故事演绎

- **doubao-seedance-2-0-260128** ⚡ 性能平衡
  - 生成速度快
  - 质量稳定
  - 适合：快速迭代、日常内容

- **happyhorse-1.0-t2v** 🎨 风格特色
  - 动画风格明显
  - 色彩饱和度高
  - 适合：卡通、动画、艺术风格

**最佳实践**:
```json
{
  "model": "wan2.7-t2v",
  "type": "video",
  "prompt": "一只红色的狐狸在阳光下的森林中奔跑，镜头跟随，电影级画质",
  "params": {
    "resolution": "1080p",
    "ratio": "16:9",
    "duration": 6
  }
}
```

#### 2️⃣ 图生视频 (Image-to-Video)

将静态图片转换为动态视频。适合产品展示、GIF动画、故事扩展。

**支持的模型**:
- **wan2.7-i2v** ⭐ 最新版本
  - 运动流畅自然
  - 主体保持稳定
  - 支持长视频生成
  - 适合：产品演示、故事扩展

- **happyhorse-1.0-i2v** 🎯 稳定可靠
  - 动作还原度高
  - 细节保留完整
  - 适合：专业应用

#### 3️⃣ 参考生视频 (Reference-to-Video)

使用多张参考图片控制视频生成。适合精确控制、风格统一、场景设计。

**支持的模型**:
- **wan2.7-r2v** ⭐ 最新升级
  - 支持最大5个图/视频混合参考
  - 支持音频音色参考
  - 角色保持一致性强
  - 适合：系列内容、品牌风格统一

- **happyhorse-1.0-r2v** 📸 参考能力强
  - 支持最多9张图片参考
  - 场景保持准确
  - 适合：复杂场景控制

**参考方式**:
1. **首帧参考**: 指定视频的起始画面
2. **尾帧参考**: 指定视频的结束画面
3. **混合参考**: 多张图片共同引导

#### 4️⃣ 视频编辑 (Video Editing)

使用自然语言指令编辑已有视频。适合内容优化、特效添加、画面调整。

**支持的模型**:
- **wan2.7-videoedit** ⭐ 最新版本
  - 支持局部编辑
  - 支持全局编辑
  - 自然语言理解强
  - 适合：专业视频编辑

- **happyhorse-1.0-video-edit** 🎬 基础版本
  - 简单编辑功能
  - 稳定可靠
  - 适合：快速调整

**编辑示例**:
```
"把天空改成紫色夕阳"
"为左边的人物添加闪光特效"
"加快整个视频的速度1.5倍"
```

#### 5️⃣ 文生图 (Text-to-Image)

将文字描述转换为高质量图片。适合设计、插画、概念艺术。

**支持的模型**:
- **wan2.6-t2i** ⭐ 电影级质感
  - 画面质感超强
  - 美学表现完美
  - 指令遵循精确
  - 支持长文本描述
  - 适合：专业设计、高端创意

- **doubao-seedream-5-0-260128** 🎨 多风格
  - 风格控制灵活
  - 生成速度快
  - 适合：快速原型

---

## API调用指南

### 1. 统一生成接口

**端点**: `POST /api/generate`

**认证**: 需要有效的JWT Token

**请求体**:

```json
{
  "model": "wan2.7-t2v",
  "type": "video",
  "prompt": "你的创意描述",
  "mode": "text-to-video",
  "params": {
    "resolution": "1080p",
    "ratio": "16:9",
    "duration": 5,
    "generate_audio": true
  }
}
```

**响应示例** (HTTP 200):

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "generation_id": "gen-20260604-xyz123",
    "model": "wan2.7-t2v",
    "type": "video",
    "status": "queued",
    "created_at": "2026-06-04T11:30:00Z"
  }
}
```

### 2. 查询生成结果

**端点**: `GET /api/generations/{generation_id}`

**响应示例** (处理中):

```json
{
  "code": 0,
  "data": {
    "id": "gen-20260604-xyz123",
    "model": "wan2.7-t2v",
    "status": "processing",
    "progress": 45,
    "created_at": "2026-06-04T11:30:00Z",
    "estimated_completion": "2026-06-04T11:45:00Z"
  }
}
```

**响应示例** (完成):

```json
{
  "code": 0,
  "data": {
    "id": "gen-20260604-xyz123",
    "model": "wan2.7-t2v",
    "status": "completed",
    "output": {
      "video_url": "https://oss.example.com/videos/xyz123.mp4",
      "cover_url": "https://oss.example.com/covers/xyz123.jpg",
      "duration": 6,
      "resolution": "1080p"
    },
    "credits_used": 18,
    "created_at": "2026-06-04T11:30:00Z",
    "completed_at": "2026-06-04T11:40:00Z"
  }
}
```

### 3. 获取可用模型列表

**端点**: `GET /api/models`

**响应示例**:

```json
{
  "code": 0,
  "data": {
    "models": [
      {
        "id": "wan2.7-t2v",
        "name": "万相2.7-T2V",
        "provider": "volcengine",
        "category": "text-to-video",
        "description": "电影级文生视频",
        "available": true
      },
      {
        "id": "doubao-seedance-2-0-260128",
        "name": "Seedance-2.0",
        "provider": "volcengine",
        "category": "text-to-video",
        "description": "升级版，更强的文本理解",
        "available": true
      }
      // ... 更多模型
    ],
    "total": 13,
    "providers": ["volcengine", "google"]
  }
}
```

---

## 模型选择建议

### 场景决策树

```
我想生成什么？
 文字描述的视频
   对质量要求高？  选择 wan2.7-t2v ⭐
   需要快速生成？  选择 doubao-seedance-2-0-fast-260128 ⚡
   要特定风格（动画）？  选择 happyhorse-1.0-t2v 🎨

 将图片变成视频
   想要高质量？  选择 wan2.7-i2v ⭐
   需要稳定版本？  选择 happyhorse-1.0-i2v ✓

 用参考图控制视频
   需要多张参考？  选择 wan2.7-r2v ⭐
   参考图片多（9张）？  选择 happyhorse-1.0-r2v 📸

 编辑现有视频
   专业级编辑？  选择 wan2.7-videoedit ⭐
   简单调整？  选择 happyhorse-1.0-video-edit 🎬

 生成单张图片
    电影级质感？  选择 wan2.6-t2i ⭐
    快速生成？  选择 doubao-seedream-5-0-260128 ⚡
```

### 积分消耗参考

| 模型 | 基础消耗 | 特殊消耗 | 建议用途 |
|------|--------|--------|--------|
| 文生视频 | 10-20 | +5 (音频) | 创意内容 |
| 图生视频 | 15-25 | - | 产品演示 |
| 参考生视频 | 20-30 | +5 (每张图) | 专业控制 |
| 视频编辑 | 5-15 | - | 内容优化 |
| 文生图 | 2-5 | +2 (4K) | 设计稿 |

---

## 快速开始

### 环境配置

编辑 `backend/.env`:

```env
# 火山引擎配置（必需）
ARK_API_KEY=sk_xxxxxxxxxxxx

# 可选配置
HTTP_PROXY=http://proxy.company.com:8080
```

### 启动服务

```bash
cd backend
go run main.go
```

### 测试API

```bash
# 1. 用户登录
curl -X POST http://localhost:8092/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'

# 2. 获取模型列表
curl -X GET http://localhost:8092/api/models

# 3. 创建生成任务
curl -X POST http://localhost:8092/api/generate \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "wan2.7-t2v",
    "type": "video",
    "prompt": "一只猫在睡觉",
    "params": {"duration": 5}
  }'

# 4. 查询结果
curl -X GET http://localhost:8092/api/generations/gen-id \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## 错误处理

### 常见错误代码

| 错误码 | 含义 | 解决方案 |
|-------|------|--------|
| `4001` | 积分不足 | 充值或选择消耗少的模型 |
| `4002` | 模型不可用 | 检查API密钥是否配置 |
| `4003` | 提示词过长 | 缩短提示词（最长4000字) |
| `5001` | API服务异常 | 联系技术支持 |
| `5002` | 网络超时 | 检查网络连接和代理 |

### 错误响应示例

```json
{
  "code": 4001,
  "message": "Insufficient credits",
  "error": {
    "type": "INSUFFICIENT_CREDITS",
    "details": "需要 15 积分，当前余额: 5"
  }
}
```

---

## 常见问题

### Q: 如何选择最适合的模型？

A: 参考本文档的 [场景决策树](#场景决策树) 部分。简单总结：
- 最高质量  **wan2.7-t2v**
- 最快速度  **doubao-seedance-2-0-fast-260128**
- 最多控制  **wan2.7-r2v**

### Q: 生成视频需要多长时间？

A: 通常 5-15 分钟：
- 排队中: 1-3 分钟
- 处理中: 3-10 分钟
- 优化中: 2-5 分钟

### Q: 能否批量生成？

A: 支持。建议使用异步队列：

```python
# 伪代码示例
for prompt in prompts:
    task = create_generation(prompt)
    queue.add(task)
    
# 后台异步检查状态
for task in queue:
    status = get_status(task.id)
    if status == "completed":
        download_result(task)
```

### Q: 如何使用代理？

A: 在 `.env` 中配置：

```env
HTTP_PROXY=http://user:pass@proxy.company.com:8080
```

### Q: 支持自定义分辨率吗？

A: 支持以下分辨率：
- `480p` - 最经济（消耗最少积分）
- `720p` - 推荐（性价比最高）
- `1080p` - 高质量
- `4k` - 专业级（消耗最多积分）

### Q: 如何处理生成失败？

A: 自动重试机制：
1. 第一次失败后等待 30 秒
2. 第二次失败后等待 60 秒
3. 第三次失败则返回错误

---

## 相关链接

- **火山引擎官方文档**: https://www.volcengine.com/docs/82379/
- **API密钥获取**: https://console.volcengine.com/
- **项目GitHub**: https://github.com/your-repo/guoyang-ai
- **问题反馈**: GitHub Issues

---

**最后更新**: 2026年6月4日 11:35  
**文档版本**: 1.0  
**维护者**: AI Team
