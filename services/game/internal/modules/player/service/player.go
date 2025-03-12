package service

import (
	"context"
	"fmt"
	"gale/conf"
	"gale/engine"
	"gale/log"
	"gale/utils/eventbus"
	"gale/utils/hashmap"
	"time"

	"server/services/game/internal/common/cache"
	"server/services/game/internal/common/utils"
	"server/services/game/internal/modules/player/config"
	"server/services/game/internal/modules/player/entity"
	"server/services/game/internal/pb"
	"server/services/game/internal/modules/player/model"
	socialModel "server/services/game/internal/modules/social/model"
	
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/proto"
)

// PlayerService 玩家服务
type PlayerService struct {
	cache         cache.Cache[uint32, *model.Player]
	config        *config.Config
	onlinePlayers *hashmap.Map[uint32, entity.Player]
	eventbus      eventbus.Bus
}

// 编译期检查是否实现了 Service 接口
var _ Service = (*PlayerService)(nil)

// NewPlayerService 创建玩家服务
func NewPlayerService(mongoDatabase *mongo.Database, redisClient *redis.Client, eventbus eventbus.Bus) Service {
	// 创建玩家缓存
	playerCache, err := cache.NewCache[uint32, *model.Player](
		cache.WithMongo(mongoDatabase.Collection("player")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("player"),
		cache.WithExpireTime(time.Hour*24), // 设置24小时过期
	)
	if err != nil {
		panic("创建player缓存失败:" + err.Error())
	}
	config := new(config.Config)
	if err := conf.LoadAndWatch(fmt.Sprintf("configs/%s.yaml", "player"), config); err != nil {
		log.Errorf("加载账号配置失败: %v, 使用默认配置", err)
	}
	service := &PlayerService{
		cache:         playerCache,
		config:        config,
		onlinePlayers: hashmap.New[uint32, entity.Player](),
		eventbus:      eventbus,
	}
	service.RegisterEvent()
	return service
}

// 注册监听
func (s *PlayerService) RegisterEvent() {
	//发送队伍消息
	if err := s.eventbus.Subscribe("player.SendTeam", func(team *socialModel.Team) {
		s.SendTeam(team)
	}); err != nil {
		log.Errorf("注册玩家发送队伍消息事件失败: %v", err)
	}
}

// CreatePlayer 创建角色
func (s *PlayerService) CreatePlayer(ctx context.Context, accountID uint32, name string, modelID int32) (*model.Player, error) {
	// 验证角色名称
	if err := utils.ValidatePlayerName(name); err != nil {
		return nil, err
	}

	// 检查角色模型是否存在
	modelInfo := model.GetModelInfo(modelID)
	if modelInfo == nil {
		return nil, fmt.Errorf("无效的角色模型")
	}

	// 检查角色名是否已存在
	exists, err := s.cache.FindOne(ctx, bson.M{"name": name})
	if err != nil && err != cache.ErrNotFound {
		return nil, fmt.Errorf("检查角色名失败: %w", err)
	}
	if exists != nil {
		return nil, fmt.Errorf("角色名已存在")
	}

	// 生成角色ID
	playerID, err := s.cache.GetNextID(ctx)
	if err != nil {
		return nil, fmt.Errorf("生成角色ID失败: %w", err)
	}

	// 创建角色
	player := model.NewPlayer(playerID, accountID, name, modelInfo, s.config)
	player.Calculate()
	// 保存到缓存
	if err := s.cache.Set(ctx, uint32(player.ID), player); err != nil {
		return nil, fmt.Errorf("保存角色失败: %w", err)
	}

	return player, nil
}

// 删除角色
func (s *PlayerService) DeletePlayer(ctx context.Context, playerID uint32) {
	if err := s.cache.Delete(ctx, playerID); err != nil {
		log.Errorf("删除角色失败: %v", err)
	}

}

func (s *PlayerService) PlayerLogin(ctx context.Context, playerID uint32, conn engine.Connection) error {
	player, err := s.cache.Get(ctx, playerID)
	if err != nil {
		return fmt.Errorf("获取玩家数据失败: %w", err)
	}
	// 检查玩家是否在线
	playerEntity, ok := s.onlinePlayers.Get(playerID)
	if ok {
		playerEntity.ForceOffline("您的账号已经在其它设备上登录，您被迫下线")
		//TODO 战斗 队伍 一些状态需要继承过去
	}
	playerEntity = entity.NewPlayerEntity(player, conn, s.config, s.cache, s.eventbus)
	if err := playerEntity.LoginGame(); err != nil {
		return err
	}

	s.onlinePlayers.Set(playerID, playerEntity)
	return nil
}

func (s *PlayerService) PlayerLogout(ctx context.Context, playerID uint32) {
	// 更新玩家登出时间
	playerEntity, ok := s.onlinePlayers.Get(playerID)
	if !ok {
		return
	}
	playerEntity.Offline()
	s.onlinePlayers.Del(playerID)
}

// GetPlayer 获取玩家数据
func (s *PlayerService) GetPlayer(ctx context.Context, playerID uint32) (*model.Player, error) {
	return s.cache.Get(ctx, playerID)
}

// 获取玩家实体
func (s *PlayerService) GetPlayerEntity(playerID uint32) (entity.Player, bool) {
	return s.onlinePlayers.Get(playerID)
}

// 获取所有在线玩家id
func (s *PlayerService) GetAllOnlinePlayerIDs() []uint32 {
	ids := make([]uint32, 0)
	s.onlinePlayers.Range(func(key uint32, value entity.Player) bool {
		ids = append(ids, key)
		return true
	})
	return ids
}

// 检查玩家是否在线
func (s *PlayerService) IsPlayerOnline(playerID uint32) bool {
	_, ok := s.onlinePlayers.Get(playerID)
	return ok
}

// 发送消息
func (s *PlayerService) SendProto(playerID uint32, msgID uint32, msg proto.Message) {
	player, ok := s.onlinePlayers.Get(playerID)
	if !ok {
		return
	}
	player.Send(msgID, msg)
}

// 广播在线玩家
func (s *PlayerService) BroadcastOnlinePlayers(msgID uint32, msg proto.Message) {
	s.onlinePlayers.Range(func(key uint32, value entity.Player) bool {
		value.Send(msgID, msg)
		return true
	})
}

// 广播门派玩家
func (s *PlayerService) BroadcastSchoolPlayers(schoolID model.SchoolType, msgID uint32, msg proto.Message) {
	s.onlinePlayers.Range(func(key uint32, value entity.Player) bool {
		if value.GetSchoolID() != model.SchoolType(0) && value.GetSchoolID() == schoolID {
			value.Send(msgID, msg)
		}
		return true
	})
}

// 广播指定IDS
func (s *PlayerService) BroadcastSpecifiedPlayers(playerIDs []uint32, msgID uint32, msg proto.Message) {
	for _, playerID := range playerIDs {
		player, ok := s.onlinePlayers.Get(playerID)
		if ok {
			player.Send(msgID, msg)
		}
	}
}

// 发送队伍消息
func (s *PlayerService) SendTeam(team *socialModel.Team) {
	members := make([]*pb.PlayerDisplayInfo, 0)
	applyList := make([]*pb.PlayerDisplayInfo, 0)
	
	for _, playerID := range team.GetMemberIDs() {
		player, ok := s.onlinePlayers.Get(playerID)
		if !ok {
			team.RemoveMember(playerID)
		}
		
		members = append(members,player.ToPlayerDisplayInfo())
		applyList = append(applyList,player.ToPlayerDisplayInfo())
	}
	msg := &pb.TeamInfoResponse{
		Id: team.ID,
		LogoId: team.LogoID,
		LeaderId: team.LeaderID,
		Formation: pb.FormationInfo(team.Formation),
		MinLevel: team.MinLevel,
		MaxLevel: team.MaxLevel,
		AutoAgree: team.AutoAgree,
		Members: members,
		ApplyList: applyList,
	}
	s.BroadcastSpecifiedPlayers(team.GetMemberIDs(), uint32(pb.MsgID_MSG_TeamInfoResponse), msg)
}
