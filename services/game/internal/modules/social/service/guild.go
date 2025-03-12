package service

import (
	"context"
	"errors"
	"gale/utils/eventbus"
	"server/services/game/internal/common/cache"
	"server/services/game/internal/modules/social/config"
	"server/services/game/internal/modules/social/model"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

type GuildService interface {
	// CreateGuild 创建帮派
	CreateGuild(ctx context.Context, name string, founder string) (*model.Guild, error)
	// DisbandGuild 解散帮派
	DisbandGuild(ctx context.Context, guildID uint32) error
	// GetGuild 获取帮派信息
	GetGuild(ctx context.Context, guildID uint32) (*model.Guild, error)
	// AddMember 添加成员
	AddMember(ctx context.Context, guildID uint32, member *model.GuildMember) error
	// RemoveMember 移除成员
	RemoveMember(ctx context.Context, guildID uint32, memberID uint32) error
	// ChangeRole 更改职位
	ChangeRole(ctx context.Context, guildID uint32, memberID uint32, role model.GuildRole) error
	// BroadcastMessage 广播帮派消息
	BroadcastMessage(ctx context.Context, guildID uint32, message string) error
	// ApplyJoin 申请加入帮派
	ApplyJoin(ctx context.Context, guildID uint32, member *model.GuildMember) error
	// ApproveJoin 批准加入帮派
	ApproveJoin(ctx context.Context, guildID uint32, memberID uint32) error
	// RejectJoin 拒绝加入帮派
	RejectJoin(ctx context.Context, guildID uint32, memberID uint32) error
	// GetGuildList 获取帮派列表
	GetGuildList(ctx context.Context) ([]*model.Guild, error)
	// UpdateGuild 更新帮派信息
	UpdateGuild(ctx context.Context, guild *model.Guild) error

}
type guildService struct {
	guildCache cache.Cache[uint32, *model.Guild]
	config     *config.Config
	eventbus   eventbus.Bus
}

func NewGuildService(mongoDatabase *mongo.Database, redisClient *redis.Client, config *config.Config, eventbus eventbus.Bus) GuildService {
	guildCache, err := cache.NewCache[uint32, *model.Guild](
		cache.WithMongo(mongoDatabase.Collection("guild")),
		cache.WithRedis(redisClient),
		cache.WithLevel(cache.AllLevels),
		cache.WithKeyPrefix("guild"),
		cache.WithExpireTime(time.Hour*24), // 设置24小时过期
	)
	if err != nil {
		panic("创建帮派缓存失败:" + err.Error())
	}
	service := &guildService{
		guildCache: guildCache,
		config:     config,
		eventbus:   eventbus,
	}
	return service
}

// CreateGuild 创建帮派
func (s *guildService) CreateGuild(ctx context.Context, name string, founder string) (*model.Guild, error) {
	// 生成帮派ID
	id, err := s.guildCache.GetNextID(ctx)
	if err != nil {
		return nil, err
	}
	
	// 创建帮派
	guild := model.NewGuild(id, name, founder)
	
	// 保存到缓存
	if err := s.guildCache.Set(ctx, id, guild); err != nil {
		return nil, err
	}
	
	return guild, nil
}

// DisbandGuild 解散帮派
func (s *guildService) DisbandGuild(ctx context.Context, guildID uint32) error {
	// 获取帮派信息
	_, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 删除帮派
	return s.guildCache.Delete(ctx, guildID)
}

// GetGuild 获取帮派信息
func (s *guildService) GetGuild(ctx context.Context, guildID uint32) (*model.Guild, error) {
	return s.guildCache.Get(ctx, guildID)
}

// AddMember 添加成员
func (s *guildService) AddMember(ctx context.Context, guildID uint32, member *model.GuildMember) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 检查是否满员
	if guild.IsFull() {
		return errors.New("帮派已满员")
	}
	
	// 添加成员
	if !guild.AddMember(member) {
		return errors.New("添加成员失败")
	}
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// RemoveMember 移除成员
func (s *guildService) RemoveMember(ctx context.Context, guildID uint32, memberID uint32) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 移除成员
	if !guild.RemoveMember(memberID) {
		return errors.New("成员不存在")
	}
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// ChangeRole 更改职位
func (s *guildService) ChangeRole(ctx context.Context, guildID uint32, memberID uint32, role model.GuildRole) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 更改职位
	if !guild.ChangeRole(memberID, role) {
		return errors.New("成员不存在")
	}
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// BroadcastMessage 广播帮派消息
func (s *guildService) BroadcastMessage(ctx context.Context, guildID uint32, message string) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 广播消息给所有在线成员
	for _, member := range guild.Members {
		if member.Online {
			// 使用事件总线发送消息
			s.eventbus.Publish("player.Send", []uint32{member.ID}, uint32(0), message)
		}
	}
	
	return nil
}

// ApplyJoin 申请加入帮派
func (s *guildService) ApplyJoin(ctx context.Context, guildID uint32, member *model.GuildMember) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 检查是否已申请
	if guild.HasApplied(member.ID) {
		return errors.New("已经申请过该帮派")
	}
	
	// 检查是否满员
	if guild.IsFull() {
		return errors.New("帮派已满员")
	}
	
	// 添加到申请列表
	guild.Applicants = append(guild.Applicants, member)
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// ApproveJoin 批准加入帮派
func (s *guildService) ApproveJoin(ctx context.Context, guildID uint32, memberID uint32) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 查找申请者
	var applicant *model.GuildMember
	var applicantIndex int
	for i, a := range guild.Applicants {
		if a.ID == memberID {
			applicant = a
			applicantIndex = i
			break
		}
	}
	
	if applicant == nil {
		return errors.New("申请者不存在")
	}
	
	// 检查是否满员
	if guild.IsFull() {
		return errors.New("帮派已满员")
	}
	
	// 从申请列表中移除
	guild.Applicants = append(guild.Applicants[:applicantIndex], guild.Applicants[applicantIndex+1:]...)
	
	// 添加到成员列表
	guild.AddMember(applicant)
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// RejectJoin 拒绝加入帮派
func (s *guildService) RejectJoin(ctx context.Context, guildID uint32, memberID uint32) error {
	// 获取帮派信息
	guild, err := s.GetGuild(ctx, guildID)
	if err != nil {
		return err
	}
	
	// 查找申请者
	var applicantIndex = -1
	for i, a := range guild.Applicants {
		if a.ID == memberID {
			applicantIndex = i
			break
		}
	}
	
	if applicantIndex == -1 {
		return errors.New("申请者不存在")
	}
	
	// 从申请列表中移除
	guild.Applicants = append(guild.Applicants[:applicantIndex], guild.Applicants[applicantIndex+1:]...)
	
	// 保存更新
	return s.guildCache.Set(ctx, guildID, guild)
}

// GetGuildList 获取帮派列表
func (s *guildService) GetGuildList(ctx context.Context) ([]*model.Guild, error) {
	// 从缓存中获取所有帮派
	// 注意：这里需要实现一个方法来获取所有帮派，可能需要修改cache接口
	// 这里简单返回空列表
	return []*model.Guild{}, nil
}

// UpdateGuild 更新帮派信息
func (s *guildService) UpdateGuild(ctx context.Context, guild *model.Guild) error {
	return s.guildCache.Set(ctx, guild.ID, guild)
}
