package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/model"
)

type Postgres struct{ db *gorm.DB }

func NewPostgres(db *gorm.DB) *Postgres { return &Postgres{db: db} }
func (s *Postgres) Name() string        { return "postgres" }
func (s *Postgres) Health() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return sqlDB.PingContext(ctx)
}

func (s *Postgres) CreateUser(username, passwordHash string) (model.User, error) {
	user := model.User{Username: username, PasswordHash: passwordHash}
	if err := s.db.Create(&user).Error; err != nil {
		return model.User{}, translateError(err)
	}
	return user, nil
}

func (s *Postgres) UserByUsername(username string) (model.User, error) {
	var user model.User
	if err := s.db.Where("LOWER(username) = LOWER(?)", username).First(&user).Error; err != nil {
		return model.User{}, translateError(err)
	}
	return user, nil
}

func (s *Postgres) ListTopics() ([]model.Topic, error) {
	var topics []model.Topic
	if err := s.db.Order("id ASC").Find(&topics).Error; err != nil {
		return nil, err
	}
	return topics, nil
}

func (s *Postgres) Topic(id uint64) (model.Topic, error) {
	var topic model.Topic
	if err := s.db.First(&topic, id).Error; err != nil {
		return model.Topic{}, translateError(err)
	}
	return topic, nil
}

func (s *Postgres) CreateTopic(userID uint64, name, description string) (model.Topic, error) {
	topic := model.Topic{Name: name, Description: description, CreatedBy: &userID}
	if err := s.db.Create(&topic).Error; err != nil {
		return model.Topic{}, translateError(err)
	}
	return topic, nil
}

func (s *Postgres) UpdateTopic(id, userID uint64, name, description string) (model.Topic, error) {
	var topic model.Topic
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&topic, id).Error; err != nil {
			return translateError(err)
		}
		if topic.IsSystem || topic.CreatedBy == nil || *topic.CreatedBy != userID {
			return ErrForbidden
		}
		if err := tx.Model(&topic).Updates(map[string]any{"name": name, "description": description}).Error; err != nil {
			return translateError(err)
		}
		return tx.First(&topic, id).Error
	})
	if err != nil {
		return model.Topic{}, translateError(err)
	}
	return topic, nil
}

func (s *Postgres) DeleteTopic(id, userID uint64) error {
	// Ownership and the empty-topic check share one transaction to avoid races.
	return s.db.Transaction(func(tx *gorm.DB) error {
		var topic model.Topic
		if err := tx.First(&topic, id).Error; err != nil {
			return translateError(err)
		}
		if topic.IsSystem || topic.CreatedBy == nil || *topic.CreatedBy != userID {
			return ErrForbidden
		}
		var count int64
		if err := tx.Model(&model.Post{}).Where("topic_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrTopicNotEmpty
		}
		return tx.Delete(&topic).Error
	})
}

func (s *Postgres) ListPosts(topicID uint64, faculty, university string) ([]model.Post, error) {
	var count int64
	if err := s.db.Model(&model.Topic{}).Where("id = ?", topicID).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrInvalidTopic
	}
	query := s.db.Where("topic_id = ?", topicID)
	if faculty != "" {
		query = query.Where("LOWER(faculty) = LOWER(?)", faculty)
	}
	if university != "" {
		query = query.Where("LOWER(partner_university) = LOWER(?)", university)
	}
	var posts []model.Post
	if err := query.Order("created_at DESC").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *Postgres) CreatePost(userID, topicID uint64, title, content, faculty string, university *string) (model.Post, error) {
	var count int64
	if err := s.db.Model(&model.Topic{}).Where("id = ?", topicID).Count(&count).Error; err != nil {
		return model.Post{}, err
	}
	if count == 0 {
		return model.Post{}, ErrInvalidTopic
	}
	post := model.Post{TopicID: topicID, UserID: userID, Title: title, Content: content, Faculty: faculty, PartnerUniversity: university}
	if err := s.db.Create(&post).Error; err != nil {
		return model.Post{}, translateError(err)
	}
	return post, nil
}

func (s *Postgres) Post(id uint64) (model.Post, error) {
	var post model.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return model.Post{}, translateError(err)
	}
	return post, nil
}

func (s *Postgres) UpdatePost(id, userID uint64, title, content, faculty string, university *string) (model.Post, error) {
	var post model.Post
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&post, id).Error; err != nil {
			return translateError(err)
		}
		if post.UserID != userID {
			return ErrForbidden
		}
		updates := map[string]any{"title": title, "content": content, "faculty": faculty, "partner_university": university}
		if err := tx.Model(&post).Updates(updates).Error; err != nil {
			return translateError(err)
		}
		return tx.First(&post, id).Error
	})
	if err != nil {
		return model.Post{}, translateError(err)
	}
	return post, nil
}

func (s *Postgres) DeletePost(id, userID uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var post model.Post
		if err := tx.First(&post, id).Error; err != nil {
			return translateError(err)
		}
		if post.UserID != userID {
			return ErrForbidden
		}
		// PostgreSQL cascades this deletion to the post's comments.
		return tx.Delete(&post).Error
	})
}

func (s *Postgres) ListComments(postID uint64) ([]model.Comment, error) {
	var count int64
	if err := s.db.Model(&model.Post{}).Where("id = ?", postID).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrInvalidPost
	}
	var comments []model.Comment
	if err := s.db.Where("post_id = ?", postID).Order("created_at ASC").Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

func (s *Postgres) CreateComment(userID, postID uint64, content string) (model.Comment, error) {
	var count int64
	if err := s.db.Model(&model.Post{}).Where("id = ?", postID).Count(&count).Error; err != nil {
		return model.Comment{}, err
	}
	if count == 0 {
		return model.Comment{}, ErrInvalidPost
	}
	comment := model.Comment{PostID: postID, UserID: userID, Content: content}
	if err := s.db.Create(&comment).Error; err != nil {
		return model.Comment{}, translateError(err)
	}
	return comment, nil
}

func (s *Postgres) UpdateComment(id, userID uint64, content string) (model.Comment, error) {
	var comment model.Comment
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&comment, id).Error; err != nil {
			return translateError(err)
		}
		if comment.UserID != userID {
			return ErrForbidden
		}
		if err := tx.Model(&comment).Update("content", content).Error; err != nil {
			return err
		}
		return tx.First(&comment, id).Error
	})
	if err != nil {
		return model.Comment{}, translateError(err)
	}
	return comment, nil
}

func (s *Postgres) DeleteComment(id, userID uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var comment model.Comment
		if err := tx.First(&comment, id).Error; err != nil {
			return translateError(err)
		}
		if comment.UserID != userID {
			return ErrForbidden
		}
		return tx.Delete(&comment).Error
	})
}

func translateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	// Hide driver-specific errors behind errors understood by the API layer.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return err
}
