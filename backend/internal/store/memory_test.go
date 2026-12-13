package store

import (
	"errors"
	"testing"
)

func TestTopicRules(t *testing.T) {
	s := NewMemory()
	topics, err := s.ListTopics()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(topics); got != 7 {
		t.Fatalf("expected 7 system topics, got %d", got)
	}
	if err := s.DeleteTopic(1, 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected system topic deletion to be forbidden, got %v", err)
	}

	topic, err := s.CreateTopic(1, "Scholarships", "Funding advice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTopic(2, "SCHOLARSHIPS", "Duplicate"); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected case-insensitive conflict, got %v", err)
	}
	if _, err := s.UpdateTopic(topic.ID, 2, "Funding", "Other user"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected non-owner update to be forbidden, got %v", err)
	}
	if _, err := s.CreatePost(2, topic.ID, "Post", "Content", "SOC", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTopic(topic.ID, 1); !errors.Is(err, ErrTopicNotEmpty) {
		t.Fatalf("expected non-empty topic conflict, got %v", err)
	}
}

func TestPostAndCommentOwnership(t *testing.T) {
	s := NewMemory()
	post, err := s.CreatePost(1, 1, "Mapping", "Details", "SOC", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdatePost(post.ID, 2, "Changed", "No", "SOC", nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected post ownership check, got %v", err)
	}
	comment, err := s.CreateComment(2, post.ID, "Helpful")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteComment(comment.ID, 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected comment ownership check, got %v", err)
	}
	if err := s.DeletePost(post.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListComments(post.ID); !errors.Is(err, ErrInvalidPost) {
		t.Fatalf("expected deleted post to be missing, got %v", err)
	}
}
