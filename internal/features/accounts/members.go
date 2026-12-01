package accounts

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

var (
	// ErrSuspended means the account signing in is suspended.
	ErrSuspended = fault.Invalid("account", "is suspended on this server; ask one of its admins")
	// errAnAdmin means an admin tried to suspend or sign out another admin. Admins are set, and dealt with, only with
	// the admin command on the server's machine, so a stolen admin session can't lock the real admins out.
	errAnAdmin = fault.Invalid("account", "is an admin's; admins are managed only with the admin command on the "+
		"server's machine")
	errYourself = fault.Invalid("account", "is your own; you can't suspend yourself")
)

// ListMembers returns every account, for an admin.
func ListMembers(ctx context.Context, repo Repository, now time.Time) ([]Member, error) {
	if _, err := identity.Admin(ctx); err != nil {
		return nil, err
	}
	return repo.Members(ctx, now)
}

// SetMemberBeta puts an account on the beta, where it sees the features still being made, or takes it off, for an
// admin.
func SetMemberBeta(ctx context.Context, repo Repository, id int64, beta bool) error {
	if _, err := identity.Admin(ctx); err != nil {
		return err
	}
	if id <= 0 {
		return fault.Invalid("id", "must be positive")
	}
	return repo.SetMemberBeta(ctx, id, beta)
}

// SuspendMember suspends an account, for an admin: it can't sign in, and its sessions end at once. Its songs and
// progress are kept. An admin's account can't be suspended, nor the caller's own.
func SuspendMember(ctx context.Context, repo Repository, id int64, now time.Time) error {
	m, err := target(ctx, repo, id, now)
	if err != nil {
		return err
	}
	u, err := identity.Admin(ctx)
	if err != nil {
		return err
	}
	switch {
	case m.ID == u.ID:
		return errYourself
	case m.Admin:
		return errAnAdmin
	}
	return repo.Suspend(ctx, id, now)
}

// RestoreMember lets a suspended account sign in again, for an admin.
func RestoreMember(ctx context.Context, repo Repository, id int64, now time.Time) error {
	if _, err := target(ctx, repo, id, now); err != nil {
		return err
	}
	return repo.Restore(ctx, id)
}

// SignOutMember ends every session of an account, for an admin, and returns how many there were: it signs in again
// with its passkey. The caller can sign themselves out everywhere, but not another admin.
func SignOutMember(ctx context.Context, repo Repository, id int64, now time.Time) (int, error) {
	m, err := target(ctx, repo, id, now)
	if err != nil {
		return 0, err
	}
	u, err := identity.Admin(ctx)
	if err != nil {
		return 0, err
	}
	if m.Admin && m.ID != u.ID {
		return 0, errAnAdmin
	}
	return repo.EndSessions(ctx, id)
}

// target is the account an admin acts on, once the caller is checked to be an admin.
func target(ctx context.Context, repo Repository, id int64, now time.Time) (Member, error) {
	if _, err := identity.Admin(ctx); err != nil {
		return Member{}, err
	}
	if id <= 0 {
		return Member{}, fault.Invalid("id", "must be positive")
	}
	return repo.Member(ctx, id, now)
}
