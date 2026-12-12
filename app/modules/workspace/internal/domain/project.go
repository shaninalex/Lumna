package domain

import (
	"strings"
	"time"
)

type Project struct {
	ID          int
	Title       string
	WorkspaceId int
	OwnerId     int
	Meta        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewProject(title string, workspaceId, ownerId int, now time.Time) Project {
	return Project{
		Title:       title,
		WorkspaceId: workspaceId,
		OwnerId:     ownerId,
		CreatedAt:   now,
	}
}

func (p *Project) Rename(title string, now time.Time) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyProjectTitle
	}
	p.Title = title
	p.UpdatedAt = now
	return nil
}
