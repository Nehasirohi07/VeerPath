package veteran

import (
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("veteran profile not found")
	ErrAlreadyExist = errors.New("veteran profile already exists")
	ErrInvalidInput = errors.New("Invalid veteran profile input")
)

type ServiceBranch string

const (
	BranchArmy     ServiceBranch = "ARMY"
	BranchNavy     ServiceBranch = "NAVY"
	BranchAirForce ServiceBranch = "AIR-FORCE"
)

type Consent struct {
	AIProcessingAllowed bool      `json:"ai_processing_allowed"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type Profile struct {
	ID             string        `json:"id"`
	UserID         string        `json:"user_id"`
	ServiceBranch  ServiceBranch `json:"service_branch"`
	TradeCode      string        `json:"trade_code"`
	YearsOfService int           `json:"years_of_service"`
	Consent        Consent       `json:"consent"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

func (p Profile) Validate() error {
	if p.UserID == "" {
		return ErrInvalidInput
	}
	switch p.ServiceBranch {
	case BranchArmy, BranchNavy, BranchAirForce:
	default:
		return ErrInvalidInput
	}
	if p.TradeCode == "" || p.YearsOfService <= 0 {
		return ErrInvalidInput
	}
	return nil
}
