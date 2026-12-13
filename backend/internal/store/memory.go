package store

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/model"
)

var (
	ErrNotFound      = errors.New("resource not found")
	ErrConflict      = errors.New("resource already exists")
	ErrForbidden     = errors.New("operation forbidden")
	ErrTopicNotEmpty = errors.New("topic contains posts")
	ErrInvalidTopic  = errors.New("topic does not exist")
	ErrInvalidPost   = errors.New("post does not exist")
)

type Memory struct {
	mu sync.RWMutex

	users       map[uint64]model.User
	topics      map[uint64]model.Topic
	posts       map[uint64]model.Post
	comments    map[uint64]model.Comment
	nextUser    uint64
	nextTopic   uint64
	nextPost    uint64
	nextComment uint64
}

func NewMemory() *Memory {
	s := &Memory{
		users:       make(map[uint64]model.User),
		topics:      make(map[uint64]model.Topic),
		posts:       make(map[uint64]model.Post),
		comments:    make(map[uint64]model.Comment),
		nextUser:    1,
		nextTopic:   1,
		nextPost:    1,
		nextComment: 1,
	}
	s.seedTopics()
	return s
}

// The memory store mirrors production behaviour without requiring a database.
func (s *Memory) Name() string  { return "memory" }
func (s *Memory) Health() error { return nil }

func (s *Memory) seedTopics() {
	// System topics are always available and cannot be edited by users.
	for _, item := range []struct{ name, description string }{
		{"Application", "SEP application requirements, timelines, and advice."},
		{"Pre-departure Preparation", "Preparation before travelling to the host university."},
		{"Course Mapping", "Module selection and course mapping discussions."},
		{"Accommodation", "On-campus and off-campus accommodation advice."},
		{"School Life", "Campus culture, activities, and everyday student life."},
		{"Visa", "Visa applications and immigration-related preparation."},
		{"Other", "SEP discussions that do not fit another category."},
	} {
		now := time.Now().UTC()
		topic := model.Topic{ID: s.nextTopic, Name: item.name, Description: item.description, IsSystem: true, CreatedAt: now, UpdatedAt: now}
		s.topics[topic.ID] = topic
		s.nextTopic++
	}
}

func (s *Memory) CreateUser(username, passwordHash string) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, user := range s.users {
		if strings.EqualFold(user.Username, username) {
			return model.User{}, ErrConflict
		}
	}
	now := time.Now().UTC()
	user := model.User{ID: s.nextUser, Username: username, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}
	s.users[user.ID] = user
	s.nextUser++
	return user, nil
}

func (s *Memory) UserByUsername(username string) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, user := range s.users {
		if strings.EqualFold(user.Username, username) {
			return user, nil
		}
	}
	return model.User{}, ErrNotFound
}

func (s *Memory) ListTopics() ([]model.Topic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Topic, 0, len(s.topics))
	for _, topic := range s.topics {
		result = append(result, topic)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func (s *Memory) Topic(id uint64) (model.Topic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	topic, ok := s.topics[id]
	if !ok {
		return model.Topic{}, ErrNotFound
	}
	return topic, nil
}

func (s *Memory) CreateTopic(userID uint64, name, description string) (model.Topic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, topic := range s.topics {
		if strings.EqualFold(topic.Name, name) {
			return model.Topic{}, ErrConflict
		}
	}
	now := time.Now().UTC()
	owner := userID
	topic := model.Topic{ID: s.nextTopic, Name: name, Description: description, CreatedBy: &owner, CreatedAt: now, UpdatedAt: now}
	s.topics[topic.ID] = topic
	s.nextTopic++
	return topic, nil
}

func (s *Memory) UpdateTopic(id, userID uint64, name, description string) (model.Topic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	topic, ok := s.topics[id]
	if !ok {
		return model.Topic{}, ErrNotFound
	}
	if topic.IsSystem || topic.CreatedBy == nil || *topic.CreatedBy != userID {
		return model.Topic{}, ErrForbidden
	}
	for otherID, other := range s.topics {
		if otherID != id && strings.EqualFold(other.Name, name) {
			return model.Topic{}, ErrConflict
		}
	}
	topic.Name, topic.Description, topic.UpdatedAt = name, description, time.Now().UTC()
	s.topics[id] = topic
	return topic, nil
}

func (s *Memory) DeleteTopic(id, userID uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	topic, ok := s.topics[id]
	if !ok {
		return ErrNotFound
	}
	if topic.IsSystem || topic.CreatedBy == nil || *topic.CreatedBy != userID {
		return ErrForbidden
	}
	for _, post := range s.posts {
		if post.TopicID == id {
			return ErrTopicNotEmpty
		}
	}
	delete(s.topics, id)
	return nil
}

func (s *Memory) ListPosts(topicID uint64, faculty, university string) ([]model.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.topics[topicID]; !ok {
		return nil, ErrInvalidTopic
	}
	result := []model.Post{}
	for _, post := range s.posts {
		if post.TopicID != topicID || (faculty != "" && !strings.EqualFold(post.Faculty, faculty)) {
			continue
		}
		if university != "" && (post.PartnerUniversity == nil || !strings.EqualFold(*post.PartnerUniversity, university)) {
			continue
		}
		result = append(result, post)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result, nil
}

func (s *Memory) CreatePost(userID, topicID uint64, title, content, faculty string, university *string) (model.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.topics[topicID]; !ok {
		return model.Post{}, ErrInvalidTopic
	}
	now := time.Now().UTC()
	post := model.Post{ID: s.nextPost, TopicID: topicID, UserID: userID, Title: title, Content: content, Faculty: faculty, PartnerUniversity: university, CreatedAt: now, UpdatedAt: now}
	s.posts[post.ID] = post
	s.nextPost++
	return post, nil
}

func (s *Memory) Post(id uint64) (model.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	post, ok := s.posts[id]
	if !ok {
		return model.Post{}, ErrNotFound
	}
	return post, nil
}

func (s *Memory) UpdatePost(id, userID uint64, title, content, faculty string, university *string) (model.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	post, ok := s.posts[id]
	if !ok {
		return model.Post{}, ErrNotFound
	}
	if post.UserID != userID {
		return model.Post{}, ErrForbidden
	}
	post.Title, post.Content, post.Faculty, post.PartnerUniversity, post.UpdatedAt = title, content, faculty, university, time.Now().UTC()
	s.posts[id] = post
	return post, nil
}

func (s *Memory) DeletePost(id, userID uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	post, ok := s.posts[id]
	if !ok {
		return ErrNotFound
	}
	if post.UserID != userID {
		return ErrForbidden
	}
	delete(s.posts, id)
	for commentID, comment := range s.comments {
		if comment.PostID == id {
			delete(s.comments, commentID)
		}
	}
	return nil
}

func (s *Memory) ListComments(postID uint64) ([]model.Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.posts[postID]; !ok {
		return nil, ErrInvalidPost
	}
	result := []model.Comment{}
	for _, comment := range s.comments {
		if comment.PostID == postID {
			result = append(result, comment)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result, nil
}

func (s *Memory) CreateComment(userID, postID uint64, content string) (model.Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.posts[postID]; !ok {
		return model.Comment{}, ErrInvalidPost
	}
	now := time.Now().UTC()
	comment := model.Comment{ID: s.nextComment, PostID: postID, UserID: userID, Content: content, CreatedAt: now, UpdatedAt: now}
	s.comments[comment.ID] = comment
	s.nextComment++
	return comment, nil
}

func (s *Memory) UpdateComment(id, userID uint64, content string) (model.Comment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	comment, ok := s.comments[id]
	if !ok {
		return model.Comment{}, ErrNotFound
	}
	if comment.UserID != userID {
		return model.Comment{}, ErrForbidden
	}
	comment.Content, comment.UpdatedAt = content, time.Now().UTC()
	s.comments[id] = comment
	return comment, nil
}

func (s *Memory) DeleteComment(id, userID uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	comment, ok := s.comments[id]
	if !ok {
		return ErrNotFound
	}
	if comment.UserID != userID {
		return ErrForbidden
	}
	delete(s.comments, id)
	return nil
}
