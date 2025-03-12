package service

import (
	"fmt"
	"gale/conf"
	"gale/log"
	"gale/utils/eventbus"

	"server/services/game/internal/modules/social/config"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

// PlayerService 玩家服务
type SocialService struct {
	GuildService
	TeamService
	ChatService
	config   *config.Config
	eventbus eventbus.Bus
}

// 编译期检查是否实现了 Service 接口
var _ Service = (*SocialService)(nil)

// NewSocialService 创建玩家服务
func NewSocialService(mongoDatabase *mongo.Database, redisClient *redis.Client, eventbus eventbus.Bus) Service {

	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "social"), config); err != nil {
		log.Errorf("加载账号配置失败: %v, 使用默认配置", err)
	}
	service := &SocialService{
		config:       config,
		eventbus:     eventbus,
		GuildService: NewGuildService(mongoDatabase, redisClient, config, eventbus),
		TeamService:  NewTeamService(config, eventbus),
		ChatService:  NewChatService(mongoDatabase, redisClient, config),
	}

	return service
}
