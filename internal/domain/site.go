package domain

import (
	"errors"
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
		return errors.New("site id and name are required")
	}
	if s.Latitude < -90 || s.Latitude > 90 {
		return errors.New("latitude out of range")
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		return errors.New("longitude out of range")
	}
	if len(s.Instruments) == 0 {
		return errors.New("at least one instrument is required")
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

// Clone returns a deep copy of s so callers cannot mutate the stored state
// through the Instruments slice header.
func (s Site) Clone() Site {
	c := s
	if s.Instruments != nil {
		c.Instruments = make([]string, len(s.Instruments))
		copy(c.Instruments, s.Instruments)
	}
	return c
}
