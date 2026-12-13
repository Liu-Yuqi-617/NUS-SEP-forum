package store

import "github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/model"

// Store keeps HTTP handlers independent from the persistence implementation.
// Production uses Postgres, while unit tests use the in-memory implementation.
type Store interface {
	Name() string
	Health() error
	CreateUser(username, passwordHash string) (model.User, error)
	UserByUsername(username string) (model.User, error)
	ListTopics() ([]model.Topic, error)
	Topic(id uint64) (model.Topic, error)
	CreateTopic(userID uint64, name, description string) (model.Topic, error)
	UpdateTopic(id, userID uint64, name, description string) (model.Topic, error)
	DeleteTopic(id, userID uint64) error
	ListPosts(topicID uint64, faculty, university string) ([]model.Post, error)
	CreatePost(userID, topicID uint64, title, content, faculty string, university *string) (model.Post, error)
	Post(id uint64) (model.Post, error)
	UpdatePost(id, userID uint64, title, content, faculty string, university *string) (model.Post, error)
	DeletePost(id, userID uint64) error
	ListComments(postID uint64) ([]model.Comment, error)
	CreateComment(userID, postID uint64, content string) (model.Comment, error)
	UpdateComment(id, userID uint64, content string) (model.Comment, error)
	DeleteComment(id, userID uint64) error
}
