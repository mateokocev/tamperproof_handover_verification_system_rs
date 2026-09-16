package party

import (
	"errors" // error handling funkcije
	"fmt"    // formatiranje
	"time"   // time resolution funkcije
)

type RoleDescriptor string

// enum roledescriptor
const (
	RoleOrderingBody RoleDescriptor = "ORDERING_BODY"
	RoleSaleBody     RoleDescriptor = "SALE_BODY"
	RoleCourier      RoleDescriptor = "COURIER"
)

type Status string

// enum status
const (
	StatusActive    Status = "ACTIVE"
	StatusSuspended Status = "SUSPENDED"
	StatusRevoked   Status = "REVOKED"
)

type Party struct {
	ID             string         `json:"id"`
	LegalName      string         `json:"legal_name"`
	LicenseNo      string         `json:"license_no"`
	WalletAddress  string         `json:"wallet_address"`
	RoleDescriptor RoleDescriptor `json:"role_descriptor"`
	Status         Status         `json:"status"`
	RegisteredAt   time.Time      `json:"registered_at"`
}

// RoleDescriptor methods
func (r RoleDescriptor) Valid() bool {

	switch r {
	case RoleOrderingBody, RoleSaleBody, RoleCourier:
		return true
	default:
		return false
	}
}

// Status methods
func (s Status) Valid() bool {

	switch s {
	case StatusActive, StatusSuspended, StatusRevoked:
		return true
	default:
		return false
	}
}

// Party methods
func (p Party) Validate() error {

	if p.LegalName == "" {
		return errors.New("legal_name is required")
	}
	if p.LicenseNo == "" {
		return errors.New("license_no is required")
	}
	if p.WalletAddress == "" {
		return errors.New("wallet_address is required")
	}
	if !p.RoleDescriptor.Valid() {
		return fmt.Errorf("invalid role_descriptor: %q", p.RoleDescriptor)
	}
	return nil
}
