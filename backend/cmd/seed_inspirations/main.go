package main

import (
	"fmt"
	"time"

	"google-ai-proxy/internal/db"
)

func main() {
	// 初始化数据库连接
	db.InitDB()

	// 检查是否已有数据
	var count int64
	db.DB.Model(&db.InspirationPost{}).Count(&count)
	if count > 0 {
		fmt.Printf("数据库中已有 %d 条灵感帖子，跳过初始化\n", count)
		return
	}

	// 创建测试数据
	testPosts := []db.InspirationPost{
		{
			ShareID:      "test001",
			UserID:       1,
			Type:         "image",
			Title:        "美丽的日落",
			Description:  "AI生成的美丽日落场景",
			Prompt:       "beautiful sunset over ocean, golden hour, photorealistic",
			MediaURLs:    `["https://picsum.photos/800/1200?random=1"]`,
			CoverURL:     "https://picsum.photos/800/1200?random=1",
			Tags:         `["nature", "sunset", "ocean"]`,
			Status:       "published",
			ReviewStatus: "approved",
			PublishedAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ShareID:      "test002",
			UserID:       1,
			Type:         "image",
			Title:        "未来城市",
			Description:  "赛博朋克风格的未来城市",
			Prompt:       "cyberpunk city at night, neon lights, futuristic buildings",
			MediaURLs:    `["https://picsum.photos/1200/800?random=2"]`,
			CoverURL:     "https://picsum.photos/1200/800?random=2",
			Tags:         `["cyberpunk", "city", "future"]`,
			Status:       "published",
			ReviewStatus: "approved",
			PublishedAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ShareID:      "test003",
			UserID:       2,
			Type:         "image",
			Title:        "梦幻森林",
			Description:  "神秘的魔法森林",
			Prompt:       "magical forest with glowing mushrooms, fantasy landscape",
			MediaURLs:    `["https://picsum.photos/800/1000?random=3"]`,
			CoverURL:     "https://picsum.photos/800/1000?random=3",
			Tags:         `["forest", "fantasy", "magic"]`,
			Status:       "published",
			ReviewStatus: "approved",
			PublishedAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ShareID:      "test004",
			UserID:       2,
			Type:         "image",
			Title:        "太空探索",
			Description:  "宇航员在太空中",
			Prompt:       "astronaut floating in space, stars, earth in background",
			MediaURLs:    `["https://picsum.photos/1000/1000?random=4"]`,
			CoverURL:     "https://picsum.photos/1000/1000?random=4",
			Tags:         `["space", "astronaut", "exploration"]`,
			Status:       "published",
			ReviewStatus: "approved",
			PublishedAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ShareID:      "test005",
			UserID:       1,
			Type:         "image",
			Title:        "山间小屋",
			Description:  "宁静的山间小屋",
			Prompt:       "cozy cabin in mountains, snow, winter landscape",
			MediaURLs:    `["https://picsum.photos/900/1200?random=5"]`,
			CoverURL:     "https://picsum.photos/900/1200?random=5",
			Tags:         `["mountains", "cabin", "winter"]`,
			Status:       "published",
			ReviewStatus: "approved",
			PublishedAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	// 插入数据
	for _, post := range testPosts {
		if err := db.DB.Create(&post).Error; err != nil {
			fmt.Printf("插入数据失败: %v\n", err)
			return
		}
	}

	fmt.Printf("成功插入 %d 条测试数据\n", len(testPosts))
}