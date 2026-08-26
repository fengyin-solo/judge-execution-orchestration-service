package store

import (
	"sync"

	"onlinejudge/internal/model"
)

type MemoryStore struct {
	mu sync.RWMutex

	users               map[string]*model.User
	problems            map[string]*model.Problem
	testCases           map[string]*model.TestCase
	tags                map[string]*model.Tag
	submissions         map[string]*model.Submission
	judgeResults        map[string]*model.JudgeResult
	contests            map[string]*model.Contest
	contestProblems     map[string]*model.ContestProblem
	contestParticipants map[string]*model.ContestParticipant
	ratings             map[string]*model.Rating
	announcements       map[string]*model.Announcement
	discussions         map[string]*model.Discussion
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:               make(map[string]*model.User),
		problems:            make(map[string]*model.Problem),
		testCases:           make(map[string]*model.TestCase),
		tags:                make(map[string]*model.Tag),
		submissions:         make(map[string]*model.Submission),
		judgeResults:        make(map[string]*model.JudgeResult),
		contests:            make(map[string]*model.Contest),
		contestProblems:     make(map[string]*model.ContestProblem),
		contestParticipants: make(map[string]*model.ContestParticipant),
		ratings:             make(map[string]*model.Rating),
		announcements:       make(map[string]*model.Announcement),
		discussions:         make(map[string]*model.Discussion),
	}
}

var _ Store = (*MemoryStore)(nil)
