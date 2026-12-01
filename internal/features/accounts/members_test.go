package accounts

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
)

func (f *fakeRepo) Members(context.Context, time.Time) ([]Member, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Member
	for id := int64(1); id <= int64(len(f.members)); id++ {
		out = append(out, *f.members[id])
	}
	return out, nil
}

func (f *fakeRepo) Member(_ context.Context, id int64, _ time.Time) (Member, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.members[id]
	if !ok {
		return Member{}, fault.ErrNotFound
	}
	return *m, nil
}

func (f *fakeRepo) SetMemberBeta(_ context.Context, id int64, beta bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members[id].Beta = beta
	return nil
}

func (f *fakeRepo) Suspend(_ context.Context, id int64, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members[id].Suspended, f.members[id].Sessions = true, 0
	return nil
}

func (f *fakeRepo) Restore(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members[id].Suspended = false
	return nil
}

func (f *fakeRepo) EndSessions(_ context.Context, id int64) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := f.members[id].Sessions
	f.members[id].Sessions = 0
	return n, nil
}

// withMembers is a repository with ren (1) and sora (2), admins, and hana (3), who isn't, each with two sessions.
func withMembers() *fakeRepo {
	f := newFakeRepo()
	f.members = map[int64]*Member{
		1: {ID: 1, Name: "ren", Admin: true, Sessions: 2},
		2: {ID: 2, Name: "sora", Admin: true, Sessions: 2},
		3: {ID: 3, Name: "hana", Sessions: 2},
	}
	return f
}

func asRen() context.Context {
	return identity.Into(context.Background(), identity.User{ID: 1, Name: "ren", Admin: true})
}

func TestOnlyAnAdminManagesAccounts(t *testing.T) {
	t.Parallel()

	repo := withMembers()
	hana := identity.Into(context.Background(), identity.User{ID: 3, Name: "hana"})
	now := time.Unix(1, 0)
	if _, err := ListMembers(hana, repo, now); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("ListMembers as hana: %v, want forbidden", err)
	}
	if err := SetMemberBeta(hana, repo, 3, true); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("SetMemberBeta as hana: %v, want forbidden", err)
	}
	if err := SuspendMember(hana, repo, 3, now); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("SuspendMember as hana: %v, want forbidden", err)
	}
	if err := RestoreMember(hana, repo, 3, now); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("RestoreMember as hana: %v, want forbidden", err)
	}
	if _, err := SignOutMember(hana, repo, 3, now); !errors.Is(err, fault.ErrForbidden) {
		t.Errorf("SignOutMember as hana: %v, want forbidden", err)
	}
	if _, err := ListMembers(context.Background(), repo, now); !errors.Is(err, fault.ErrUnauthorized) {
		t.Errorf("ListMembers signed out: %v, want unauthorized", err)
	}
}

func TestAnAdminSuspendsAndRestoresAnAccount(t *testing.T) {
	t.Parallel()

	repo := withMembers()
	now := time.Unix(1, 0)
	if err := SuspendMember(asRen(), repo, 3, now); err != nil {
		t.Fatalf("SuspendMember: %v", err)
	}
	if m := repo.members[3]; !m.Suspended || m.Sessions != 0 {
		t.Errorf("hana = %+v, want suspended with no sessions", m)
	}
	if err := RestoreMember(asRen(), repo, 3, now); err != nil || repo.members[3].Suspended {
		t.Errorf("RestoreMember: %v, suspended %v, want restored", err, repo.members[3].Suspended)
	}
}

func TestAdminsAreLeftToTheAdminCommand(t *testing.T) {
	t.Parallel()

	now := time.Unix(1, 0)
	tests := []struct {
		name string
		act  func(*fakeRepo) error
		want error
	}{
		{"suspending another admin", func(r *fakeRepo) error { return SuspendMember(asRen(), r, 2, now) }, errAnAdmin},
		{"suspending yourself", func(r *fakeRepo) error { return SuspendMember(asRen(), r, 1, now) }, errYourself},
		{"signing another admin out", func(r *fakeRepo) error {
			_, err := SignOutMember(asRen(), r, 2, now)
			return err
		}, errAnAdmin},
		{"an account that isn't there", func(r *fakeRepo) error { return SuspendMember(asRen(), r, 9, now) },
			fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := withMembers()
			if err := tt.act(repo); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if repo.members[2].Suspended || repo.members[2].Sessions != 2 || repo.members[1].Suspended {
				t.Errorf("admins changed: %+v %+v, want them as they were", repo.members[1], repo.members[2])
			}
		})
	}
}

func TestSignOutMemberEndsTheirSessionsOrYourOwn(t *testing.T) {
	t.Parallel()

	repo := withMembers()
	now := time.Unix(1, 0)
	for _, id := range []int64{3, 1} {
		n, err := SignOutMember(asRen(), repo, id, now)
		if err != nil || n != 2 || repo.members[id].Sessions != 0 {
			t.Errorf("SignOutMember(%d) = %d, %v, want 2 sessions ended", id, n, err)
		}
	}
}

func TestSetMemberBeta(t *testing.T) {
	t.Parallel()

	repo := withMembers()
	if err := SetMemberBeta(asRen(), repo, 3, true); err != nil || !repo.members[3].Beta {
		t.Errorf("SetMemberBeta: %v, beta %v, want hana on the beta", err, repo.members[3].Beta)
	}
	if err := SetMemberBeta(asRen(), repo, 0, true); err == nil {
		t.Errorf("SetMemberBeta(0): no error, want invalid id")
	}
}

func TestASuspendedAccountCantSignIn(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	cer := newFakeCeremonies()
	site := Site{ID: "localhost", Origin: "http://localhost:8080"}
	draft := Account{Handle: []byte("handle-hana"), Name: "hana"}
	_, state, _ := cer.BeginRegistration(site, draft)
	if _, err := SignUp(t.Context(), repo, cer, site, draft, nil, state, []byte("good"), time.Unix(1, 0)); err != nil {
		t.Fatalf("SignUp: %v", err)
	}
	repo.mu.Lock()
	repo.accounts[0].Suspended = true
	repo.mu.Unlock()
	_, state, _ = cer.BeginSignIn(site, false)
	if _, err := SignIn(t.Context(), repo, cer, site, state, []byte("good:hana"), time.Unix(2, 0)); !errors.Is(err, ErrSuspended) {
		t.Errorf("SignIn while suspended: %v, want %v", err, ErrSuspended)
	}
}
