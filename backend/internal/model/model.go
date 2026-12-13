package model

import "time"

type User struct {
	ID           uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Username     string    `json:"username" gorm:"size:50;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Topic struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	Description string    `json:"description" gorm:"type:text"`
	CreatedBy   *uint64   `json:"created_by" gorm:"index"`
	IsSystem    bool      `json:"is_system" gorm:"not null;default:false"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Creator     *User     `json:"-" gorm:"foreignKey:CreatedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

type Post struct {
	ID                uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	TopicID           uint64    `json:"topic_id" gorm:"not null;index;index:idx_posts_topic_faculty"`
	UserID            uint64    `json:"user_id" gorm:"not null;index"`
	Title             string    `json:"title" gorm:"size:200;not null"`
	Content           string    `json:"content" gorm:"type:text;not null"`
	Faculty           string    `json:"faculty" gorm:"size:50;not null;index;index:idx_posts_topic_faculty"`
	PartnerUniversity *string   `json:"partner_university" gorm:"size:150;index"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Topic             Topic     `json:"-" gorm:"foreignKey:TopicID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Author            User      `json:"-" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

type Comment struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	PostID    uint64    `json:"post_id" gorm:"not null;index"`
	UserID    uint64    `json:"user_id" gorm:"not null;index"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Post      Post      `json:"-" gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Author    User      `json:"-" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
