# 本地存储目录

此目录用于存储用户上传的图片和视频文件。

## 目录结构

```
uploads/
├── images/               # 图片生成结果
├── videos/              # 视频文件
└── userupload/          # 用户上传文件
    ├── images/
    └── videos/
```

## 说明

- 系统启动时会自动创建这些目录
- 文件命名格式: `{timestamp}_{random}.{ext}`
- 本地存储模式: USE_LOCAL_STORAGE=true
