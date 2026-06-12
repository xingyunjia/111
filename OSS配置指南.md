# 阿里云OSS配置指南

## 问题说明
图片生成失败显示"上传结果失败"，原因是OSS（对象存储）配置不正确。

## 需要配置的内容
在 `backend/.env` 文件中修改以下配置：

### 必需配置
```env
# 1. OSS访问密钥
OSS_ACCESS_KEY_ID=您的AccessKey ID
OSS_ACCESS_KEY_SECRET=您的AccessKey Secret

# 2. OSS Bucket信息
OSS_ENDPOINT=oss-cn-beijing.aliyuncs.com
OSS_BUCKET_NAME=您的bucket名称
OSS_REGION=cn-beijing

# 3. 公网访问域名
OSS_PUBLIC_DOMAIN=https://您的bucket域名
```

## 获取方式

### 1. 获取AccessKey
1. 登录阿里云控制台：https://www.aliyun.com
2. 访问"AccessKey管理"：https://ram.console.aliyun.com/manage/ak
3. 创建AccessKey或使用已有的

### 2. 创建OSS Bucket
1. 访问OSS控制台：https://oss.console.aliyun.com
2. 点击"创建Bucket"
3. 填写以下信息：
   - Bucket名称：例如 `guoyang-ai-images`
   - 地域：选择靠近您的地区，例如 `华北2（北京）`
   - 存储类型：标准存储
   - ACL：公共读

### 3. 配置CORS（跨域访问）
如果前端和后端在不同域名，需要配置CORS：
1. 进入Bucket设置
2. 找到"跨域设置"
3. 添加规则：
   - 来源：`*`（生产环境应限制具体域名）
   - 允许Methods：`GET, POST, PUT, DELETE, HEAD, OPTIONS`
   - 允许Headers：`*`
   - 暴露Headers：`ETag, x-oss-request-id`

### 4. 配置公共读
1. 在Bucket的"权限管理"中
2. 设置"访问控制"为"公共读"

## 临时解决方案（开发环境）
如果您暂时没有阿里云OSS，可以使用本地文件存储作为替代。

## 配置完成后
1. 重启后端服务
2. 重新尝试生成图片

## 验证配置
后端启动时会显示：
```
OSS 初始化成功: bucket=您的bucket名称, region=cn-beijing, endpoint=oss-cn-beijing.aliyuncs.com
```

如果配置错误，会显示错误信息。
