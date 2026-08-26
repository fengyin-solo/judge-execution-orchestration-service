package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateAnnouncement(input model.Announcement) (*model.Announcement, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.CreatedBy); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("created_by", "创建者不存在")
		}
		return nil, err
	}
	a := &model.Announcement{
		ID:        idgen.Hex(),
		Title:     input.Title,
		Content:   input.Content,
		Priority:  input.Priority,
		Status:    input.Status,
		CreatedBy: input.CreatedBy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateAnnouncement(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAnnouncement(id string) (*model.Announcement, error) {
	return s.store.GetAnnouncement(id)
}

func (s *Service) ListAnnouncements(filter model.AnnouncementFilter, page, size int) ([]*model.Announcement, int, error) {
	all := s.store.ListAnnouncements()
	matched := make([]*model.Announcement, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Priority != matched[j].Priority {
			if matched[i].Priority == model.PriorityHigh {
				return true
			}
			if matched[j].Priority == model.PriorityHigh {
				return false
			}
			if matched[i].Priority == model.PriorityNormal {
				return true
			}
			return false
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Announcement{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAnnouncement(id string, input model.Announcement) (*model.Announcement, error) {
	a, err := s.store.GetAnnouncement(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		a.Title = input.Title
	}
	if input.Content != "" {
		a.Content = input.Content
	}
	if input.Priority != "" {
		a.Priority = input.Priority
	}
	if input.Status != "" {
		a.Status = input.Status
	}
	a.UpdatedAt = time.Now()
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAnnouncement(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAnnouncement(id string) error {
	return s.store.DeleteAnnouncement(id)
}
