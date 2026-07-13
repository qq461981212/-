package models

// MemberInvite 邀请码（裂变拓客）
type MemberInvite struct {
	BaseModel
	MemberID uint64 `gorm:"column:member_id;not null;uniqueIndex:uk_member_invites_member_id" json:"member_id"`
	Code     string `gorm:"column:code;type:varchar(32);not null;uniqueIndex:uk_member_invites_code" json:"code"`
}

func (MemberInvite) TableName() string { return "member_invites" }

// InviteRecord 邀请关系（仅记录首次绑定）
type InviteRecord struct {
	BaseModel
	InviterMemberID uint64 `gorm:"column:inviter_member_id;not null;index:idx_invite_records_inviter_member_id" json:"inviter_member_id"`
	InviteeMemberID uint64 `gorm:"column:invitee_member_id;not null;uniqueIndex:uk_invite_records_invitee_member_id" json:"invitee_member_id"`
}

func (InviteRecord) TableName() string { return "invite_records" }
