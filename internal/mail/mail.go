// Package mail defines the provider boundary used by the monitoring engine.
package mail

import (
	"context"
	"time"
)

// CodeAuthFailed marks credentials the provider rejected. Retrying with the same
// credentials cannot succeed soon and risks locking the account.
const CodeAuthFailed = "mail_auth_failed"
const OutlookReauthorize = "outlook_reauthorize"

func RequiresAuthentication(code string) bool {
	return code == CodeAuthFailed || code == OutlookReauthorize
}

// Location is the provider identity within one subscribed folder.
type Location struct {
	UIDValidity uint32 `json:"uid_validity"`
	UID         uint32 `json:"uid"`
}

type Message struct {
	Location      *Location
	Key           string
	SenderName    string
	Sender        string
	Recipients    []string
	Subject       string
	Code          string
	CodeExpiresAt *time.Time
	ReceivedAt    time.Time
}

// Batch includes the checkpoint that becomes valid after Messages are persisted.
// Checkpoints and message keys are opaque to the engine and owned by the provider.
type Batch struct {
	Checkpoint string
	Messages   []Message
	More       bool
	Reset      bool
}

type Source interface {
	MarkRead(context.Context, string, Location) error
	ReadContent(context.Context, string, Location) (Body, error)
	Folders(context.Context) (*FolderDiscovery, error)
	Open(context.Context, string) (Session, error)
}

// A session belongs to one folder and one monitoring goroutine.
type Session interface {
	Poll(context.Context, string, bool) (Batch, error)
	Wait(context.Context, time.Duration) error
	Mode() string
	Close() error
}

// ScheduledSource opens one connection for a round of sequential folder checks.
type ScheduledSource interface {
	OpenScheduled(context.Context) (FolderConnection, error)
}

// Select lends a session until the next Select. The caller closes the connection,
// rather than the individual borrowed sessions.
type FolderConnection interface {
	Select(context.Context, string) (Session, error)
	Close() error
}

// FolderError rejects one folder while leaving the shared connection usable.
type FolderError struct {
	Err error
	// Missing is true when the provider explicitly reports an absent folder.
	Missing bool
}

func (e *FolderError) Error() string { return e.Err.Error() }
func (e *FolderError) Unwrap() error { return e.Err }

// FolderDiscovery preserves mailbox paths and optional server-declared special uses.
type FolderDiscovery struct {
	Folders     []string          `json:"folders"`
	FolderRoles map[string]string `json:"folder_roles,omitempty"`
	FolderNames map[string]string `json:"folder_names,omitempty"`
}

// FolderDisplay contains server-derived presentation only; paths remain the resource identity.
type FolderDisplay struct {
	FolderRoles map[string]string `json:"folder_roles,omitempty"`
	FolderNames map[string]string `json:"folder_names,omitempty"`
}

func (d *FolderDiscovery) Display() *FolderDisplay {
	return &FolderDisplay{FolderRoles: d.FolderRoles, FolderNames: d.FolderNames}
}
