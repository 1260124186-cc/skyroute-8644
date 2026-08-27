package domain

import (
	"fmt"
	"strings"
)

type Site struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	Instruments []string `json:"instruments"`
}

func (s Site) Validate() error {
	if strings.TrimSpace(s.ID) == "" || strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("site id and name are required: %w", ErrInvalid)
	}
	if s.Latitude < -90 || s.Latitude > 90 {
		return fmt.Errorf("latitude out of range: %w", ErrInvalid)
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		return fmt.Errorf("longitude out of range: %w", ErrInvalid)
	}
	if len(s.Instruments) == 0 {
		return fmt.Errorf("at least one instrument is required: %w", ErrInvalid)
	}
	return nil
}
func (s Site) Normalized() Site {
	s.ID = strings.TrimSpace(s.ID)
	s.Name = strings.TrimSpace(s.Name)
	out := make([]string, 0, len(s.Instruments))
	seen := map[string]bool{}
	for _, v := range s.Instruments {
		v = strings.ToLower(strings.TrimSpace(v))
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	s.Instruments = out
	return s
}
