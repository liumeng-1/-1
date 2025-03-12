package service

import (
	"fmt"
	"gale/utils/eventbus"
	"gale/utils/hashmap"
	"server/services/game/internal/modules/player/entity"
	"server/services/game/internal/modules/social/config"
	"server/services/game/internal/modules/social/model"

	"go.uber.org/atomic"
)

type TeamService interface {
	//创建队伍
	CreateTeam(player entity.Player) error
	//LeaveTeam 离开队伍
	LeaveTeam(player entity.Player) error

	//改变阵法
	ChangeFormation(player entity.Player, formation model.FormationInfo) error
	//交换队员位置
	SwapPosition(player entity.Player, playerID1, playerID2 uint32) error
	//转移队长
	TransferLeader(player entity.Player, newLeaderID uint32) error
	//申请加入队伍
	ApplyJoinTeam(player entity.Player, teamID uint32) error
	//设置队伍等级限制
	SetLevelLimit(player entity.Player, minLevel, maxLevel uint32) error
	//踢出队员
	KickMember(player entity.Player, targetPlayerID uint32) error
	//设置是否自动同意申请
	SetAutoAgree(player entity.Player, autoAgree bool) error
	//邀请玩家
	InvitePlayer(player entity.Player, targetPlayerID uint32) error
	//拒绝申请
	RejectApply(player entity.Player, targetPlayerID uint32) error
	//清空申请列表
	ClearApplyList(player entity.Player) error
	//同意申请
	AgreeApply(player entity.Player, targetPlayerID uint32) error
	//更换队标
	ChangeTeamLogo(player entity.Player, logoID int32) error
	//获取队伍信息
	GetTeamInfo(player entity.Player) (*model.Team, error)
	//同意队长转移
	AgreeTransferLeader(player entity.Player) error
}
type teamService struct {
	config      *config.Config
	eventbus    eventbus.Bus
	teams       *hashmap.Map[uint32, *model.Team]
	idGenerator *atomic.Uint32
}

// NewTeamService 创建队伍服务
func NewTeamService(config *config.Config, eventbus eventbus.Bus) TeamService {
	return &teamService{
		config:      config,
		eventbus:    eventbus,
		teams:       hashmap.New[uint32, *model.Team](),
		idGenerator: atomic.NewUint32(1),
	}
}

// 获取队伍信息
func (s *teamService) GetTeamInfo(player entity.Player) (*model.Team, error) {
	// 检查玩家是否在队伍中
	if !player.IsInTeam() {
		return nil, fmt.Errorf("玩家不在队伍中")
	}
	// 获取队伍信息
	team, exists := s.teams.Get(player.GetTeamID())
	if !exists {
		return nil, fmt.Errorf("队伍不存在")
	}
	return team, nil
}

// CreateTeam 创建队伍
func (s *teamService) CreateTeam(player entity.Player) error {
	// 检查玩家是否在队伍中
	if player.IsInTeam() {
		return fmt.Errorf("玩家已经在队伍中")
	}
	// 创建新队伍
	team := model.NewTeam(s.idGenerator.Inc(), player.GetID())
	// 保存队伍信息
	s.teams.Set(team.ID, team)
	//玩家设置队伍id
	player.SetTeamID(team.ID)
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("创建队伍成功！")
	return nil
}

// LeaveTeam 离开队伍
func (s *teamService) LeaveTeam(player entity.Player) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if team.IsLeader(player.GetID()) {
		// 如果是队长离开，则解散队伍
		s.teams.Del(team.ID)
		//TODO 发送解散队伍事件
		return nil
	}
	// 移除成员
	if !team.RemoveMember(player.GetID()) {
		return fmt.Errorf("玩家不在该队伍中")
	}
	//TODO 发送解散队伍事件
	player.SetTeamID(0)
	player.Tip("离开队伍成功！")
	s.eventbus.Publish("team.SendTeam", team)
	return nil
}

// ChangeFormation 改变阵法 外部要检查玩家阵法是否学会
func (s *teamService) ChangeFormation(player entity.Player, formation model.FormationInfo) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以改变阵法")
	}
	if !player.IsLearnFormation(uint8(formation)) {
		return fmt.Errorf("你还没有学会该阵法")
	}
	// 设置阵法
	team.Formation = formation
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("阵法改变成功！")
	return nil
}

// SwapPosition 交换队员位置
func (s *teamService) SwapPosition(player entity.Player, playerID1, playerID2 uint32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以调整队员位置")
	}
	// 交换位置
	if err := team.SwapMemberPosition(playerID1, playerID2); err != nil {
		return err
	}
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("位置交换成功！")
	return nil
}

// SetLevelLimit 设置队伍等级限制
func (s *teamService) SetLevelLimit(player entity.Player, minLevel, maxLevel uint32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以设置等级限制")
	}
	// 检查等级范围是否合法
	if minLevel > maxLevel && maxLevel != 0 {
		return fmt.Errorf("等级范围设置不合法")
	}
	// 设置等级限制
	team.MinLevel = minLevel
	team.MaxLevel = maxLevel
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("等级限制设置成功！")
	return nil
}

// 清空申请列表
func (s *teamService) ClearApplyList(player entity.Player) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以清空申请列表")
	}
	// 清空申请列表
	team.ClearApplyList()
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("申请列表清空成功！")
	return nil
}

// 拒绝申请 外部需要检查玩家是否在线是否在队伍中
func (s *teamService) RejectApply(player entity.Player, targetPlayerID uint32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以拒绝申请")
	}
	// 移除申请
	team.RemoveApply(targetPlayerID)
	s.eventbus.Publish("team.SendTeam", team)
	//TODO 通知玩家 发送拒绝申请事件
	return nil
}

// 同意申请 外部需要检查玩家是否在线是否在队伍中
func (s *teamService) AgreeApply(player entity.Player, targetPlayerID uint32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以同意申请")
	}
	// 检查是否在申请列表中
	if !team.IsApply(targetPlayerID) {
		return fmt.Errorf("玩家不在申请列表中")
	}
	// 同意申请
	if err := team.AgreeApply(targetPlayerID); err != nil {
		return err
	}
	s.eventbus.Publish("team.SendTeam", team)
	//TODO 发送同意申请事件
	return nil
}

// SetAutoAgree 设置是否自动同意申请
func (s *teamService) SetAutoAgree(player entity.Player, autoAgree bool) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以设置自动同意")
	}
	team.AutoAgree = autoAgree
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("自动同意设置成功！")
	return nil
}

// 更换队标
func (s *teamService) ChangeTeamLogo(player entity.Player, logoID int32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以更换队标")
	}
	// 检查是否购买了队标
	if !player.IsBuyTeamLogo(logoID) {
		return fmt.Errorf("你还没有购买该队标")
	}
	// 更换队标
	team.LogoID = logoID
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("队标更换成功！")
	return nil
}

// KickMember 踢出队员
func (s *teamService) KickMember(player entity.Player, targetPlayerID uint32) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以踢出队员")
	}
	// 不能踢出自己
	if player.GetID() == targetPlayerID {
		return fmt.Errorf("队长不能踢出自己")
	}
	// 移除成员
	if !team.RemoveMember(targetPlayerID) {
		return fmt.Errorf("玩家不在该队伍中")
	}
	s.eventbus.Publish("team.SendTeam", team)
	//TODO 通知被踢出的玩家
	player.Tip("踢出队员成功！")
	return nil
}

// ApplyJoinTeam 申请加入队伍
func (s *teamService) ApplyJoinTeam(player entity.Player, teamID uint32) error {
	// 检查玩家是否在队伍中
	if player.IsInTeam() {
		return fmt.Errorf("你已经在队伍中了无法申请加入队伍")
	}
	// 获取队伍信息
	team, exists := s.teams.Get(teamID)
	if !exists {
		return fmt.Errorf("申请的队伍不存在")
	}

	// 检查队伍是否已满
	if team.IsFull() {
		return fmt.Errorf("队伍已满")
	}
	// 检查玩家等级是否符合要求
	if player.GetLevel() < team.MinLevel || (team.MaxLevel > 0 && player.GetLevel() > team.MaxLevel) {
		return fmt.Errorf("玩家等级不符合要求")
	}
	// 检查是否在申请列表中
	if team.IsApply(player.GetID()) {
		return fmt.Errorf("你已经在申请列表中")
	}
	// 如果开启了自动同意，直接加入
	if team.AutoAgree {
		team.AddMember(player.GetID())
		s.eventbus.Publish("team.SendTeam", team)
		player.Tip("加入队伍成功！")
		return nil
	}
	// 添加申请
	team.AddApply(player.GetID())
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("你已经申请了加入队伍,等待队长同意")
	//TODO 通知队长
	return nil
}

// TransferLeader 转移队长
func (s *teamService) TransferLeader(player entity.Player, newLeaderID uint32) error {
	// 获取队伍信息
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 检查是否是队长
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以转移队长权限")
	}
	// 检查新队长是否在队伍中
	if !team.IsMember(newLeaderID) {
		return fmt.Errorf("新队长不在队伍中")
	}
	//TODO 发送转移队长事件

	return nil
}

// 同意队长转移
func (s *teamService) AgreeTransferLeader(player entity.Player) error {
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}
	// 转移队长
	team.TransferLeader(player.GetID())
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("队长转移成功！")
	return nil
}

// InvitePlayer 邀请玩家
func (s *teamService) InvitePlayer(player entity.Player, targetPlayerID uint32) error {
	// 获取队伍信息
	team, err := s.GetTeamInfo(player)
	if err != nil {
		return err
	}

	// 检查邀请者权限
	if !team.IsLeader(player.GetID()) {
		return fmt.Errorf("只有队长可以邀请玩家")
	}

	// 检查队伍是否已满
	if team.IsFull() {
		return fmt.Errorf("队伍已满")
	}
	// 发送邀请事件
	//TODO 发送邀请事件

	return nil
}

// 响应邀请
func (s *teamService) RespondInvite(player entity.Player, teamID uint32, accept bool) error {
	//根据id找队伍
	team, exists := s.teams.Get(teamID)
	if !exists {
		return fmt.Errorf("队伍已经解散")
	}
	if !accept {
		//TODO 发送拒绝邀请事件 通知队长
		return nil
	}
	// 同意邀请
	team.AddMember(player.GetID())
	s.eventbus.Publish("team.SendTeam", team)
	player.Tip("加入队伍成功！")
	return nil
}
