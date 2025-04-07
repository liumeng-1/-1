package service

import (
	"fmt"
	"regexp"

)

// Validator 默认账号验证器
type Validator struct{}

// New 创建验证器
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateUsername 验证用户名
func (v *Validator) ValidateUsername(username string) error {
	if username == "" {
		return fmt.Errorf("账号不能为空")
	}

	// 用户名长度限制：4-16个字符
	if len(username) < 4 {
		return fmt.Errorf("账号长度不能小于4个字符")
	}
	if len(username) > 16 {
		return fmt.Errorf("账号长度不能大于16个字符")
	}

	// 用户名只能包含字母、数字、下划线
	pattern := `^[a-zA-Z0-9_]+$`
	matched, err := regexp.MatchString(pattern, username)
	if err != nil {
		return fmt.Errorf("系统错误: %w", err)
	}
	if !matched {
		return fmt.Errorf("账号只能包含字母、数字和下划线")
	}

	return nil
}

// ValidatePassword 验证密码
func (v *Validator) ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("密码不能为空")
	}

	// 密码长度限制：6-20个字符
	if len(password) < 6 {
		return fmt.Errorf("密码长度不能小于6个字符")
	}
	if len(password) > 20 {
		return fmt.Errorf("密码长度不能超过20个字符")
	}

	// 密码必须包含字母和数字
	hasLetter := false
	hasNumber := false
	for _, char := range password {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
			hasLetter = true
		} else if char >= '0' && char <= '9' {
			hasNumber = true
		}
	}

	if !hasLetter || !hasNumber {
		return fmt.Errorf("密码必须包含字母和数字")
	}
	return nil
}

// ValidateSecurityCode 验证安全码
func (v *Validator) ValidateSecurityCode(code string) error {
	if code == "" {
		return fmt.Errorf("安全码不能为空")
	}

	// 安全码长度限制：6位数字
	if len(code) < 6 {
		return fmt.Errorf("安全码长度必须大于6位")
	}

	// 验证是否全是数字
	for _, char := range code {
		if char < '0' || char > '9' {
			return fmt.Errorf("安全码只能包含数字")
		}
	}

	// 检查是否是连续数字或重复数字
	isSequential := true
	isRepeated := true
	for i := 1; i < len(code); i++ {
		if code[i] != code[i-1]+1 {
			isSequential = false
		}
		if code[i] != code[i-1] {
			isRepeated = false
		}
	}

	if isSequential {
		return fmt.Errorf("安全码不能是连续的数字")
	}
	if isRepeated {
		return fmt.Errorf("安全码不能是重复的数字")
	}

	return nil
}

// ValidateClientVersion 验证客户端版本
func (v *Validator) ValidateClientVersion(clientVersion string, serverVersion string) error {
	if clientVersion == "" {
		return fmt.Errorf("客户端版本号不能为空")
	}

	if clientVersion != serverVersion {
		return fmt.Errorf("当前版本: %s, 需要版本: %s", clientVersion, serverVersion)
	}

	return nil
}

// ValidateBanDuration 验证封禁时长
func (v *Validator) ValidateBanDuration(duration int64) error {
	if duration <= 0 {
		return fmt.Errorf("封禁时长必须大于0")
	}

	// 最长封禁时间(1年)
	const maxBanDuration = 365 * 24 * 60 * 60 // 秒
	if duration > maxBanDuration {
		return fmt.Errorf("封禁时长不能超过%d天", maxBanDuration/86400)
	}
	return nil
}

// ValidateBanReason 验证封禁原因
func (v *Validator) ValidateBanReason(reason string) error {
	if reason == "" {
		return fmt.Errorf("封禁原因不能为空")
	}
	if len(reason) > 100 {
		return fmt.Errorf("封禁原因不能超过100个字符")
	}
	return nil
}
