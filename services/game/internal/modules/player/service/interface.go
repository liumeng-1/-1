package service

import (
	"context"
	"gale/engine"
	"server/services/game/internal/modules/player/entity"
	"server/services/game/internal/modules/player/model"

	"google.golang.org/protobuf/proto"
)

// Service 玩家服务接口
type Service interface {

	//创建玩家
	CreatePlayer(ctx context.Context, accountID uint32, name string, modelID int32) (*model.Player, error)
	//删除玩家
	DeletePlayer(ctx context.Context, playerID uint32)
	//获取玩家
	GetPlayer(ctx context.Context, playerID uint32) (*model.Player, error)
	//获取玩家实体
	GetPlayerEntity(playerID uint32) (entity.Player, bool)
	//玩家登录
	PlayerLogin(ctx context.Context, playerID uint32, conn engine.Connection) error
	//玩家登出
	PlayerLogout(ctx context.Context, playerID uint32)

	//获取所有在线玩家ID
	GetAllOnlinePlayerIDs() []uint32
	//判断玩家是否在线
	IsPlayerOnline(playerID uint32) bool
	//广播在线玩家
	BroadcastOnlinePlayers(msgID uint32, msg proto.Message)
	//广播门派玩家
	BroadcastSchoolPlayers(schoolID model.SchoolType, msgID uint32, msg proto.Message)
	//广播指定IDS
	BroadcastSpecifiedPlayers(playerIDs []uint32, msgID uint32, msg proto.Message)
	//发送消息
	SendProto(playerID uint32, msgID uint32, msg proto.Message)
}
