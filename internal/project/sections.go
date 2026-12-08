package project

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// ProjectSection is a Figma/FigJam-style visual organizing frame on the infinite canvas.
// Dragging a section moves all elements spatially enclosed inside it together.
type ProjectSection struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Width     float64 `json:"width"`
	Height    float64 `json:"height"`
	Color     string  `json:"color"` // paper | red | blue | green | yellow | purple
	ZIndex    int     `json:"zIndex,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

func (m *Manager) AddSection(sec ProjectSection) (*ProjectSection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	now := time.Now()
	if sec.ID == "" {
		sec.ID = fmt.Sprintf("sec-%d", now.UnixNano())
	}
	if strings.TrimSpace(sec.Title) == "" {
		sec.Title = fmt.Sprintf("区域 %02d", len(m.active.Sections)+1)
	}
	if sec.Width < 220 {
		sec.Width = 900
	}
	if sec.Height < 160 {
		sec.Height = 620
	}
	if sec.Color == "" {
		sec.Color = "paper"
	}
	sec.X = math.Round(sec.X)
	sec.Y = math.Round(sec.Y)
	sec.Width = math.Round(sec.Width)
	sec.Height = math.Round(sec.Height)
	ts := now.Format(time.RFC3339)
	sec.CreatedAt = ts
	sec.UpdatedAt = ts

	m.active.Sections = append(m.active.Sections, sec)
	m.active.UpdatedAt = ts
	if err := saveProjectFile(m.active); err != nil {
		return nil, err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	cp := sec
	return &cp, nil
}

func (m *Manager) UpdateSection(sec ProjectSection) (*ProjectSection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, errors.New("no active project")
	}
	for i := range m.active.Sections {
		if m.active.Sections[i].ID == sec.ID {
			cur := &m.active.Sections[i]
			if strings.TrimSpace(sec.Title) != "" {
				cur.Title = sec.Title
			}
			cur.X = math.Round(sec.X)
			cur.Y = math.Round(sec.Y)
			if sec.Width >= 180 {
				cur.Width = math.Round(sec.Width)
			}
			if sec.Height >= 120 {
				cur.Height = math.Round(sec.Height)
			}
			if sec.Color != "" {
				cur.Color = sec.Color
			}
			if sec.ZIndex != 0 {
				cur.ZIndex = sec.ZIndex
			}
			ts := time.Now().Format(time.RFC3339)
			cur.UpdatedAt = ts
			m.active.UpdatedAt = ts
			if err := saveProjectFile(m.active); err != nil {
				return nil, err
			}
			cp := *cur
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到区域框：%s", sec.ID)
}

func (m *Manager) DeleteSection(sectionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return errors.New("no active project")
	}
	idx := -1
	for i := range m.active.Sections {
		if m.active.Sections[i].ID == sectionID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("未找到区域框：%s", sectionID)
	}
	m.active.Sections = append(m.active.Sections[:idx], m.active.Sections[idx+1:]...)
	m.active.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := saveProjectFile(m.active); err != nil {
		return err
	}
	m.upsertRecentLocked(m.active)
	_ = m.saveWorkspaceConfigLocked()
	return nil
}
