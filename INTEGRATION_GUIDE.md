# 🚀 果漾AI - 开发者集成指南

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

### 三、AI模型支持情况

#### 3.1 火山引擎视频模型 (13个模型)

| 模型ID                             | 名称             | 类型               | 描述               |
| -------------------------------- | -------------- | ---------------- | ---------------- |
| doubao-seedance-1-5-pro-251215  | Seedance-1.5   | text-to-video    | 基础文生视频模型        |
| doubao-seedance-2-0-260128      | Seedance-2.0   | text-to-video    | 升级版，更强的文本理解     |
| doubao-seedance-2-0-fast-260128  | Seedance-2.0 Fast | text-to-video  | 快速版本，生成速度优先     |
| doubao-seedream-5-0-260128       | Seedream-5.0   | text-to-image    | 高质量文生图模型        |
| happyhorse-1.0-t2v               | HappyHorse-T2V  | text-to-video    | 动画风格文生视频        |
| happyhorse-1.0-i2v               | HappyHorse-I2V  | image-to-video   | 图片转视频，动作流畅      |
| happyhorse-1.0-r2v               | HappyHorse-R2V  | reference-to-video | 参考生视频，支持9张参考图  |
| happyhorse-1.0-video-edit        | HappyHorse-Video-Edit | video-editing | 文本指令编辑视频       |
| wan2.7-t2v                       | 万相2.7-T2V      | text-to-video    | 电影级文生视频，最新最强    |
| wan2.7-i2v                       | 万相2.7-I2V      | image-to-video   | 高质量图生视频，运动流畅    |
| wan2.7-r2v                       | 万相2.7-R2V      | reference-to-video | 参考生视频，支持混合参考   |
| wan2.7-videoedit                 | 万相2.7-VideoEdit | video-editing   | 高级视频编辑，自然语言控制  |
| wan2.6-t2i                       | 万相2.6-T2I      | text-to-image    | 电影级文生图，美学表现完美   |

#### 3.2 Google Veo 模型

| 模型ID                  | 名称    | 类型          | 描述          |
| --------------------- | ----- | ----------- | ----------- |
| veo-3.1-generate-preview | Veo 3.1 | text-to-video | Google Veo 3.1 视频生成 |

---

### 四、签到奖励规则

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

## 快速导览

本指南帮助开发者快速集成13个新模型到项目中。

### 文件变更一览

| 文件 | 变更 | 说明 |
|------|------|------|
| `backend/internal/provider/volcengine_video.go` | ✅ 更新 | 从4个模型扩展到13个模型 |
| `backend/internal/provider/video_interface.go` | ✅ 更新 | 添加 Category 字段 |
| `frontend/src/components/ModelSelector.vue` | ✅ 新建 | 模型选择组件 |
| `MODEL_API_DOCUMENTATION.md` | ✅ 新建 | 完整API文档 |

---

## 后端集成

### 1. 更新后的模型列表

**文件**: `backend/internal/provider/volcengine_video.go`

现在包含 13 个模型，分为 4 个系列：

#### Seedance 系列 (3个)
```go
{
    ID:       "doubao-seedance-1-5-pro-251215",
    Name:     "Seedance-1.5",
    Category: "text-to-video",
}
```

#### HappyHorse 系列 (4个)
```go
{
    ID:       "happyhorse-1.0-t2v",
    Name:     "HappyHorse-1.0-T2V",
    Category: "text-to-video",
}
```

#### 万相 2.7 系列 (4个)
```go
{
    ID:       "wan2.7-t2v",
    Name:     "万相2.7-T2V",
    Category: "text-to-video",
}
```

#### 万相 2.6 系列 (1个)
```go
{
    ID:       "wan2.6-t2i",
    Name:     "万相2.6-T2I",
    Category: "text-to-image",
}
```

### 2. VideoModel 结构体更新

**文件**: `backend/internal/provider/video_interface.go`

新增 `Category` 字段：

```go
type VideoModel struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    Provider    string `json:"provider"`
    Description string `json:"description"`
    Category    string `json:"category"` //  新增
}
```

### 3. 模型映射更新

所有新模型都映射到 `volcengine` 提供商：

```go
var modelProviderMap = map[string]string{
    // 新增的 HappyHorse 模型
    "happyhorse-1.0-t2v":        "volcengine",
    "happyhorse-1.0-i2v":        "volcengine",
    "happyhorse-1.0-r2v":        "volcengine",
    "happyhorse-1.0-video-edit": "volcengine",
    
    // 新增的万相 2.7 模型
    "wan2.7-t2v":       "volcengine",
    "wan2.7-i2v":       "volcengine",
    "wan2.7-r2v":       "volcengine",
    "wan2.7-videoedit": "volcengine",
    
    // 新增的万相 2.6 模型
    "wan2.6-t2i":       "volcengine",
}
```

### 4. 后端启动验证

启动后端后，应该看到：

```
[GIN] 2026/06/04 11:35:00 [INFO] Loading video models...
[GIN] 2026/06/04 11:35:00 [INFO] ✓ Loaded 13 models from volcengine provider
[GIN] 2026/06/04 11:35:00 [INFO] ✓ Registered video provider: volcengine
[GIN] 2026/06/04 11:35:00 [INFO] Server running on http://0.0.0.0:8092
```

### 5. API 端点测试

**获取所有模型**:

```bash
curl -X GET http://localhost:8092/api/models \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**获取特定分类的模型**:

```bash
# 获取所有文生视频模型
curl -X GET "http://localhost:8092/api/models?category=text-to-video" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**创建任务测试**:

```bash
curl -X POST http://localhost:8092/api/generate \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "wan2.7-t2v",
    "prompt": "测试提示词",
    "params": {
      "duration": 5
    }
  }'
```

---

## 前端集成

### 1. ModelSelector 组件使用

**文件**: `frontend/src/components/ModelSelector.vue`

这是一个完全独立的组件，包含以下特性：

✅ 模型分类过滤  
✅ 响应式网格布局  
✅ 实时模型详情展示  
✅ 新模型标记  
✅ 暗色系设计主题  

#### 基础使用

```vue
<template>
  <div>
    <ModelSelector 
      v-model="selectedModel"
      :models="availableModels"
      @change="onModelChange"
    />
  </div>
</template>

<script setup>
import { ref } from "vue"
import ModelSelector from "@/components/ModelSelector.vue"

const selectedModel = ref(null)
const availableModels = ref([])

// 从 API 获取模型列表
const fetchModels = async () => {
  const response = await fetch("/api/models", {
    headers: {
      "Authorization": `Bearer ${token}`
    }
  })
  availableModels.value = response.json().data.models
}

const onModelChange = (model) => {
  console.log("选择的模型:", model)
  // 保存或处理选中的模型
}

fetchModels()
</script>
```

#### 高级使用 - 集成到生成页面

```vue
<template>
  <div class="generation-page">
    <!-- 模型选择 -->
    <ModelSelector 
      v-model="currentModel"
      :models="models"
    />
    
    <!-- 提示词输入 -->
    <textarea 
      v-model="prompt"
      placeholder="输入创意描述..."
    />
    
    <!-- 参数调整 -->
    <div class="params">
      <select v-model="resolution">
        <option>480p</option>
        <option>720p</option>
        <option>1080p</option>
        <option>4k</option>
      </select>
      <input type="range" v-model="duration" min="4" max="12" />
      <label>
        <input type="checkbox" v-model="generateAudio" />
        生成配音
      </label>
    </div>
    
    <!-- 生成按钮 -->
    <button @click="generate" :disabled="!currentModel">
      开始生成
    </button>
  </div>
</template>

<script setup>
import { ref } from "vue"
import ModelSelector from "@/components/ModelSelector.vue"

const currentModel = ref(null)
const models = ref([])
const prompt = ref("")
const resolution = ref("720p")
const duration = ref(5)
const generateAudio = ref(false)

const generate = async () => {
  const response = await fetch("/api/generate", {
    method: "POST",
    headers: {
      "Authorization": `Bearer ${token}`,
      "Content-Type": "application/json"
    },
    body: JSON.stringify({
      model: currentModel.value.id,
      prompt,
      params: {
        resolution,
        duration: parseInt(duration),
        generate_audio: generateAudio
      }
    })
  })
  
  const result = response.json()
  // 处理生成结果
}
</script>
```

### 2. 添加模型到现有组件

如果你有现存的模型选择下拉菜单，只需更新模型列表：

```vue
<!-- 之前的代码 -->
<select v-model="selectedModel">
  <option value="">选择模型</option>
  <option value="doubao-seedance-1-5-pro-251215">Seedance-1.5</option>
  <option value="doubao-seedance-2-0-260128">Seedance-2.0</option>
  <!-- ... -->
</select>

<!-- 更新后的代码 - 从 API 动态获取 -->
<select v-model="selectedModel">
  <option value="">选择模型</option>
  <optgroup label="Seedance">
    <option value="doubao-seedance-1-5-pro-251215">Seedance-1.5</option>
    <option value="doubao-seedance-2-0-260128">Seedance-2.0</option>
  </optgroup>
  <optgroup label="HappyHorse">
    <option value="happyhorse-1.0-t2v">HappyHorse-1.0-T2V</option>
    <option value="happyhorse-1.0-i2v">HappyHorse-1.0-I2V</option>
  </optgroup>
  <optgroup label="万相 2.7">
    <option value="wan2.7-t2v">万相2.7-T2V</option>
    <option value="wan2.7-i2v">万相2.7-I2V</option>
  </optgroup>
</select>
```

---

## 配置文件

### 环境变量 (.env)

```env
# 必需：火山引擎 API 密钥
VOLCENGINE_API_KEY=sk_xxxxxxxxxxxx

# 可选：代理配置
HTTP_PROXY=http://proxy.company.com:8080
HTTPS_PROXY=https://proxy.company.com:8080

# 可选：日志级别
LOG_LEVEL=info

# 可选：超时时间（秒）
REQUEST_TIMEOUT=60
```

### 编译构建

**后端**:

```bash
cd backend
go mod download
go build -o main

# 或直接运行
go run main.go
```

**前端**:

```bash
cd frontend
npm install
npm run dev    # 开发环境
npm run build  # 生产构建
```

---

## 常见问题排查

### Q: 启动时看不到新模型

**A**: 检查以下项目：

1. 确认文件已保存
   ```bash
   git diff backend/internal/provider/volcengine_video.go
   ```

2. 确认后端已重启
   ```bash
   # 停止旧进程
   pkill -f "go run main.go"
   
   # 重新启动
   cd backend && go run main.go
   ```

3. 查看日志中的模型加载信息
   ```
   grep "Loaded.*models" logs/server.log
   ```

### Q: 前端组件样式显示不正确

**A**: 确保已导入全局样式：

```vue
<script setup>
import ModelSelector from "@/components/ModelSelector.vue"
// ModelSelector.vue 内置了所有必需的样式
</script>
```

### Q: API 返回 404 错误

**A**: 检查路由配置，确保后端已注册 API 端点：

```bash
# 查看已注册的路由
curl http://localhost:8092/admin/routes
```

---

## 性能优化建议

### 1. 模型列表缓存

在前端缓存模型列表，避免频繁调用：

```javascript
// 初始化时获取一次
const models = await api.getModels()
localStorage.setItem('modelCache', JSON.stringify(models))

// 之后直接从缓存使用
const cachedModels = JSON.parse(localStorage.getItem('modelCache'))
```

### 2. 批量查询结果

使用 WebSocket 或长轮询提高查询效率：

```javascript
// WebSocket 示例
const ws = new WebSocket('ws://localhost:8092/api/status-stream')

ws.onmessage = (event) => {
  const result = JSON.parse(event.data)
  updateUI(result)
}
```

### 3. 图片预加载

对于参考生视频，预加载参考图片：

```javascript
const preloadImage = (url) => {
  return new Promise((resolve) => {
    const img = new Image()
    img.onload = () => resolve(url)
    img.src = url
  })
}

// 生成前预加载
await preloadImage(referenceImageUrl)
```

---

## 监控和日志

### 启用详细日志

在 `.env` 中：

```env
LOG_LEVEL=debug
LOG_FORMAT=json
LOG_OUTPUT=file  # 或 stdout
```

### 查看相关日志

```bash
# 查看模型相关日志
grep -i "model\|provider" logs/server.log | tail -50

# 查看API调用日志
grep -i "POST /api/generate" logs/server.log | tail -20

# 查看错误日志
grep "ERROR" logs/server.log | tail -20
```

---

## 下一步

- 📖 阅读完整 [API 文档](./MODEL_API_DOCUMENTATION.md)
- 🎨 查看 [设计规范](./docs/design-system.md)
- 🔧 查看 [后端架构](./backend/README.md)
- 🎯 参考 [使用示例](./examples/)

---

**更新时间**: 2026年6月4日  
**作者**: AI 技术团队
