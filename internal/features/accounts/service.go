package accounts

import (
	"context"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/app"
)

// Service is the bound Wails service for admins: making, listing, and revoking invites, and the Admin page's
// accounts. Every method checks the signed-in user from the request's context is an admin.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService returns the admin service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// Invites returns every invite, newest first.
func (s *Service) Invites(ctx context.Context) ([]Invite, error) {
	list, err := ListInvites(ctx, s.repo)
	return list, app.Fail(ctx, err)
}

// CreateInvite makes an invite that makes one account within a week. Its code is shown this once.
func (s *Service) CreateInvite(ctx context.Context) (NewInvite, error) {
	inv, err := MakeInvite(ctx, s.repo, s.now())
	return inv, app.Fail(ctx, err)
}

// RevokeInvite removes an unused invite, so its code no longer works.
func (s *Service) RevokeInvite(ctx context.Context, id int64) error {
	return app.Fail(ctx, RevokeInvite(ctx, s.repo, id))
}

// Members returns every account, oldest first.
func (s *Service) Members(ctx context.Context) ([]Member, error) {
	list, err := ListMembers(ctx, s.repo, s.now())
	return list, app.Fail(ctx, err)
}

// SetBeta puts an account on the beta or takes it off.
func (s *Service) SetBeta(ctx context.Context, id int64, beta bool) error {
	return app.Fail(ctx, SetMemberBeta(ctx, s.repo, id, beta))
}

// Suspend stops an account signing in, and ends its sessions. Its songs and progress are kept.
func (s *Service) Suspend(ctx context.Context, id int64) error {
	return app.Fail(ctx, SuspendMember(ctx, s.repo, id, s.now()))
}

// Restore lets a suspended account sign in again.
func (s *Service) Restore(ctx context.Context, id int64) error {
	return app.Fail(ctx, RestoreMember(ctx, s.repo, id, s.now()))
}

// SignOutEverywhere ends every session of an account, and returns how many there were.
func (s *Service) SignOutEverywhere(ctx context.Context, id int64) (int, error) {
	n, err := SignOutMember(ctx, s.repo, id, s.now())
	return n, app.Fail(ctx, err)
}
