package model

// RefreshAttrs 刷新属性
func (p *Pet) RefreshAttrs() {
	if p.CombatAttrs == nil {
		p.CombatAttrs = &PetCombatAttrs{}
	}
	//TODO: 获取装备的属性加成

	//开始计算总加成

	// 计算伤害
	p.CombatAttrs.Damage = int32(float32(p.Level)*float32(p.BaseAttrs.Attack)*(14+10*p.GrowthRate)/7500 +
		float32(p.GrowthRate)*float32(p.Attrs.Strength) + 20)

	// 计算灵力
	p.Spirit = int32(float32(p.Level)*float32(p.BaseAttrs.Magic+1640)*(p.GrowthRate+1)/7500 +
		0.7*float32(p.Attrs.Magic) + 20 +
		float32(p.Attrs.Strength)*0.4 +
		float32(p.Attrs.Endurance)*0.2 +
		float32(p.Attrs.Vitality)*0.3)

	// 计算防御
	p.CombatAttrs.Defense = int32(float32(p.Level)*float32(p.BaseAttrs.Defense)/433 +
		p.GrowthRate*float32(p.Attrs.Endurance)*4/3)

	// 计算速度
	p.CombatAttrs.Speed = int32(float32(p.Attrs.Agility) * float32(p.BaseAttrs.Speed) / 1000)

	// 计算躲闪
	p.CombatAttrs.Dodge = int32(float32(p.Attrs.Agility) * float32(p.BaseAttrs.Dodge) / 1000)

	// 计算气血上限
	p.MaxHP = int32(float32(p.Level)*float32(p.BaseAttrs.Health)/1000+
		float32(p.GrowthRate)*float32(p.Attrs.Vitality)*10) + 10

	// 计算魔法上限
	p.MaxMP = int32(float32(p.Level)*float32(p.BaseAttrs.Magic)/2000 +
		float32(p.GrowthRate)*float32(p.Attrs.Magic)*2.5)

	// 命中等于伤害
	p.CombatAttrs.Hit = p.CombatAttrs.Damage

	// 处理内丹加成
	for _, dan := range p.Dans {
		switch dan.ID {
		case 1: // 迅敏
			p.CombatAttrs.Damage += dan.Level * 8
			p.CombatAttrs.Speed += dan.Level * 5
		case 4: // 静岳
			p.Spirit += dan.Level * 4
			p.MaxHP += dan.Level * 40
		case 7: // 矫健
			p.MaxHP += dan.Level * 30
			p.CombatAttrs.Speed += dan.Level * 3
		case 22: // 玄武躯
			p.MaxHP += dan.Level*100 + 200
		case 23: // 龙胄铠
			p.CombatAttrs.Defense += dan.Level * 12
		}
	}

	// 处理技能加成
	for _, skillID := range p.Skills {
		switch skillID {
		case 20095: // 灵山禅语
			p.MaxMP += 300 + int32(skillID)*50
		case 20118: // 净台妙谛
			p.MaxHP += int32(float32(p.Attrs.Vitality) * p.GrowthRate * 2)
		case 20133: // 溜之大吉
			p.CombatAttrs.Speed = int32(float32(p.CombatAttrs.Speed) * 1.2)
		case 1001: // 欣欣向荣
			if p.Element == 1 { // 木
				p.MaxHP = int32(float32(p.MaxHP) * 1.3)
			}
		case 1002: // 力大无穷（火）
			if p.Element == 2 { // 火
				p.CombatAttrs.Damage = int32(float32(p.CombatAttrs.Damage) * 1.05)
			}
		case 1003: // 力大无穷（水）
			if p.Element == 3 { // 水
				p.CombatAttrs.Damage = int32(float32(p.CombatAttrs.Damage) * 1.05)
			}
		case 1004: // 力大无穷（金）
			if p.Element == 4 { // 金
				p.CombatAttrs.Damage = int32(float32(p.CombatAttrs.Damage) * 1.05)
			}
		case 1005: // 力大无穷（土）
			if p.Element == 5 { // 土
				p.CombatAttrs.Damage = int32(float32(p.CombatAttrs.Damage) * 1.05)
			}
		}
	}

	// 不要更新 因为每次主服务接收到更新消息都会更新这里

}
