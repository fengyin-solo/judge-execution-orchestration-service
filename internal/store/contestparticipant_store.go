package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateContestParticipant(cp *model.ContestParticipant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.contestParticipants[cp.ID] = cp
	return nil
}

func (s *MemoryStore) GetContestParticipant(id string) (*model.ContestParticipant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp, ok := s.contestParticipants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cp, nil
}

func (s *MemoryStore) ListContestParticipants() []*model.ContestParticipant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ContestParticipant, 0, len(s.contestParticipants))
	for _, cp := range s.contestParticipants {
		list = append(list, cp)
	}
	return list
}

func (s *MemoryStore) UpdateContestParticipant(cp *model.ContestParticipant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contestParticipants[cp.ID]; !ok {
		return ErrNotFound
	}
	s.contestParticipants[cp.ID] = cp
	return nil
}

func (s *MemoryStore) DeleteContestParticipant(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contestParticipants[id]; !ok {
		return ErrNotFound
	}
	delete(s.contestParticipants, id)
	return nil
}
