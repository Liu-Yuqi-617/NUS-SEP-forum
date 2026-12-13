package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/model"
)

func Connect(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}

func Migrate(db *gorm.DB) error {
	// AutoMigrate is sufficient for the MVP and preserves existing rows.
	if err := db.AutoMigrate(&model.User{}, &model.Topic{}, &model.Post{}, &model.Comment{}); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	// Expression indexes enforce case-insensitive uniqueness at database level.
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_unique ON users (LOWER(username))`).Error; err != nil {
		return fmt.Errorf("create username index: %w", err)
	}
	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_topics_name_unique ON topics (LOWER(name))`).Error; err != nil {
		return fmt.Errorf("create topic name index: %w", err)
	}
	return nil
}

func SeedSystemTopics(db *gorm.DB) error {
	topics := []model.Topic{
		{Name: "Application", Description: "SEP application requirements, timelines, and advice.", IsSystem: true},
		{Name: "Pre-departure Preparation", Description: "Preparation before travelling to the host university.", IsSystem: true},
		{Name: "Course Mapping", Description: "Module selection and course mapping discussions.", IsSystem: true},
		{Name: "Accommodation", Description: "On-campus and off-campus accommodation advice.", IsSystem: true},
		{Name: "School Life", Description: "Campus culture, activities, and everyday student life.", IsSystem: true},
		{Name: "Visa", Description: "Visa applications and immigration-related preparation.", IsSystem: true},
		{Name: "Other", Description: "SEP discussions that do not fit another category.", IsSystem: true},
	}

	// The lookup makes seeding idempotent, so every server start is safe.
	return db.Transaction(func(tx *gorm.DB) error {
		for _, topic := range topics {
			var count int64
			if err := tx.Model(&model.Topic{}).Where("LOWER(name) = LOWER(?)", topic.Name).Count(&count).Error; err != nil {
				return fmt.Errorf("find system topic %q: %w", topic.Name, err)
			}
			if count == 0 {
				if err := tx.Create(&topic).Error; err != nil {
					return fmt.Errorf("create system topic %q: %w", topic.Name, err)
				}
			}
		}
		return nil
	})
}
