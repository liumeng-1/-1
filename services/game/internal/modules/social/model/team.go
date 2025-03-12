package model

import (
	"fmt"

	"time"
)

// 队伍最大人数
const TeamMaxSize = 5

// 阵法信息
type FormationInfo uint8

const (
	None        FormationInfo = iota // 无阵法
	DragonFly                        // 龙飞阵
	TigerWing                        // 虎翼阵
	BirdSoar                         // 鸟翔阵
	SnakeCoil                        // 蛇蟠阵
	CloudHang                        // 云垂阵
	WindRise                         // 风扬阵
	EarthLoad                        // 地载阵
	SkyOver                          // 天覆阵
	Thunder                          // 雷绝阵
	EagleScream                      // 鹰啸阵
)

// Team 队伍结构
type Team struct {
	ID        uint32        // 队伍ID
	LeaderID  uint32        // 队长ID
	LogoID    int32         // 队标ID
	Members   []Member      // 队伍成员列表
	ApplyList []Member      // 申请列表
	CreatedAt int64         // 创建时间
	MinLevel  uint32        // 最低等级限制
	MaxLevel  uint32        // 最高等级限制
	Formation FormationInfo // 阵法
	AutoAgree bool          // 是否自动同意申请
}

// Member 队伍成员
type Member struct {
	PlayerID uint32 // 玩家ID
	JoinTime int64  // 加入时间
	Position uint32 // 队伍中的位置编号
	IsOnline bool   // 是否在线
}

// NewTeam 创建新队伍
func NewTeam(id uint32, leaderID uint32) *Team {
	team := &Team{
		ID:        id,
		LeaderID:  leaderID,
		Members:   make([]Member, 0),
		ApplyList: make([]Member, 0),
		CreatedAt: time.Now().Unix(),
		Formation: None,
		MinLevel:  0,
		MaxLevel:  175,
		AutoAgree: false,
	}
	member := Member{
		PlayerID: leaderID,
		JoinTime: time.Now().Unix(),
		Position: 1,
		IsOnline: true,
	}

	team.Members = append(team.Members, member)
	return team
}

// 清空申请列表
func (t *Team) ClearApplyList() {
	t.ApplyList = make([]Member, 0)
}

// 添加申请
func (t *Team) AddApply(playerID uint32) {
	t.ApplyList = append(t.ApplyList, Member{
		PlayerID: playerID,
		JoinTime: time.Now().Unix(),
	})
}

// 移除申请
func (t *Team) RemoveApply(playerID uint32) {
	for i, m := range t.ApplyList {
		if m.PlayerID == playerID {
			t.ApplyList = append(t.ApplyList[:i], t.ApplyList[i+1:]...)
		}
	}
}

// 检查是否在申请列表中
func (t *Team) IsApply(playerID uint32) bool {
	for _, m := range t.ApplyList {
		if m.PlayerID == playerID {
			return true
		}
	}
	return false
}

// 同意申请
func (t *Team) AgreeApply(playerID uint32) error {
	if !t.IsApply(playerID) {
		return fmt.Errorf("玩家不在申请列表中")
	}
	// 移除申请
	t.RemoveApply(playerID)
	// 添加成员
	t.Members = append(t.Members, Member{
		PlayerID: playerID,
		JoinTime: time.Now().Unix(),
		Position: uint32(len(t.Members) + 1),
		IsOnline: true,
	})
	return nil
}

// 获取队员id组
func (t *Team) GetMemberIDs() []uint32 {
	ids := make([]uint32, 0)
	for _, m := range t.Members {
		ids = append(ids, m.PlayerID)
	}
	return ids
}

// 获取申请列表
func (t *Team) GetApplyList() []uint32 {
	ids := make([]uint32, 0)
	for _, m := range t.ApplyList {
		ids = append(ids, m.PlayerID)
	}
	return ids
}

// AddMember 添加队伍成员
func (t *Team) AddMember(playerID uint32) bool {
	if len(t.Members) >= TeamMaxSize {
		return false
	}
	// 检查是否已经在队伍中
	for _, m := range t.Members {
		if m.PlayerID == playerID {
			return false
		}
	}
	member := Member{
		PlayerID: playerID,
		JoinTime: time.Now().Unix(),
		Position: uint32(len(t.Members) + 1),
		IsOnline: true,
	}
	t.Members = append(t.Members, member)
	return true
}

// RemoveMember 移除队伍成员
func (t *Team) RemoveMember(playerID uint32) bool {
	for i, m := range t.Members {
		if m.PlayerID == playerID {
			// 移除成员
			t.Members = append(t.Members[:i], t.Members[i+1:]...)
			// 重新分配位置编号
			for j := i; j < len(t.Members); j++ {
				t.Members[j].Position = uint32(j + 1)
			}
			return true
		}
	}
	return false
}

// IsFull 检查队伍是否已满
func (t *Team) IsFull() bool {
	return len(t.Members) >= TeamMaxSize
}

// IsLeader 检查是否是队长
func (t *Team) IsLeader(playerID uint32) bool {
	return t.LeaderID == playerID
}

// GetMember 获取队伍成员信息
func (t *Team) GetMember(playerID uint32) *Member {
	for _, m := range t.Members {
		if m.PlayerID == playerID {
			return &m
		}
	}
	return nil
}

// IsMember 检查是否是队伍成员
func (t *Team) IsMember(playerID uint32) bool {
	for _, m := range t.Members {
		if m.PlayerID == playerID {
			return true
		}
	}
	return false
}

// SwapMemberPosition 交换队员位置
func (t *Team) SwapMemberPosition(playerID1, playerID2 uint32) error {
	var idx1, idx2 = -1, -1
	// 查找两个玩家的索引
	for i, m := range t.Members {
		if m.PlayerID == playerID1 {
			idx1 = i
		}
		if m.PlayerID == playerID2 {
			idx2 = i
		}
	}
	// 检查两个玩家是否都在队伍中
	if idx1 == -1 || idx2 == -1 {
		return fmt.Errorf("玩家不在队伍中")
	}
	// 交换位置
	t.Members[idx1].Position, t.Members[idx2].Position = t.Members[idx2].Position, t.Members[idx1].Position
	return nil
}

// TransferLeader 转移队长 队长id0
func (t *Team) TransferLeader(newLeaderID uint32) {
	// 交换队长的位置
	t.Members[0].PlayerID, t.Members[newLeaderID].PlayerID = t.Members[newLeaderID].PlayerID, t.Members[0].PlayerID
	// 更新队长ID
	t.LeaderID = newLeaderID
}
