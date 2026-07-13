package models

// StyleCategory 款式分类（如：日式/轻欧美/法式/可爱风）
type StyleCategory struct {
	BaseModel
	Name     string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Sort     int32  `gorm:"column:sort;not null;default:0;index:idx_style_categories_sort" json:"sort"`
	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_style_categories_is_active" json:"is_active"`
}

func (StyleCategory) TableName() string { return "style_categories" }

// Style 款式（作品）
type Style struct {
	BaseModel
	CategoryID uint64 `gorm:"column:category_id;not null;index:idx_styles_category_id" json:"category_id"`

	Name        string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description string `gorm:"column:description;type:varchar(255);not null;default:''" json:"description"`

	// 价格区间（分）
	MinPriceCents int64 `gorm:"column:min_price_cents;not null;default:0" json:"min_price_cents"`
	MaxPriceCents int64 `gorm:"column:max_price_cents;not null;default:0" json:"max_price_cents"`

	// 时长（分钟，预估）
	DurationMinutes int32 `gorm:"column:duration_minutes;not null;default:60" json:"duration_minutes"`

	// 可关联对应服务项目（可选）
	ServiceItemID *uint64 `gorm:"column:service_item_id;index:idx_styles_service_item_id" json:"service_item_id"`

	IsActive bool `gorm:"column:is_active;not null;default:1;index:idx_styles_is_active" json:"is_active"`
}

func (Style) TableName() string { return "styles" }

// StyleImage 款式图片（一期先存 URL，后续可接对象存储）
type StyleImage struct {
	BaseModel
	StyleID uint64 `gorm:"column:style_id;not null;index:idx_style_images_style_id" json:"style_id"`
	URL     string `gorm:"column:url;type:varchar(255);not null" json:"url"`
	Sort    int32  `gorm:"column:sort;not null;default:0;index:idx_style_images_sort" json:"sort"`
}

func (StyleImage) TableName() string { return "style_images" }

// StyleTag 款式标签（可选：如“显白”“法式”“猫眼”）
type StyleTag struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_style_tags_name" json:"name"`
}

func (StyleTag) TableName() string { return "style_tags" }

// StyleTagRelation 款式-标签关联
type StyleTagRelation struct {
	BaseModel
	StyleID uint64 `gorm:"column:style_id;not null;index:idx_style_tag_relations_style_id" json:"style_id"`
	TagID   uint64 `gorm:"column:tag_id;not null;index:idx_style_tag_relations_tag_id" json:"tag_id"`
}

func (StyleTagRelation) TableName() string { return "style_tag_relations" }
