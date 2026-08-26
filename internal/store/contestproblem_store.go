package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateContestProblem(cp *model.ContestProblem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.contestProblems[cp.ID] = cp
	return nil
}

func (s *MemoryStore) GetContestProblem(id string) (*model.ContestProblem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp, ok := s.contestProblems[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cp, nil
}

func (s *MemoryStore) ListContestProblems() []*model.ContestProblem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ContestProblem, 0, len(s.contestProblems))
	for _, cp := range s.contestProblems {
		list = append(list, cp)
	}
	return list
}

func (s *MemoryStore) UpdateContestProblem(cp *model.ContestProblem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contestProblems[cp.ID]; !ok {
		return ErrNotFound
	}
	s.contestProblems[cp.ID] = cp
	return nil
}

func (s *MemoryStore) DeleteContestProblem(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contestProblems[id]; !ok {
		return ErrNotFound
	}
	delete(s.contestProblems, id)
	return nil
}
