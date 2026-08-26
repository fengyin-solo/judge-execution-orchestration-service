package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateDiscussion(d *model.Discussion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.discussions[d.ID] = d
	return nil
}

func (s *MemoryStore) GetDiscussion(id string) (*model.Discussion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.discussions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) ListDiscussions() []*model.Discussion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Discussion, 0, len(s.discussions))
	for _, d := range s.discussions {
		list = append(list, d)
	}
	return list
}

func (s *MemoryStore) UpdateDiscussion(d *model.Discussion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.discussions[d.ID]; !ok {
		return ErrNotFound
	}
	s.discussions[d.ID] = d
	return nil
}

func (s *MemoryStore) DeleteDiscussion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.discussions[id]; !ok {
		return ErrNotFound
	}
	delete(s.discussions, id)
	return nil
}
