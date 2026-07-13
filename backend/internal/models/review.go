package models

// Review 评价晒单（最小可用：星级+内容，可选图片URL）
type Review struct {
	BaseModel
	MemberID *uint64 `gorm:"column:member_id;index:idx_reviews_member_id" json:"member_id"`
	Phone    string  `gorm:"column:phone;type:varchar(32);not null;default:'';index:idx_reviews_phone" json:"phone"`

	OrderID *uint64 `gorm:"column:order_id;index:idx_reviews_order_id" json:"order_id"`

	Rating  int32  `gorm:"column:rating;not null;default:5" json:"rating"` // 1~5
	Content string `gorm:"column:content;type:varchar(500);not null;default:''" json:"content"`

	ImagesCSV string `gorm:"column:images_csv;type:varchar(1000);not null;default:''" json:"images_csv"`

	IsPublic bool `gorm:"column:is_public;not null;default:1;index:idx_reviews_is_public" json:"is_public"`
}

func (Review) TableName() string { return "reviews" }
