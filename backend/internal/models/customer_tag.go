package models

// CustomerTag 客户标签（用于CRM筛选分组）
type CustomerTag struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_customer_tags_name" json:"name"`
}

func (CustomerTag) TableName() string { return "customer_tags" }

// MemberTagRelation 会员-标签关联
type MemberTagRelation struct {
	BaseModel
	MemberID uint64 `gorm:"column:member_id;not null;index:idx_member_tag_relations_member_id" json:"member_id"`
	TagID    uint64 `gorm:"column:tag_id;not null;index:idx_member_tag_relations_tag_id" json:"tag_id"`
}

func (MemberTagRelation) TableName() string { return "member_tag_relations" }
