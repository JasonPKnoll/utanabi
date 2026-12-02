//go:build integration

package accounts

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/identity"
	"github.com/JasonPKnoll/utanabi/internal/store"
	"github.com/JasonPKnoll/utanabi/internal/store/storetest"
)

func newRepo(t *testing.T) *SQLite {
	t.Helper()
	db := storetest.New(t)
	if err := db.Migrate(t.Context(), store.Migrations()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return NewSQLite(db)
}

func key(id string) Passkey {
	return Passkey{
		ID: []byte(id + "-0123456789abcdef"), PublicKey: []byte{1, 2, 3}, AttestationType: "none",
		Transports: []string{"internal", "hybrid"}, AAGUID: bytes.Repeat([]byte{7}, 16), SignCount: 3,
		BackupEligible: true, BackupState: true,
	}
}

func TestAccountIsSavedWithItsPasskey(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	handle := bytes.Repeat([]byte{1}, 32)
	a, err := repo.CreateAccount(t.Context(), "hana", handle, key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	byHandle, err := repo.AccountByHandle(t.Context(), handle)
	if err != nil {
		t.Fatalf("AccountByHandle: %v", err)
	}
	byID, err := repo.AccountByID(t.Context(), a.ID)
	if err != nil {
		t.Fatalf("AccountByID: %v", err)
	}
	want := Account{ID: a.ID, Handle: handle, Name: "hana", Passkeys: []Passkey{key("phone")}}
	if !reflect.DeepEqual(byHandle, want) || !reflect.DeepEqual(byID, want) {
		t.Errorf("account\n by handle %+v\n by ID     %+v\n want      %+v", byHandle, byID, want)
	}

	if _, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{2}, 32), key("other"), nil, time.UnixMilli(1)); !errors.Is(err, fault.ErrConflict) {
		t.Errorf("a taken name: %v, want conflict", err)
	}
	if _, err := repo.AccountByHandle(t.Context(), bytes.Repeat([]byte{9}, 32)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("an unknown handle: %v, want not found", err)
	}
	if _, err := repo.AccountByID(t.Context(), 999); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("an unknown ID: %v, want not found", err)
	}
}

func TestPasskeysAreAddedAndRecorded(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	a, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{1}, 32), key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	laptop := key("laptop")
	laptop.AAGUID, laptop.Transports = nil, nil
	if err := repo.AddPasskey(t.Context(), a.ID, laptop, time.UnixMilli(2)); err != nil {
		t.Fatalf("AddPasskey: %v", err)
	}
	if err := repo.AddPasskey(t.Context(), a.ID, laptop, time.UnixMilli(2)); !errors.Is(err, fault.ErrConflict) {
		t.Errorf("the same passkey twice: %v, want conflict", err)
	}
	if err := repo.UsedPasskey(t.Context(), laptop.ID, 9, false, time.UnixMilli(5)); err != nil {
		t.Fatalf("UsedPasskey: %v", err)
	}
	if err := repo.UsedPasskey(t.Context(), []byte("no such key-0123456"), 1, false, time.UnixMilli(5)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("recording an unknown passkey: %v, want not found", err)
	}
	got, err := repo.AccountByID(t.Context(), a.ID)
	if err != nil {
		t.Fatalf("AccountByID: %v", err)
	}
	if len(got.Passkeys) != 2 || got.Passkeys[1].SignCount != 9 || got.Passkeys[1].BackupState ||
		got.Passkeys[1].AAGUID != nil || len(got.Passkeys[1].Transports) != 0 {
		t.Errorf("passkeys = %+v, want the phone, then the laptop at sign count 9", got.Passkeys)
	}
}

func TestSessions(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	a, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{1}, 32), key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	now := time.UnixMilli(1_000_000)
	old, live := bytes.Repeat([]byte{3}, 32), bytes.Repeat([]byte{4}, 32)
	if err := repo.CreateSession(t.Context(), old, a.ID, time.UnixMilli(10), time.UnixMilli(20)); err != nil {
		t.Fatalf("CreateSession old: %v", err)
	}
	if err := repo.CreateSession(t.Context(), live, a.ID, now, now.Add(SessionLife)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	u, err := repo.SessionUser(t.Context(), live, now.Add(time.Hour))
	if err != nil || u != (identity.User{ID: a.ID, Name: "hana"}) {
		t.Errorf("SessionUser = %+v, %v, want hana", u, err)
	}
	if _, err := repo.SessionUser(t.Context(), live, now.Add(SessionLife)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a session at its end: %v, want not found", err)
	}
	// Making the live session cleared the one that had run out.
	if _, err := repo.SessionUser(t.Context(), old, time.UnixMilli(15)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("the run-out session after cleanup: %v, want not found", err)
	}

	if err := repo.DeleteSession(t.Context(), live); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, err := repo.SessionUser(t.Context(), live, now); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("a deleted session: %v, want not found", err)
	}
	if err := repo.DeleteSession(t.Context(), live); err != nil {
		t.Errorf("deleting it again: %v, want no error", err)
	}
	if err := repo.CreateSession(t.Context(), live, 999, now, now.Add(time.Hour)); err == nil {
		t.Error("a session for no user was saved")
	}
}

func TestInvites(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	admin, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{1}, 32), key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	now := time.UnixMilli(1_000)
	hash := InviteHash("abcd-efgh-jkmn-pqrs")
	inv, err := repo.CreateInvite(t.Context(), hash, admin.ID, now, now.Add(InviteLife))
	if err != nil || inv.ID == 0 || inv.CreatedBy != "hana" {
		t.Fatalf("CreateInvite = %+v, %v, want hana's invite", inv, err)
	}
	if ok, err := repo.InviteUsable(t.Context(), hash, now); err != nil || !ok {
		t.Errorf("InviteUsable = %v, %v, want usable", ok, err)
	}
	if ok, _ := repo.InviteUsable(t.Context(), hash, now.Add(InviteLife)); ok {
		t.Error("an invite was usable at the moment it ran out")
	}

	kaze, err := repo.CreateAccount(t.Context(), "kaze", bytes.Repeat([]byte{2}, 32), key("kaze"), hash, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateAccount with the invite: %v", err)
	}
	if ok, _ := repo.InviteUsable(t.Context(), hash, now.Add(time.Hour)); ok {
		t.Error("a used invite is still usable")
	}
	if _, err := repo.CreateAccount(t.Context(), "sora", bytes.Repeat([]byte{3}, 32), key("sora"), hash, now.Add(time.Hour)); !errors.Is(err, ErrInviteGone) {
		t.Errorf("a second account with the same invite: %v, want gone", err)
	}
	if _, err := repo.AccountByHandle(t.Context(), bytes.Repeat([]byte{3}, 32)); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("the refused account was saved anyway: %v", err)
	}

	list, err := repo.Invites(t.Context())
	if err != nil || len(list) != 1 || list[0].UsedBy != "kaze" || list[0].UsedAt.IsZero() || list[0].CreatedBy != "hana" {
		t.Errorf("Invites = %+v, %v, want hana's invite used by kaze", list, err)
	}
	if err := repo.DeleteInvite(t.Context(), inv.ID); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("deleting a used invite: %v, want not found (it stays as the record)", err)
	}

	unused, err := repo.CreateInvite(t.Context(), InviteHash("zzzz-zzzz-zzzz-zzzz"), admin.ID, now, now.Add(InviteLife))
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if err := repo.DeleteInvite(t.Context(), unused.ID); err != nil {
		t.Errorf("DeleteInvite: %v", err)
	}
	if list, _ := repo.Invites(t.Context()); len(list) != 1 {
		t.Errorf("invites after deleting the unused one = %d, want 1", len(list))
	}
	if kaze.ID == 0 {
		t.Error("kaze has no ID")
	}
}

func TestAdmins(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	a, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{1}, 32), key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	session := bytes.Repeat([]byte{9}, 32)
	if err := repo.CreateSession(t.Context(), session, a.ID, time.UnixMilli(2), time.UnixMilli(10_000)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); u.Admin {
		t.Error("a new account is an admin")
	}
	if err := repo.SetAdmin(t.Context(), "hana", true); err != nil {
		t.Fatalf("SetAdmin: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); !u.Admin {
		t.Error("the session doesn't show the new admin")
	}
	if got, _ := repo.AccountByID(t.Context(), a.ID); !got.Admin {
		t.Error("AccountByID doesn't show the admin")
	}
	users, err := repo.Users(t.Context())
	if err != nil || len(users) != 1 || !users[0].Admin || users[0].Name != "hana" {
		t.Errorf("Users = %+v, %v, want hana as an admin", users, err)
	}
	if err := repo.SetAdmin(t.Context(), "hana", false); err != nil {
		t.Fatalf("SetAdmin false: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); u.Admin {
		t.Error("hana is still an admin")
	}
	if err := repo.SetAdmin(t.Context(), "nobody", true); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetAdmin for no such user: %v, want not found", err)
	}
}

func TestTheBeta(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	a, err := repo.CreateAccount(t.Context(), "hana", bytes.Repeat([]byte{1}, 32), key("phone"), nil, time.UnixMilli(1))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	session := bytes.Repeat([]byte{9}, 32)
	if err := repo.CreateSession(t.Context(), session, a.ID, time.UnixMilli(2), time.UnixMilli(10_000)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); u.Beta {
		t.Error("a new account is on the beta")
	}
	if err := repo.SetBeta(t.Context(), "hana", true); err != nil {
		t.Fatalf("SetBeta: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); !u.Beta || u.Admin {
		t.Errorf("session user = %+v, want on the beta and not an admin", u)
	}
	if users, err := repo.Users(t.Context()); err != nil || len(users) != 1 || !users[0].Beta {
		t.Errorf("Users = %+v, %v, want hana on the beta", users, err)
	}
	if err := repo.SetBeta(t.Context(), "hana", false); err != nil {
		t.Fatalf("SetBeta false: %v", err)
	}
	if u, _ := repo.SessionUser(t.Context(), session, time.UnixMilli(3)); u.Beta {
		t.Error("hana is still on the beta")
	}
	if err := repo.SetBeta(t.Context(), "nobody", true); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetBeta for no such user: %v, want not found", err)
	}
}

func TestMembersAndManagingThem(t *testing.T) {
	t.Parallel()

	repo := newRepo(t)
	ctx := t.Context()
	ren, err := repo.CreateAccount(ctx, "ren", bytes.Repeat([]byte{1}, 32), key("ren"), nil, time.UnixMilli(10))
	if err != nil {
		t.Fatalf("CreateAccount ren: %v", err)
	}
	hana, err := repo.CreateAccount(ctx, "hana", bytes.Repeat([]byte{2}, 32), key("hana"), nil, time.UnixMilli(20))
	if err != nil {
		t.Fatalf("CreateAccount hana: %v", err)
	}
	if err := repo.SetAdmin(ctx, "ren", true); err != nil {
		t.Fatalf("SetAdmin: %v", err)
	}
	if err := repo.UsedPasskey(ctx, key("hana").ID, 4, true, time.UnixMilli(500)); err != nil {
		t.Fatalf("UsedPasskey: %v", err)
	}
	for i, tok := range [][]byte{bytes.Repeat([]byte{5}, 32), bytes.Repeat([]byte{6}, 32)} {
		if err := repo.CreateSession(ctx, tok, hana.ID, time.UnixMilli(500), time.UnixMilli(int64(5000+i))); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
	}
	if _, err := repo.db.Querier().ExecContext(ctx, `
		INSERT INTO songs (id, title, source, created_at, updated_at) VALUES (1, 'x', 'user', 1, 1);
		INSERT INTO library_songs (owner, song_id, added_at) VALUES (?, 1, 1)`, hana.ID); err != nil {
		t.Fatalf("song: %v", err)
	}

	now := time.UnixMilli(1000)
	got, err := repo.Members(ctx, now)
	want := []Member{
		{ID: ren.ID, Name: "ren", Admin: true, CreatedAt: 10, Passkeys: 1},
		{ID: hana.ID, Name: "hana", CreatedAt: 20, LastSignIn: 500, Sessions: 2, Passkeys: 1, Songs: 1},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Members = %+v, %v\nwant %+v", got, err, want)
	}
	if _, err := repo.db.Querier().ExecContext(ctx, `UPDATE library_songs SET deleted_at = 5`); err != nil {
		t.Fatalf("delete the song: %v", err)
	}
	if got, err := repo.Members(ctx, now); err != nil || got[1].Songs != 0 {
		t.Errorf("hana's songs with hers deleted = %+v, %v; want 0", got, err)
	}
	if _, err := repo.db.Querier().ExecContext(ctx, `UPDATE library_songs SET deleted_at = NULL`); err != nil {
		t.Fatalf("restore the song: %v", err)
	}

	if err := repo.SetMemberBeta(ctx, hana.ID, true); err != nil {
		t.Fatalf("SetMemberBeta: %v", err)
	}
	if err := repo.SetMemberBeta(ctx, 999, true); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SetMemberBeta on no one: %v, want not found", err)
	}

	// An admin can't be suspended, even if a check above were skipped.
	if err := repo.Suspend(ctx, ren.ID, now); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Suspend an admin: %v, want not found", err)
	}
	if err := repo.Suspend(ctx, hana.ID, now); err != nil {
		t.Fatalf("Suspend: %v", err)
	}
	m, err := repo.Member(ctx, hana.ID, now)
	if err != nil || !m.Suspended || !m.Beta || m.Sessions != 0 {
		t.Errorf("hana = %+v, %v, want suspended, on the beta, with no sessions", m, err)
	}
	a, err := repo.AccountByHandle(ctx, bytes.Repeat([]byte{2}, 32))
	if err != nil || !a.Suspended {
		t.Errorf("AccountByHandle = %+v, %v, want suspended", a, err)
	}
	// A session made somehow while suspended still doesn't sign in.
	tok := bytes.Repeat([]byte{7}, 32)
	if err := repo.CreateSession(ctx, tok, hana.ID, now, time.UnixMilli(9000)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if _, err := repo.SessionUser(ctx, tok, now); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("SessionUser while suspended: %v, want not found", err)
	}

	if err := repo.Restore(ctx, hana.ID); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if u, err := repo.SessionUser(ctx, tok, now); err != nil || u.ID != hana.ID {
		t.Errorf("SessionUser after restoring = %+v, %v, want hana", u, err)
	}
	n, err := repo.EndSessions(ctx, hana.ID)
	if err != nil || n != 1 {
		t.Errorf("EndSessions = %d, %v, want 1", n, err)
	}
	if _, err := repo.Member(ctx, 999, now); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Member of no one: %v, want not found", err)
	}
	if err := repo.Restore(ctx, 999); !errors.Is(err, fault.ErrNotFound) {
		t.Errorf("Restore no one: %v, want not found", err)
	}
}
