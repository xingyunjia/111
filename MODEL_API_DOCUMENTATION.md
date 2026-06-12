# 🎬 果漾AI - 完整模型与API集成文档

> **最后更新**: 2026年6月4日
> **文档版本**: 1.0.0
> **支持模型数**: 13个火山引擎模型 + 其他提供商模型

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

## 📋 目录

- [概述](#概述)
- [模型总览](#模型总览)
- [快速开始](#快速开始)
- [API文档](#api文档)
- [模型分类详解](#模型分类详解)
- [最佳实践](#最佳实践)
- [错误处理](#错误处理)
- [FAQ](#faq)

---

## 概述

本文档全面介绍了果季AI平台的所有可用AI模型及API接入指南。平台集成了来自多个顶级AI服务商的模型，包括：

- 🔥 **火山引擎** (13个模型) - 业界领先的视频生成能力
- 🌐 **Google** - 多模态生成能力
- 🚀 **阿里云百炼** - 开发中

### 平台特性

✅ 统一的API接口 - 无需学习不同服务商的API  
✅ 智能模型选择 - 根据场景推荐最优模型  
✅ 实时进度追踪 - 生成过程透明可追踪  
✅ 信用点数管理 - 灵活的消费模式  
✅ 高并发支持 - 支持批量生成任务  

---

## 模型总览

### 火山引擎 - 13个模型

#### 第一代：Seedance 系列（3个模型）

| 模型ID | 名称 | 主要功能 | 特点 | 推荐场景 |
|-------|------|--------|------|--------|
| `doubao-seedance-1-5-pro-251215` | **Seedance-1.5** | 文生视频 | 稳定可靠 | 基础需求 |
| `doubao-seedance-2-0-260128` | **Seedance-2.0** | 文生视频 | 升级版本，文本理解更强 | 通用场景，**最推荐** |
| `doubao-seedance-2-0-fast-260128` | **Seedance-2.0 Fast** | 文生视频 | 快速生成 | 快速迭代 |

#### 第一代：Seedream 系列（1个模型）

| 模型ID | 名称 | 主要功能 | 特点 | 推荐场景 |
|-------|------|--------|------|--------|
| `doubao-seedream-5-0-260128` | **Seedream-5.0** | 文生图 | 高质量图像 | 设计稿、概念图 |

#### 第二代：HappyHorse 系列（4个模型）⭐ **新增**

| 模型ID | 名称 | 主要功能 | 特点 | 推荐场景 |
|-------|------|--------|------|--------|
| `happyhorse-1.0-t2v` | **HappyHorse-T2V** | 文生视频 | 动画风格明显 | 卡通、动画内容 |
| `happyhorse-1.0-i2v` | **HappyHorse-I2V** | 图生视频 | 稳定流畅 | 产品演示、GIF |
| `happyhorse-1.0-r2v` | **HappyHorse-R2V** | 参考生视频 | 支持9张参考图 | 精确控制场景 |
| `happyhorse-1.0-video-edit` | **HappyHorse-Video-Edit** | 视频编辑 | 文本指令编辑 | 内容调整 |

#### 第三代：万相 2.7 系列（4个模型）⭐ **最新**

| 模型ID | 名称 | 主要功能 | 特点 | 推荐场景 |
|-------|------|--------|------|--------|
| `wan2.7-t2v` | **万相2.7-T2V** | 文生视频 | 电影级质感，最强能力 | **优先选择**，高端创意 |
| `wan2.7-i2v` | **万相2.7-I2V** | 图生视频 | 运动流畅自然 | 产品展示、品牌宣传 |
| `wan2.7-r2v` | **万相2.7-R2V** | 参考生视频 | 混合参考支持 | 系列内容、品牌统一 |
| `wan2.7-videoedit` | **万相2.7-VideoEdit** | 视频编辑 | 高级编辑能力 | 专业内容优化 |

#### 第三代：万相 2.6 系列（1个模型）⭐ **最新**

| 模型ID | 名称 | 主要功能 | 特点 | 推荐场景 |
|-------|------|--------|------|--------|
| `wan2.6-t2i` | **万相2.6-T2I** | 文生图 | 电影级质感，美学完美 | **优先选择**，高端设计 |

---

## 快速开始

### 1. 环境配置

编辑 `backend/.env`：

```env
# 必需：火山引擎API密钥
VOLCENGINE_API_KEY=sk_xxxxxxxxxxxx_火山引擎的api_key

# 可选：代理配置
HTTP_PROXY=http://proxy.company.com:8080
HTTPS_PROXY=https://proxy.company.com:8080
```

### 2. 获取API密钥

访问 **火山引擎控制台**: https://console.volcengine.com/

1. 创建或使用现有 API Key
2. 复制 API Key 到 `.env` 文件
3. 重启后端服务

### 3. 启动后端

```bash
cd backend
go run main.go

# 或使用构建后的二进制
./main
```

输出示例：
```
[GIN-debug] Loaded 13 video models from volcengine
[GIN-debug] Server running on :8092
```

### 4. 测试API

```bash
# 获取模型列表
curl -X GET http://localhost:8092/api/models \
  -H "Authorization: Bearer YOUR_TOKEN"

# 创建视频生成任务
curl -X POST http://localhost:8092/api/generate \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "wan2.7-t2v",
    "prompt": "一只红狐狸在森林里奔跑，阳光洒落，电影级画质",
    "params": {
      "resolution": "1080p",
      "duration": 6
    }
  }'
```

---

## API文档

### 基础信息

**基础URL**: `http://localhost:8092/api`  
**认证**: JWT Token (在 Authorization Header)  
**内容类型**: `application/json`

### 1. 获取模型列表

**请求**
```http
GET /api/models
Authorization: Bearer {token}
```

**响应** (200 OK)
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "models": [
      {
        "id": "wan2.7-t2v",
        "name": "万相2.7-T2V",
        "provider": "volcengine",
        "category": "text-to-video",
        "description": "电影级文生视频，最新最强"
      },
      {
        "id": "wan2.6-t2i",
        "name": "万相2.6-T2I",
        "provider": "volcengine",
        "category": "text-to-image",
        "description": "电影级文生图，美学表现完美"
      }
      // ... 更多模型
    ],
    "total": 13,
    "providers": ["volcengine", "google"]
  }
}
```

### 2. 创建生成任务

**请求**
```http
POST /api/generate
Authorization: Bearer {token}
Content-Type: application/json

{
  "model": "wan2.7-t2v",
  "type": "video",
  "prompt": "一个女孩在海滩上奔跑，太阳下山，电影级画质，4K分辨率",
  "mode": "text-to-video",
  "params": {
    "resolution": "1080p",
    "ratio": "16:9",
    "duration": 6,
    "generate_audio": true
  }
}
```

**参数说明**

| 参数 | 类型 | 必需 | 说明 |
|------|------|------|------|
| `model` | string | ✅ | 模型ID，从 `/api/models` 获取 |
| `type` | string | ✅ | 生成类型：video, image |
| `prompt` | string | ✅ | 创意描述，最长4000字 |
| `mode` | string | ❌ | text-to-video\|first-frame\|first-last-frame |
| `params` | object | ✅ | 生成参数（见下表） |

**params 对象**

| 参数 | 可选值 | 默认值 | 说明 |
|------|--------|--------|------|
| `resolution` | 480p, 720p, 1080p, 4k | 720p | 输出分辨率 |
| `ratio` | 16:9, 9:16, 1:1, 4:3, 3:4, 21:9 | 16:9 | 宽高比 |
| `duration` | 4-12 | 5 | 视频时长（秒） |
| `generate_audio` | true, false | false | 是否生成配音 |

**响应** (200 OK)
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "generation_id": "gen-20260604-abc123",
    "model": "wan2.7-t2v",
    "status": "queued",
    "created_at": "2026-06-04T11:30:00Z",
    "estimated_wait": "5 分钟"
  }
}
```

**错误响应** (400 Bad Request)
```json
{
  "code": 4003,
  "message": "提示词过长",
  "error": {
    "type": "PROMPT_TOO_LONG",
    "details": "提示词长度 4500 字，最多 4000 字"
  }
}
```

### 3. 查询生成进度

**请求**
```http
GET /api/generations/{generation_id}
Authorization: Bearer {token}
```

**响应 - 处理中** (200 OK)
```json
{
  "code": 0,
  "data": {
    "id": "gen-20260604-abc123",
    "model": "wan2.7-t2v",
    "status": "processing",
    "progress": 45,
    "created_at": "2026-06-04T11:30:00Z",
    "estimated_completion": "2026-06-04T11:45:00Z"
  }
}
```

**响应 - 已完成** (200 OK)
```json
{
  "code": 0,
  "data": {
    "id": "gen-20260604-abc123",
    "model": "wan2.7-t2v",
    "status": "completed",
    "output": {
      "video_url": "https://oss.volcengine.com/videos/abc123.mp4",
      "cover_url": "https://oss.volcengine.com/covers/abc123.jpg",
      "duration": 6,
      "resolution": "1080p"
    },
    "credits_used": 24,
    "created_at": "2026-06-04T11:30:00Z",
    "completed_at": "2026-06-04T11:42:00Z"
  }
}
```

---

## 模型分类详解

### 📹 文生视频 (Text-to-Video)

**功能**: 将文字描述转换为动态视频

**适用场景**:
- 创意内容制作
- 广告视频
- 宣传片
- 故事演绎
- 教育视频

**推荐模型**:

| 优先级 | 模型 | 原因 |
|-------|------|------|
| 🥇 | **wan2.7-t2v** | 电影级质感，文本理解最强，故事表现力完美 |
| 🥈 | doubao-seedance-2-0-260128 | 性价比高，生成速度快，稳定可靠 |
| 🥉 | happyhorse-1.0-t2v | 动画风格特色，适合卡通内容 |

**提示词示例**:

❌ **不好的例子**:
```
女孩跑步
```

✅ **好的例子**:
```
一个穿着蓝色运动装的年轻女孩在宽阔的沙滩上迎着夕阳奔跑，
镜头缓缓跟随，阳光洒落在沙滩上形成金色的光辉，
远处是波涛汹涌的大海，天空呈现梦幻的紫粉色，
整体氛围温暖、青春、充满活力，电影级画质，4K分辨率
```

**信用消耗参考**:

| 分辨率 | 时长 | 基础消耗 | +音频 | 总计 |
|--------|------|--------|-------|------|
| 480p | 5s | 10 | +2 | 12 |
| 720p | 5s | 20 | +4 | 24 |
| 1080p | 5s | 30 | +6 | 36 |
| 1080p | 8s | 48 | +10 | 58 |

### 🖼️ 图生视频 (Image-to-Video)

**功能**: 将静态图片转换为动态视频

**适用场景**:
- 产品演示
- GIF动画
- 故事扩展
- 照片活化
- 社交媒体内容

**推荐模型**:

| 优先级 | 模型 | 原因 |
|-------|------|------|
| 🥇 | **wan2.7-i2v** | 运动最流畅自然，主体保持完整 |
| 🥈 | happyhorse-1.0-i2v | 稳定可靠，动作还原度高 |

**API示例**:

```json
{
  "model": "wan2.7-i2v",
  "type": "video",
  "prompt": "让产品缓缓转动，展示其设计细节",
  "mode": "first-frame",
  "first_frame": "base64编码的图片...",
  "params": {
    "duration": 6
  }
}
```

### 📷 参考生视频 (Reference-to-Video)

**功能**: 使用参考图片精确控制视频内容

**适用场景**:
- 系列内容制作
- 品牌风格统一
- 角色一致性要求
- 复杂场景控制
- 专业内容创作

**推荐模型**:

| 优先级 | 模型 | 原因 | 参考图上限 |
|-------|------|------|---------|
| 🥇 | **wan2.7-r2v** | 支持混合参考，最新版本 | 5张 |
| 🥈 | happyhorse-1.0-r2v | 参考图上限最高 | 9张 |

**参考方式**:

1. **首帧参考**: 固定视频起始画面
2. **尾帧参考**: 固定视频结束画面
3. **混合参考**: 多张图片共同指导

**API示例**:

```json
{
  "model": "wan2.7-r2v",
  "type": "video",
  "prompt": "根据参考图，生成同样风格和角色的视频",
  "mode": "first-last-frame",
  "first_frame": "base64...",
  "last_frame": "base64...",
  "params": {
    "duration": 6
  }
}
```

### ✏️ 视频编辑 (Video Editing)

**功能**: 使用自然语言指令编辑已有视频

**适用场景**:
- 内容调整
- 特效添加
- 色彩校正
- 速度调整
- 对象替换

**推荐模型**:

| 优先级 | 模型 | 原因 |
|-------|------|------|
| 🥇 | **wan2.7-videoedit** | 高级编辑能力，指令理解准确 |
| 🥈 | happyhorse-1.0-video-edit | 基础编辑功能，稳定可靠 |

**编辑指令示例**:

```
"把天空改成紫色夕阳"
"为主人公添加发光特效"
"加快整个视频的速度1.5倍"
"增加背景音乐的音量"
"把左侧的人物换成另一个人"
```

### 🎨 文生图 (Text-to-Image)

**功能**: 将文字描述转换为高质量图片

**适用场景**:
- 设计稿生成
- 概念艺术
- 社交媒体配图
- 插画创作
- UI/UX原型

**推荐模型**:

| 优先级 | 模型 | 原因 |
|-------|------|------|
| 🥇 | **wan2.6-t2i** | 电影级美学，质感最强 |
| 🥈 | doubao-seedream-5-0-260128 | 风格多样，生成速度快 |

**提示词示例**:

❌ **不好**:
```
美女
```

✅ **好**:
```
一位30岁左右的东方女性，穿着优雅的白色旗袍，长黑发披肩，
站在江南古镇的石板街上，身后是古老的建筑，
前景有盛开的樱花，光线柔和，电影级质感，8K分辨率，
光影精致，细节丰富，色彩搭配协调优美
```

---

## 最佳实践

### 1. 提示词优化

**黄金法则 "5W1H"**:

- **WHO** (谁): 主体、人物、对象
- **WHAT** (什么): 动作、事件、发生什么
- **WHERE** (哪里): 场景、背景、环境
- **WHEN** (何时): 时间、光线、季节
- **WHY** (为什么): 情感、氛围、目的
- **HOW** (怎样): 风格、质感、效果

**模板**:

```
[主体描述] 在 [场景] 中 [动作描述]，
[光线/天气描述]，
[氛围/风格描述]，
[技术参数：分辨率、质感等]
```

### 2. 批量生成

**最佳实践**:

```javascript
const tasks = [];
const prompts = [
  "提示词1",
  "提示词2",
  "提示词3"
];

// 创建任务
for (const prompt of prompts) {
  const task = await api.generate({
    model: "wan2.7-t2v",
    prompt,
    params: { resolution: "1080p" }
  });
  tasks.push(task);
  await delay(2000); // 避免过快发送
}

// 监听进度
while (true) {
  for (const task of tasks) {
    const status = await api.getStatus(task.generation_id);
    if (status.status === "completed") {
      saveResult(status);
    }
  }
  await delay(5000);
}
```

### 3. 错误处理

**重试策略**:

```javascript
async function generateWithRetry(config, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    try {
      return await api.generate(config);
    } catch (error) {
      if (error.code === 4001) {
        // 信用不足，无需重试
        throw error;
      }
      if (i < maxRetries - 1) {
        await delay(1000 * Math.pow(2, i)); // 指数退避
      }
    }
  }
}
```

### 4. 模型选择决策树

```
需要生成什么？
 视频内容
   文字描述  选择 wan2.7-t2v ⭐
   图片生成视频  选择 wan2.7-i2v
   精确控制  选择 wan2.7-r2v
   快速迭代  选择 doubao-seedance-2-0-fast-260128

 编辑现有视频
   专业编辑  选择 wan2.7-videoedit ⭐
   基础调整  选择 happyhorse-1.0-video-edit

 静态图片
    高质量  选择 wan2.6-t2i ⭐
    快速生成  选择 doubao-seedream-5-0-260128
```

---

## 错误处理

### 常见错误代码

| 代码 | 含义 | 解决方案 |
|------|------|--------|
| 4001 | 信用不足 | 充值或选择消耗少的模型 |
| 4002 | 模型不可用 | 检查 API Key 配置，重启服务 |
| 4003 | 提示词过长 | 缩短提示词（最长4000字) |
| 4004 | 参数无效 | 检查参数格式和取值范围 |
| 5001 | 服务异常 | 等待或联系技术支持 |
| 5002 | 网络超时 | 检查网络，增加超时时间 |

### 错误响应示例

```json
{
  "code": 4001,
  "message": "错误：信用不足",
  "error": {
    "type": "INSUFFICIENT_CREDITS",
    "details": "本次需要 24 积分，当前余额: 10"
  }
}
```

### 日志查看

```bash
# 查看后端日志
tail -f backend/logs/server.log

# 搜索特定错误
grep "ERROR" backend/logs/server.log | tail -20
```

---

## FAQ

### Q: 如何选择最合适的模型？

**A**: 按以下优先级选择：

1. **最优先**: 看预算和时间
   - 预算充足 + 有时间  **wan2.7-t2v** 或 **wan2.6-t2i**
   - 预算有限 + 时间紧张  **doubao-seedance-2-0-fast-260128**

2. **需求明确**:
   - 文生视频  wan2.7-t2v
   - 图生视频  wan2.7-i2v  
   - 参考生视频  wan2.7-r2v
   - 视频编辑  wan2.7-videoedit
   - 文生图  wan2.6-t2i

### Q: 生成一个视频需要多长时间？

**A**: 通常 5-20 分钟：
- 排队中: 1-5 分钟
- 处理中: 3-12 分钟
- 优化渲染: 2-5 分钟

时间取决于分辨率、时长、服务器负载。

### Q: 一次可以生成多少个任务？

**A**: 无硬性限制，但建议：
- 单次创建  100 个任务
- 每个任务间隔  1 秒
- 并发查询  10 个

### Q: 生成失败如何重试？

**A**: 自动重试机制：
- 第一次失败  等待 1 秒后重试
- 第二次失败  等待 2 秒后重试
- 第三次失败  等待 4 秒后重试
- 第四次失败  返回错误

### Q: 如何获得最佳画质？

**A**: 遵循这些建议：

1. **选择高端模型**: wan2.7-* 系列
2. **提高分辨率**: 选择 1080p 或 4k
3. **增加时长**: 给模型更多"表现"的时间
4. **优化提示词**: 详细描述光线、材质、氛围
5. **使用参考图**: 上传参考提高风格一致性

### Q: 支持批量生成吗？

**A**: 完全支持。推荐流程：

```python
import requests
import time

BASE_URL = "http://localhost:8092/api"
TOKEN = "your_jwt_token"

# 1. 创建所有任务
task_ids = []
for i in range(10):
    resp = requests.post(
        f"{BASE_URL}/generate",
        headers={"Authorization": f"Bearer {TOKEN}"},
        json={
            "model": "wan2.7-t2v",
            "prompt": f"创意描述 {i+1}",
            "params": {"resolution": "1080p"}
        }
    )
    task_ids.append(resp.json()["data"]["generation_id"])
    time.sleep(1)

# 2. 轮询查询结果
results = {}
while len(results) < len(task_ids):
    for task_id in task_ids:
        if task_id in results:
            continue
        resp = requests.get(
            f"{BASE_URL}/generations/{task_id}",
            headers={"Authorization": f"Bearer {TOKEN}"}
        )
        status = resp.json()["data"]["status"]
        if status == "completed":
            results[task_id] = resp.json()["data"]
    time.sleep(5)

print(f"完成 {len(results)} 个任务")
```

### Q: 支持使用代理吗？

**A**: 支持，在 `.env` 中配置：

```env
HTTP_PROXY=http://user:pass@proxy.example.com:8080
HTTPS_PROXY=https://user:pass@proxy.example.com:8080
NO_PROXY=localhost,127.0.0.1
```

### Q: API 有速率限制吗？

**A**: 目前没有硬性限制，但建议：
- 单个用户:  100 个待处理任务
- 系统总数:  1000 个待处理任务
- QPS:  10 个请求/秒

### Q: 如何查看 API 使用统计？

**A**: 访问管理后台：
```
http://localhost:8092/admin/usage
```

查看：
- 总生成数
- 总消耗积分
- 按模型分类统计
- 按时间段统计

---

## 联系方式

- **技术支持**: support@guoyang.ai
- **问题反馈**: GitHub Issues
- **文档问题**: docs@guoyang.ai

---

**文档维护者**: AI 技术团队  
**最后更新**: 2026年6月4日  
**版本**: 1.0.0  
