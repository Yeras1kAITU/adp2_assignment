package model

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	}
	return false
}

func (s Status) CanTransitionTo(newStatus Status) bool {
	if s == StatusDone {
		return false
	}
	return true
}
