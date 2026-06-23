package po

import (
	"time"

	"ping_chat/pkg/entity"
)

type User struct {
	ID                       string     `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	Handle                   int32      `gorm:"column:handle;NOT NULL" json:"handle"`
	Nickname                 string     `gorm:"column:nickname;size:50;NOT NULL" json:"nickname"`
	Avatar                   string     `gorm:"column:avatar;size:200;NOT NULL;default:''" json:"avatar"`
	Bio                      string     `gorm:"column:bio;size:200;NOT NULL;default:''" json:"bio"`
	Phone                    *string    `gorm:"column:phone;size:20" json:"phone,omitempty"`
	Gender                   int16      `gorm:"column:gender;NOT NULL;default:0" json:"gender"`
	CountryCode              *string    `gorm:"column:country_code;size:10" json:"country_code,omitempty"`
	PasswordHash             *string    `gorm:"column:password_hash;size:255" json:"password_hash,omitempty"`
	LastLoginAt              time.Time  `gorm:"column:last_login_at;type:timestamptz;NOT NULL" json:"last_login_at"`
	IsVirtual                int16      `gorm:"column:is_virtual;NOT NULL;default:0" json:"is_virtual"`
	TenantID                 *string    `gorm:"column:tenant_id;type:uuid" json:"tenant_id,omitempty"`
	HandleRand               *int32     `gorm:"column:handle_rand" json:"handle_rand,omitempty"`
	Source                   int16      `gorm:"column:source;NOT NULL;default:1" json:"source"`
	LastSeen                 *time.Time `gorm:"column:last_seen;type:timestamptz" json:"last_seen,omitempty"`
	OnlineStatus             int16      `gorm:"column:online_status;NOT NULL;default:0" json:"online_status"`
	SourceInvitationID       *string    `gorm:"column:source_invitation_id;type:uuid" json:"source_invitation_id,omitempty"`
	OnboardingTaskStatus     string     `gorm:"column:onboarding_task_status;type:enum_users_onboarding_task_status;NOT NULL;default:'pending'" json:"onboarding_task_status"`
	Memo                     *string    `gorm:"column:memo;size:500" json:"memo,omitempty"`
	ShareLink                *string    `gorm:"column:share_link;size:255" json:"share_link,omitempty"`
	PushNotificationsEnabled bool       `gorm:"column:push_notifications_enabled;NOT NULL;default:true" json:"push_notifications_enabled"`
	entity.PostgresEntity
}

func (User) TableName() string {
	return "users"
}
