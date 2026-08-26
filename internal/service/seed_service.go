package service

import (
	"time"

	"onlinejudge/internal/model"
)

func (s *Service) SeedDemoData() error {
	u1, _ := s.CreateUser(model.User{Username: "admin", Email: "admin@oj.com", PasswordHash: "hash", Role: model.RoleAdmin, Rating: 2000})
	u2, _ := s.CreateUser(model.User{Username: "judge", Email: "judge@oj.com", PasswordHash: "hash", Role: model.RoleJudge, Rating: 1800})
	u3, _ := s.CreateUser(model.User{Username: "alice", Email: "alice@example.com", PasswordHash: "hash", Role: model.RoleContestant, Rating: 1500})
	u4, _ := s.CreateUser(model.User{Username: "bob", Email: "bob@example.com", PasswordHash: "hash", Role: model.RoleContestant, Rating: 1400})

	p1, _ := s.CreateProblem(model.Problem{Title: "两数之和", Description: "给定数组与目标值，返回两数下标。", Difficulty: model.DifficultyEasy, TimeLimitMs: 1000, MemoryLimitMb: 256, AuthorID: u1.ID, Tags: []string{"array", "hash-table"}})
	p2, _ := s.CreateProblem(model.Problem{Title: "最长回文子串", Description: "找出最长回文子串。", Difficulty: model.DifficultyMedium, TimeLimitMs: 1000, MemoryLimitMb: 256, AuthorID: u1.ID, Tags: []string{"dp", "string"}})
	p3, _ := s.CreateProblem(model.Problem{Title: "接雨水", Description: "计算能接多少雨水。", Difficulty: model.DifficultyHard, TimeLimitMs: 2000, MemoryLimitMb: 256, AuthorID: u2.ID, Tags: []string{"stack", "two-pointers"}})

	_, _ = s.CreateTestCase(model.TestCase{ProblemID: p1.ID, Input: "2 7 11 15\n9", ExpectedOutput: "0 1", Score: 50, IsSample: true})
	_, _ = s.CreateTestCase(model.TestCase{ProblemID: p1.ID, Input: "3 2 4\n6", ExpectedOutput: "1 2", Score: 50, IsSample: false})
	_, _ = s.CreateTestCase(model.TestCase{ProblemID: p2.ID, Input: "babad", ExpectedOutput: "bab", Score: 100, IsSample: true})
	_, _ = s.CreateTestCase(model.TestCase{ProblemID: p3.ID, Input: "0 1 0 2 1 0 1 3 2 1 2 1", ExpectedOutput: "6", Score: 100, IsSample: true})

	_, _ = s.CreateTag(model.Tag{Name: "array", Color: "#3b82f6"})
	_, _ = s.CreateTag(model.Tag{Name: "dp", Color: "#8b5cf6"})
	_, _ = s.CreateTag(model.Tag{Name: "hash-table", Color: "#10b981"})
	_, _ = s.CreateTag(model.Tag{Name: "stack", Color: "#f59e0b"})
	_, _ = s.CreateTag(model.Tag{Name: "string", Color: "#ef4444"})
	_, _ = s.CreateTag(model.Tag{Name: "two-pointers", Color: "#6366f1"})

	_, _ = s.CreateSubmission(model.Submission{ProblemID: p1.ID, UserID: u3.ID, Language: "go", Code: "0 1\n1 2"})
	_, _ = s.CreateSubmission(model.Submission{ProblemID: p2.ID, UserID: u3.ID, Language: "cpp", Code: "bab"})
	_, _ = s.CreateSubmission(model.Submission{ProblemID: p3.ID, UserID: u4.ID, Language: "python", Code: "6"})

	c, _ := s.CreateContest(model.Contest{Title: "周赛 #1", Description: "欢迎参加周赛", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour), CreatedBy: u1.ID})
	_, _ = s.CreateContestProblem(model.ContestProblem{ContestID: c.ID, ProblemID: p1.ID, SortOrder: 1, Score: 100})
	_, _ = s.CreateContestProblem(model.ContestProblem{ContestID: c.ID, ProblemID: p2.ID, SortOrder: 2, Score: 200})
	_, _ = s.CreateContestParticipant(model.ContestParticipant{ContestID: c.ID, UserID: u3.ID})
	_, _ = s.CreateContestParticipant(model.ContestParticipant{ContestID: c.ID, UserID: u4.ID})

	_, _ = s.CreateAnnouncement(model.Announcement{Title: "系统上线", Content: "OJ 系统已上线，欢迎使用。", Priority: model.PriorityHigh, CreatedBy: u1.ID})
	_, _ = s.CreateAnnouncement(model.Announcement{Title: "比赛通知", Content: "周赛将于今晚举行。", Priority: model.PriorityNormal, CreatedBy: u1.ID})

	_, _ = s.CreateDiscussion(model.Discussion{ProblemID: p1.ID, UserID: u3.ID, Title: "关于两数之和的解法", Content: "可以用哈希表做到 O(n)。"})
	_, _ = s.CreateDiscussion(model.Discussion{ProblemID: p2.ID, UserID: u4.ID, Title: "回文子串的 DP 思路", Content: "定义 dp[i][j] 表示子串是否为回文。"})

	s.log.Infof("演示数据初始化完成")
	return nil
}

func (s *Service) GetProblemTestCases(problemID string) ([]*model.TestCase, error) {
	if _, err := s.store.GetProblem(problemID); err != nil {
		return nil, err
	}
	all := s.store.ListTestCases()
	var result []*model.TestCase
	for _, tc := range all {
		if tc.ProblemID == problemID {
			result = append(result, tc)
		}
	}
	return result, nil
}

func (s *Service) BulkDeleteProblems(ids []string) (int, error) {
	deleted := 0
	for _, id := range ids {
		if err := s.store.DeleteProblem(id); err == nil {
			deleted++
		}
	}
	return deleted, nil
}

func (s *Service) BulkCreateTestCases(problemID string, cases []model.TestCase) (int, error) {
	created := 0
	for _, input := range cases {
		input.ProblemID = problemID
		if _, err := s.CreateTestCase(input); err == nil {
			created++
		}
	}
	return created, nil
}

func (s *Service) GetSubmissionJudgeResults(submissionID string) ([]*model.JudgeResult, error) {
	if _, err := s.store.GetSubmission(submissionID); err != nil {
		return nil, err
	}
	all := s.store.ListJudgeResults()
	var result []*model.JudgeResult
	for _, jr := range all {
		if jr.SubmissionID == submissionID {
			result = append(result, jr)
		}
	}
	return result, nil
}
