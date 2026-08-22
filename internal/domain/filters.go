package domain

import "strings"

type ObservationFilter struct {
	SiteID string
	Tag    string
	Target string
}

func (f ObservationFilter) Match(o Observation) bool {
	if f.SiteID != "" && o.SiteID != f.SiteID {
		return false
	}
	if f.Target != "" && !strings.EqualFold(o.Target, f.Target) {
		return false
	}
	if f.Tag != "" {
		for _, tag := range o.Tags {
			if strings.EqualFold(tag, f.Tag) {
				return true
			}
		}
		return false
	}
	return true
}
