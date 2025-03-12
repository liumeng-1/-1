package service

import (
	"context"
	"errors"
	"gale/log"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/social/config"
	"server/services/game/internal/modules/social/model"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

type ChatService interface {
	// CheckContent 检查聊天内容是否合法
	CheckContent(content string) error
	// FilterContent 过滤聊天内容，将敏感词替换为**
	FilterContent(senderID uint32, senderName string, content string, times int64, channel model.ChatType) *model.ChatMessage
}

type chatService struct {
	cache  cache.Cache[uint32, *model.ChatMessage]
	config *config.Config
}

// NewChatService 创建聊天服务
func NewChatService(mongoDatabase *mongo.Database, redisClient *redis.Client, config *config.Config) ChatService {
	chatCache, err := cache.NewCache[uint32, *model.ChatMessage](
		cache.WithMongo(mongoDatabase.Collection("chat")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("chat"),
		cache.WithExpireTime(time.Hour*24), // 设置24小时过期
	)
	if err != nil {
		panic("创建聊天缓存失败:" + err.Error())
	}
	return &chatService{
		config: config,
		cache:  chatCache,
	}
}

// CheckContent 检查聊天内容是否合法
func (s *chatService) CheckContent(content string) error {
	// 检查内容长度
	if len(content) > s.config.Chat.MaxContentLength {
		return errors.New("内容长度超过最大限制")
	}
	// 检查内容是否为空
	if len(strings.TrimSpace(content)) == 0 {
		return errors.New("内容不能为空")
	}
	return nil
}

// FilterContent 过滤聊天内容，将敏感词替换为**
func (s *chatService) FilterContent(senderID uint32, senderName string, content string, times int64, channel model.ChatType) *model.ChatMessage {

	chatMessage := &model.ChatMessage{
		SenderID:   senderID,
		SenderName: senderName,
		Content:    content,
		Timestamp:  time.Unix(times, 0),
		Channel:    channel,
	}
	if s.config.Chat.Enabled {
		id, err := s.cache.GetNextID(context.Background())
		if err != nil {
			log.Errorf("获取聊天缓存ID失败: %v", err)
			return nil
		}
		s.cache.Set(context.Background(), id, chatMessage)
	}
	// 遍历敏感词列表，替换敏感词
	filtered := chatMessage.Content
	for _, word := range s.config.Chat.FilterWords {
		filtered = strings.ReplaceAll(filtered, word, "**")
	}
	chatMessage.Content = filtered
	return chatMessage
}
