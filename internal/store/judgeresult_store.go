package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateJudgeResult(j *model.JudgeResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.judgeResults[j.ID] = j
	return nil
}

func (s *MemoryStore) GetJudgeResult(id string) (*model.JudgeResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.judgeResults[id]
	if !ok {
		return nil, ErrNotFound
	}
	return j, nil
}

func (s *MemoryStore) ListJudgeResults() []*model.JudgeResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.JudgeResult, 0, len(s.judgeResults))
	for _, j := range s.judgeResults {
		list = append(list, j)
	}
	return list
}

func (s *MemoryStore) UpdateJudgeResult(j *model.JudgeResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.judgeResults[j.ID]; !ok {
		return ErrNotFound
	}
	s.judgeResults[j.ID] = j
	return nil
}

func (s *MemoryStore) DeleteJudgeResult(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.judgeResults[id]; !ok {
		return ErrNotFound
	}
	delete(s.judgeResults, id)
	return nil
}
