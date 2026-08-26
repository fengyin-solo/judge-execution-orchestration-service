package model

import (
	"strings"
	"time"
)

const (
	RoleAdmin      = "admin"
	RoleJudge      = "judge"
	RoleContestant = "contestant"
)

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	Role         string    `json:"role"`
	Rating       int       `json:"rating"`
	CreatedAt    time.Time `json:"created_at"`
}

func (u *User) Validate() error {
	u.Username = strings.TrimSpace(u.Username)
	u.Email = strings.TrimSpace(u.Email)
	if u.Username == "" {
		return NewValidationError("username", "用户名不能为空")
	}
	if u.Email == "" {
		return NewValidationError("email", "邮箱不能为空")
	}
	if u.Role == "" {
		u.Role = RoleContestant
	}
	if u.Role != RoleAdmin && u.Role != RoleJudge && u.Role != RoleContestant {
		return NewValidationError("role", "用户角色不合法")
	}
	return nil
}

type UserFilter struct {
	Role    string
	Keyword string
}

func (f UserFilter) Match(u *User) bool {
	if f.Role != "" && u.Role != f.Role {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(u.Username), k) &&
			!strings.Contains(strings.ToLower(u.Email), k) {
			return false
		}
	}
	return true
}
