package subjectbuilder

import (
	"errors"
	"strings"
)

type Subject struct {
	Prefix     string
	AppID      string
	AppSubject string
}

func ParseSubject(subject string) (*Subject, error) {
	parts := strings.Split(subject, ".")
	if len(parts) < 2 {
		return nil, errors.New("invalid subject format")
	}

	sub := &Subject{
		Prefix: parts[0],
		AppID:  parts[1],
	}

	if len(parts) < 3 {
		return nil, errors.New("subject must contain at least 3 parts")
	}

	sub.AppSubject = strings.Join(parts[2:], ".")
	return sub, nil
}

func (s *Subject) GetCommand() string {
	parts := strings.Split(s.AppSubject, ".")
	if len(parts) < 3 {
		return ""
	}

	return parts[2]
}
