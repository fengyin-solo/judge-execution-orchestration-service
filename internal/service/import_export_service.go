package service

import (
	"encoding/json"

	"onlinejudge/internal/model"
)

type ProblemImportBatch struct {
	Problems []model.Problem `json:"problems"`
}

func (s *Service) ImportProblems(batch ProblemImportBatch) (int, error) {
	created := 0
	for _, input := range batch.Problems {
		input.Status = model.ProblemDraft
		p, err := s.CreateProblem(input)
		if err != nil {
			s.log.Warnf("导入题目失败: %v", err)
			continue
		}
		created++
		s.log.Infof("导入题目成功: %s", p.ID)
	}
	return created, nil
}

type ContestExport struct {
	Contest      *model.Contest                `json:"contest"`
	Problems     []*model.ContestProblem       `json:"problems"`
	Participants []*model.ContestParticipant   `json:"participants"`
	Ratings      []*model.Rating               `json:"ratings"`
}

func (s *Service) ExportContest(contestID string) (*ContestExport, error) {
	contest, err := s.store.GetContest(contestID)
	if err != nil {
		return nil, err
	}
	export := &ContestExport{
		Contest:      contest,
		Problems:     make([]*model.ContestProblem, 0),
		Participants: make([]*model.ContestParticipant, 0),
		Ratings:      make([]*model.Rating, 0),
	}
	for _, cp := range s.store.ListContestProblems() {
		if cp.ContestID == contestID {
			export.Problems = append(export.Problems, cp)
		}
	}
	for _, p := range s.store.ListContestParticipants() {
		if p.ContestID == contestID {
			export.Participants = append(export.Participants, p)
		}
	}
	for _, r := range s.store.ListRatings() {
		if r.ContestID == contestID {
			export.Ratings = append(export.Ratings, r)
		}
	}
	return export, nil
}

func (s *Service) ExportContestJSON(contestID string) ([]byte, error) {
	export, err := s.ExportContest(contestID)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(export, "", "  ")
}
