#  果漾AI Content Creation Platform

<div align="center">
  <a href="https://ai.xiaoye.io/" target="_blank">
    <img src="docs/screenshots/xiaoye.png" alt="XiaoYe API" width="96" />
  </a>
  <h3>XiaoYe API Gateway</h3>
  <p>A unified gateway for large model APIs with better pricing and stability. Supports 30+ mainstream providers including OpenAI, Claude, Gemini, DeepSeek, Qwen, Volcengine, and Moonshot AI.</p>
  <p><a href="https://ai.xiaoye.io/"><strong>Visit https://ai.xiaoye.io/</strong></a></p>
</div>

[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)

Open-source multi-modal AI content creation platform. Generate images and videos with Google Gemini, Volcengine Seedream/Seedance, and more.

**Live Demo: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)**

[English](#features) | [中文](README.md)

## Screenshots

| Inspiration | Generate |
|----------|-------------|
| ![Generate](docs/screenshots/generate.png) | ![Inspiration](docs/screenshots/inspiration.png) |

#  果漾AI Content Creation Platform

<div align="center">
  <a href="https://ai.xiaoye.io/" target="_blank">
    <img src="docs/screenshots/xiaoye.png" alt="XiaoYe API" width="96" />
  </a>
  <h3>XiaoYe API Gateway</h3>
  <p>A unified gateway for large model APIs with better pricing and stability. Supports 30+ mainstream providers including OpenAI, Claude, Gemini, DeepSeek, Qwen, Volcengine, and Moonshot AI.</p>
  <p><a href="https://ai.xiaoye.io/"><strong>Visit https://ai.xiaoye.io/</strong></a></p>
</div>

[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)

Open-source multi-modal AI content creation platform. Generate images and videos with Google Gemini, Volcengine Seedream/Seedance, and more.

**Live Demo: [https://muse-ai.nlink.vip/](https://muse-ai.nlink.vip/)**

[English](#features) | [中文](README.md)

## Screenshots

| Inspiration | Generate |
|----------|-------------|
| ![Generate](docs/screenshots/generate.png) | ![Inspiration](docs/screenshots/inspiration.png) |

## Features

- **Image Generation** — Multi-model support (Gemini, Seedream), reference images, resolution up to 4K
- **Video Generation** — Text-to-video & image-to-video (Seedance, Veo 3.1), async task polling
- **E-commerce Batch** — Batch product image generation with templates
- **Prompt Optimization** — AI-powered prompt rewriting via DeepSeek
- **Reverse Prompt** — Extract prompts from existing images
- **Inspiration Feed** — Community gallery with likes, remix, and moderation
- **Credit System** — License key redemption, daily check-in, invite rewards, online payment
- **User System** — Email registration/login, Linux.do OAuth, email binding
- **i18n** — Chinese & English

---

## 📋 API Functions & Database Schema

### I. API Function Modules

#### 1.1 User Authentication (`auth_handlers.go`)

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Send Verification Code | POST | `/api/send-code` | Send code for registration/login/password reset | `email_verifications` |
| User Registration | POST | `/api/register` | New user registration with 10 diamond bonus | `users`, `credit_transactions`, `invitation_records`, `user_notifications` |
| Password Reset | POST | `/api/reset-password` | Reset password via verification code | `users`, `email_verifications` |
| Email Login | POST | `/api/login` | Login with password or verification code | `users` |
| License Key Redeem | POST | `/api/redeem-key` | Redeem license key for diamonds | `users`, `licenses`, `credit_transactions` |
| Get User Info | GET | `/api/user/me` | Get current user information | `users` |
| Get Invitation Records | GET | `/api/user/invitations` | Get user invitation records and rewards | `users`, `invitation_records` |
| Get Credit Transactions | GET | `/api/user/credits/transactions` | Query diamond transaction history | `credit_transactions` |
| Daily Check-in | POST | `/api/user/checkin` | Daily check-in for diamonds | `users`, `credit_transactions` |
| Bind Email | POST | `/api/user/bind-email` | Bind email for OAuth users | `users`, `email_verifications` |

#### 1.2 AI Generation (`generate_handlers.go`)

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Image Generation | POST | `/api/generate` (type=image) | Text-to-image, image editing, inpainting | `users`, `generations`, `credit_transactions` |
| Video Generation | POST | `/api/generate` (type=video) | Text-to-video with first/last frame control | `users`, `generations`, `credit_transactions` |
| E-commerce Batch | POST | `/api/generate` (type=ecommerce) | Batch product images (5-15 outputs) | `users`, `generations`, `credit_transactions` |

#### 1.3 Inspiration Feed (`inspiration_handlers.go`)

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Share Generation | POST | `/api/inspiration/share/:id` | Share generation result to inspiration feed | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags`, `inspiration_review_logs` |
| Publish Inspiration | POST | `/api/inspiration/publish` | Publish from generation or upload | `inspiration_posts`, `inspiration_post_tags`, `inspiration_tags` |
| Get Inspiration List | GET | `/api/inspirations` | Get public inspiration list with filters | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags` |
| Get Liked Inspirations | GET | `/api/inspirations/liked` | Get user's liked inspirations | `inspiration_posts`, `inspiration_likes`, `users` |
| Get My Inspirations | GET | `/api/inspirations/mine` | Get user's published inspirations | `inspiration_posts`, `inspiration_likes`, `inspiration_post_tags`, `inspiration_tags` |
| Get Single Inspiration | GET | `/api/inspiration/:shareID` | Get single public inspiration | `inspiration_posts`, `users`, `inspiration_likes`, `inspiration_post_tags` |
| Like Inspiration | POST | `/api/inspiration/:shareID/like` | Like an inspiration post | `inspiration_posts`, `inspiration_likes` |
| Mark Remix | POST | `/api/inspiration/:shareID/remix` | Record remix count | `inspiration_posts` |
| Get Tags | GET | `/api/inspiration/tags` | Get available tags | `inspiration_tags` |

#### 1.4 Video Generation - 13 Models Supported

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Get Model List | GET | `/api/models` | Get available AI models | - |
| Get Pricing | GET | `/api/pricing` | Get pricing information | - |
| Video Task Polling | Cron Job | Every 10 seconds | Query video generation status | `generations` |

#### 1.5 Payment Module (`payment_handlers.go`)

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Create Payment Order | POST | `/api/user/payment/create` | Create Linux.do credit payment order | `payment_orders` |
| Payment Callback | GET | `/api/payment/notify/linuxdo` | Handle payment callback | `payment_orders`, `users`, `credit_transactions` |
| Check Order Status | GET | `/api/user/payment/status/:orderNo` | Query payment order status | `payment_orders` |

#### 1.6 Admin Module (`admin/`)

| Function | Method | Endpoint | Description | Related Tables |
|----------|--------|----------|-------------|---------------|
| Get User List | GET | `/api/admin/users` | Paginated user list with search | `users` |
| Update User | PUT | `/api/admin/users/:id` | Update user status, nickname, credits | `users`, `credit_transactions` |
| Get Inspiration Review List | GET | `/api/admin/inspirations` | Admin review list | `inspiration_posts`, `users` |
| Review Inspiration | PUT | `/api/admin/inspirations/:id/review` | Approve/reject inspiration | `inspiration_posts`, `inspiration_review_logs` |

---

### II. Database Schema

#### 2.1 Users Table `users`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | User ID |
| email | VARCHAR(255) | UNIQUE | Email address |
| password_hash | VARCHAR(255) | - | Password hash |
| linuxdo_id | VARCHAR(100) | UNIQUE | Linux.do OAuth ID |
| nickname | VARCHAR(100) | - | User nickname |
| avatar | VARCHAR(500) | - | Avatar URL |
| credits | INT | DEFAULT 0 | Available diamond balance |
| total_redeemed | INT | DEFAULT 0 | Total redeemed diamonds |
| usage_count | INT | DEFAULT 0 | Usage count |
| status | VARCHAR(20) | DEFAULT 'active' | User status |
| email_verified | BOOLEAN | DEFAULT false | Email verified |
| invite_code | VARCHAR(20) | UNIQUE | Invitation code |
| invited_by | BIGINT | NULL | Inviter ID |
| invite_count | INT | DEFAULT 0 | Invitation count |
| checkin_streak | INT | DEFAULT 0 | Check-in streak |
| last_checkin_date | DATE | NULL | Last check-in date |
| last_login_at | DATETIME | NULL | Last login time |
| created_at | DATETIME | - | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.2 Licenses Table `licenses`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | VARCHAR(36) | PRIMARY KEY | License ID |
| balance | INT | DEFAULT 0 | Remaining diamonds |
| status | VARCHAR(20) | DEFAULT 'active' | Status (active/disabled/redeemed) |
| expires_at | DATETIME | NULL | Expiration time |
| usage_count | INT | DEFAULT 0 | Usage count |
| redeemed_by | BIGINT | NULL | Redeemed user ID |
| redeemed_at | DATETIME | NULL | Redeemed time |
| original_key | TEXT | - | Original key |
| created_at | DATETIME | - | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.3 Email Verifications Table `email_verifications`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Record ID |
| email | VARCHAR(255) | INDEX | Email address |
| code | VARCHAR(10) | - | Verification code |
| type | VARCHAR(20) | - | Type (register/login/reset/bind) |
| expires_at | DATETIME | - | Expiration time |
| used | BOOLEAN | DEFAULT false | Used status |
| created_at | DATETIME | - | Created time |

#### 2.4 Credit Transactions Table `credit_transactions`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Transaction ID |
| user_id | BIGINT | INDEX, NOT NULL | User ID |
| delta | INT | NOT NULL | Diamond change (positive/negative) |
| balance_after | INT | NOT NULL | Balance after transaction |
| type | VARCHAR(40) | INDEX, NOT NULL | Transaction type |
| source | VARCHAR(40) | INDEX | Business source |
| source_id | VARCHAR(100) | INDEX | Business ID |
| note | VARCHAR(255) | - | Note |
| created_at | DATETIME | INDEX | Created time |

**Transaction Types**: `register_gift`, `invite_reward`, `daily_checkin`, `redeem`, `generate_cost`, `online_payment`, `admin_adjust`

#### 2.5 User Notifications Table `user_notifications`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Notification ID |
| user_id | BIGINT | INDEX, NOT NULL | User ID |
| biz_key | VARCHAR(100) | INDEX | Business unique key |
| title | VARCHAR(200) | NOT NULL | Notification title |
| summary | VARCHAR(500) | NOT NULL | Notification summary |
| content | TEXT | - | Notification content |
| is_read | BOOLEAN | DEFAULT false | Read status |
| created_at | DATETIME | INDEX | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.6 Invitation Records Table `invitation_records`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Record ID |
| inviter_id | BIGINT | INDEX | Inviter ID |
| invitee_id | BIGINT | INDEX | Invitee ID |
| invitee_email | VARCHAR(255) | - | Invitee email |
| credits_rewarded | INT | DEFAULT 10 | Reward diamonds |
| created_at | DATETIME | - | Created time |

#### 2.7 Generations Table `generations`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Generation ID |
| user_id | BIGINT | INDEX, NOT NULL | User ID |
| type | VARCHAR(20) | NOT NULL, DEFAULT 'image' | Type (image/video) |
| prompt | LONGTEXT | NOT NULL | Prompt text |
| reference_images | TEXT | - | Reference image URLs (JSON) |
| params | TEXT | - | Parameters (JSON) |
| images | TEXT | - | Output image URLs (JSON) |
| video_url | VARCHAR(500) | - | Output video URL |
| status | VARCHAR(20) | DEFAULT 'success', INDEX | Status |
| credits_cost | INT | DEFAULT 0 | Diamond cost |
| error_msg | TEXT | - | Error message |
| task_id | VARCHAR(100) | INDEX | Provider task ID |
| is_favorite | BOOLEAN | DEFAULT false, INDEX | Favorite status |
| created_at | DATETIME | INDEX | Created time |
| updated_at | DATETIME | - | Updated time |

**Status Values**: `generating`, `success`, `failed`, `queued`, `running`, `pending`, `expired`

#### 2.8 Payment Orders Table `payment_orders`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Order ID |
| user_id | BIGINT | INDEX, NOT NULL | User ID |
| order_no | VARCHAR(64) | UNIQUE, NOT NULL | Order number |
| provider | VARCHAR(30) | INDEX, NOT NULL | Payment provider |
| provider_trade_no | VARCHAR(100) | INDEX | Provider transaction ID |
| amount | VARCHAR(20) | NOT NULL | Amount |
| diamonds | INT | NOT NULL | Diamonds to redeem |
| plan_name | VARCHAR(50) | - | Plan name |
| status | VARCHAR(20) | DEFAULT 'pending', INDEX | Status |
| notify_data | TEXT | - | Callback data |
| paid_at | DATETIME | NULL | Paid time |
| created_at | DATETIME | INDEX | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.9 Inspiration Posts Table `inspiration_posts`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Post ID |
| share_id | VARCHAR(40) | UNIQUE, NOT NULL | Public share ID |
| user_id | BIGINT | INDEX, NOT NULL | Author ID |
| source_generation_id | BIGINT | UNIQUE | Source generation ID |
| source_type | VARCHAR(20) | INDEX, NOT NULL | Source type (generation/upload) |
| type | VARCHAR(20) | INDEX, NOT NULL | Type (image/video) |
| title | VARCHAR(200) | - | Title |
| description | VARCHAR(1000) | - | Description |
| prompt | LONGTEXT | - | Public prompt |
| params | TEXT | - | Parameters (JSON) |
| media_urls | TEXT | - | Media URLs (JSON) |
| cover_url | VARCHAR(1000) | - | Cover URL |
| status | VARCHAR(20) | INDEX, NOT NULL | Visibility (published/hidden) |
| review_status | VARCHAR(20) | INDEX, NOT NULL | Review status (approved/pending/rejected) |
| view_count | INT | DEFAULT 0 | View count |
| like_count | INT | DEFAULT 0 | Like count |
| remix_count | INT | DEFAULT 0 | Remix count |
| published_at | DATETIME | INDEX | Published time |
| created_at | DATETIME | INDEX | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.10 Inspiration Likes Table `inspiration_likes`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Like ID |
| user_id | BIGINT | INDEX, NOT NULL | User ID |
| post_id | BIGINT | INDEX, NOT NULL | Post ID |
| created_at | DATETIME | INDEX | Created time |

#### 2.11 Inspiration Tags Table `inspiration_tags`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Tag ID |
| name | VARCHAR(50) | UNIQUE, NOT NULL | Tag name |
| slug | VARCHAR(80) | UNIQUE, NOT NULL | Normalized slug |
| status | VARCHAR(20) | INDEX, NOT NULL | Status (active/blocked) |
| usage_count | INT | DEFAULT 0 | Usage count |
| created_at | DATETIME | INDEX | Created time |
| updated_at | DATETIME | - | Updated time |

#### 2.12 Inspiration Post Tags Table `inspiration_post_tags`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Relation ID |
| post_id | BIGINT | INDEX, NOT NULL | Post ID |
| tag_id | BIGINT | INDEX, NOT NULL | Tag ID |
| created_at | DATETIME | INDEX | Created time |

#### 2.13 Review Logs Table `inspiration_review_logs`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Log ID |
| post_id | BIGINT | INDEX, NOT NULL | Post ID |
| action | VARCHAR(30) | INDEX, NOT NULL | Action type |
| from_status | VARCHAR(20) | - | From status |
| to_status | VARCHAR(20) | - | To status |
| note | VARCHAR(1000) | - | Note |
| operator_source | VARCHAR(50) | - | Operator source |
| operator_id | VARCHAR(100) | - | Operator ID |
| created_at | DATETIME | INDEX | Created time |

#### 2.14 API Logs Table `api_logs`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Log ID |
| user_id | VARCHAR(255) | INDEX | User ID |
| endpoint | VARCHAR(255) | - | API endpoint |
| request_body | LONGTEXT | - | Request body |
| response_body | LONGTEXT | - | Response body |
| response_code | INT | - | HTTP status code |
| duration_ms | INT | - | Duration (ms) |
| created_at | DATETIME | INDEX | Created time |

#### 2.15 Image Records Table `image_records` (Legacy)

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Record ID |
| license_id | VARCHAR(255) | INDEX | License ID |
| prompt | LONGTEXT | - | Prompt |
| mode | VARCHAR(50) | INDEX | Mode |
| model_id | VARCHAR(100) | INDEX | Model ID |
| image_size | VARCHAR(50) | - | Image size |
| input_images | TEXT | - | Input images (JSON) |
| output_images | TEXT | - | Output images (JSON) |
| output_count | INT | DEFAULT 1 | Output count |
| credits_spent | INT | - | Credits spent |
| status | VARCHAR(50) | - | Status |
| error_message | TEXT | - | Error message |
| created_at | DATETIME | INDEX | Created time |

#### 2.16 Image Templates Table `image_templates`

| Column | Type | Constraint | Description |
|--------|------|------------|-------------|
| id | BIGINT | PRIMARY KEY | Template ID |
| name | VARCHAR(100) | - | Template name |
| icon | VARCHAR(10) | - | Template icon |
| description | VARCHAR(255) | - | Template description |
| prompt | LONGTEXT | - | Template prompt |
| preview_image | LONGTEXT | - | Preview image URL |
| before_image | LONGTEXT | - | Before image URL |
| is_active | BOOLEAN | DEFAULT true | Active status |
| sort_order | INT | DEFAULT 0 | Sort order |
| created_at | DATETIME | - | Created time |
| updated_at | DATETIME | - | Updated time |

---

### III. Check-in Reward Rules

| Check-in Streak | Diamond Reward |
|-----------------|----------------|
| Day 1 | 5 |
| Day 2 | 6 |
| Day 3 | 7 |
| Day 4 | 8 |
| Day 5 | 9 |
| Day 6 | 10 |
| Day 7 | 15 |

---

## Tech Stack

| Layer | Stack |
|-------|-------|
| Frontend | Vue 3, Naive UI, Pinia, Vue Router, Vite |
| Backend | Go (Gin), GORM, MySQL, JWT |
| AI Providers | Google Gemini, Volcengine (Doubao) |
| Storage | Alibaba Cloud OSS |
| Admin | Vue 3 SPA (separate build) |

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- Alibaba Cloud OSS bucket (for media storage)
- At least one AI provider API key (Google Gemini or Volcengine)

### Backend

```bash
cd backend
cp .env.example .env    # Edit .env with your configuration
go run main.go          # Starts on :8092
```

### Frontend

```bash
cd frontend
npm install
npm run dev             # Starts on http://localhost:5173
```

### Admin Panel

```bash
cd frontend-admin
npm install
npm run dev             # Starts on http://localhost:5174
```

## Configuration

All configuration is via environment variables. See [README.md](README.md#配置说明) for the full configuration reference.

## Deployment

### Production Build

```bash
# Frontend
cd frontend && npm run build        # Output: frontend/dist/

# Admin
cd frontend-admin && npm run build  # Output: frontend-admin/dist/

# Backend
cd backend && go build -o server main.go
```

Set `CORS_ORIGINS=https://your-domain.com` in your production `.env`.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the [AGPL-3.0](LICENSE). If you deploy a modified version as a network service, you must make the source code available to users of that service.
