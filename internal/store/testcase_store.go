package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateTestCase(t *model.TestCase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.testCases[t.ID] = t
	return nil
}

func (s *MemoryStore) GetTestCase(id string) (*model.TestCase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.testCases[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListTestCases() []*model.TestCase {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TestCase, 0, len(s.testCases))
	for _, t := range s.testCases {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateTestCase(t *model.TestCase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.testCases[t.ID]; !ok {
		return ErrNotFound
	}
	s.testCases[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteTestCase(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.testCases[id]; !ok {
		return ErrNotFound
	}
	delete(s.testCases, id)
	return nil
}
