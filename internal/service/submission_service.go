package service

import (
	"sort"
	"strings"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateSubmission(input model.Submission) (*model.Submission, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetProblem(input.ProblemID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("problem_id", "题目不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("user_id", "用户不存在")
		}
		return nil, err
	}
	if input.ContestID != "" {
		if _, err := s.store.GetContest(input.ContestID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("contest_id", "比赛不存在")
			}
			return nil, err
		}
	}
	sub := &model.Submission{
		ID:        idgen.Hex(),
		ProblemID: input.ProblemID,
		UserID:    input.UserID,
		ContestID: input.ContestID,
		Language:  input.Language,
		Code:      input.Code,
		Status:    model.SubmissionPending,
		Score:     0,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateSubmission(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Service) GetSubmission(id string) (*model.Submission, error) {
	return s.store.GetSubmission(id)
}

func (s *Service) ListSubmissions(filter model.SubmissionFilter, page, size int) ([]*model.Submission, int, error) {
	all := s.store.ListSubmissions()
	matched := make([]*model.Submission, 0, len(all))
	for _, sub := range all {
		if filter.Match(sub) {
			matched = append(matched, sub)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Submission{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateSubmission(id string, input model.Submission) (*model.Submission, error) {
	sub, err := s.store.GetSubmission(id)
	if err != nil {
		return nil, err
	}
	if input.Language != "" {
		sub.Language = input.Language
	}
	if input.Code != "" {
		sub.Code = input.Code
	}
	if input.Status != "" && model.SubmissionCanTransition(sub.Status, input.Status) {
		sub.Status = input.Status
	}
	if err := sub.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSubmission(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Service) DeleteSubmission(id string) error {
	return s.store.DeleteSubmission(id)
}

func (s *Service) JudgeSubmission(submissionID string) (*model.Submission, error) {
	sub, err := s.store.GetSubmission(submissionID)
	if err != nil {
		return nil, err
	}
	if sub.Status != model.SubmissionPending {
		return nil, model.NewValidationError("status", "仅 pending 状态可判题")
	}

	sub.Status = model.SubmissionJudging
	if err := s.store.UpdateSubmission(sub); err != nil {
		return nil, err
	}

	cases := s.store.ListTestCases()
	var problemCases []*model.TestCase
	for _, tc := range cases {
		if tc.ProblemID == sub.ProblemID {
			problemCases = append(problemCases, tc)
		}
	}
	sort.SliceStable(problemCases, func(i, j int) bool {
		if problemCases[i].CreatedAt.Equal(problemCases[j].CreatedAt) {
			return problemCases[i].ID < problemCases[j].ID
		}
		return problemCases[i].CreatedAt.Before(problemCases[j].CreatedAt)
	})

	totalScore := 0
	allAccepted := true
	finalStatus := model.SubmissionAccepted

	codeLines := strings.Split(strings.TrimSpace(sub.Code), "\n")
	for i, tc := range problemCases {
		verdict := model.SubmissionAccepted
		msg := "通过"
		if strings.TrimSpace(sub.Code) == "" {
			verdict = model.SubmissionCompileError
			msg = "代码为空"
			allAccepted = false
		} else if i >= len(codeLines) || strings.TrimSpace(codeLines[i]) != strings.TrimSpace(tc.ExpectedOutput) {
			verdict = model.SubmissionWrongAnswer
			msg = "输出不匹配"
			allAccepted = false
		}

		jr := &model.JudgeResult{
			ID:           idgen.Hex(),
			SubmissionID: sub.ID,
			TestCaseID:   tc.ID,
			Verdict:      verdict,
			TimeMs:       10,
			MemoryMb:     4,
			Message:      msg,
			CreatedAt:    time.Now(),
		}
		_ = s.store.CreateJudgeResult(jr)

		if verdict == model.SubmissionAccepted {
			totalScore += tc.Score
		} else {
			if finalStatus == model.SubmissionAccepted {
				finalStatus = verdict
			}
		}
	}

	if len(problemCases) == 0 {
		allAccepted = false
		finalStatus = model.SubmissionAccepted
	}
	if !allAccepted && finalStatus == model.SubmissionAccepted && len(problemCases) > 0 {
		finalStatus = model.SubmissionWrongAnswer
	}

	sub.Status = finalStatus
	sub.Score = totalScore
	if err := s.store.UpdateSubmission(sub); err != nil {
		return nil, err
	}

	if sub.ContestID != "" && sub.Status == model.SubmissionAccepted {
		_ = s.updateContestParticipantScore(sub.ContestID, sub.UserID)
	}

	return sub, nil
}

func (s *Service) updateContestParticipantScore(contestID, userID string) error {
	participants := s.store.ListContestParticipants()
	for _, p := range participants {
		if p.ContestID == contestID && p.UserID == userID {
			subs := s.store.ListSubmissions()
			score := 0
			for _, sub := range subs {
				if sub.ContestID == contestID && sub.UserID == userID && sub.Status == model.SubmissionAccepted {
					score += sub.Score
				}
			}
			p.Score = score
			_ = s.store.UpdateContestParticipant(p)
			break
		}
	}
	_ = s.recalcContestRanks(contestID)
	return nil
}

func (s *Service) recalcContestRanks(contestID string) error {
	participants := s.store.ListContestParticipants()
	var list []*model.ContestParticipant
	for _, p := range participants {
		if p.ContestID == contestID {
			list = append(list, p)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Score != list[j].Score {
			return list[i].Score > list[j].Score
		}
		return list[i].RegisteredAt.Before(list[j].RegisteredAt)
	})
	for i, p := range list {
		p.Rank = i + 1
		_ = s.store.UpdateContestParticipant(p)
	}
	return nil
}
