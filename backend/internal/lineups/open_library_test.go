package lineups_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

var carol = uuid.MustParse("00000000-0000-0000-0000-0000000000c3")

func TestASetWithLineupsOfOthersIsSharedAndCopiedAsAWhole(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, username, password_hash) VALUES ($1, 'carol', 'hash')`, carol); err != nil {
		t.Fatal(err)
	}
	set := mustCreateSet(t, svc, alice, "Execute").ID
	add := func(owner uuid.UUID, title string) uuid.UUID {
		in := valid()
		in.Title = title
		id := mustCreate(t, svc, owner, in).ID
		if err := svc.AddToSet(ctx, member(alice), set, id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	add(alice, "Hers")
	his := add(bobby, "His")
	media, mediaErr := svc.AddMedia(ctx, member(bobby), his, picture)
	token, shareErr := svc.ShareSet(ctx, alice, set)
	if err := errors.Join(mediaErr, shareErr); err != nil {
		t.Fatal(err)
	}

	_, shared, list, err := svc.SharedSet(ctx, carol, token)
	if err != nil || !slices.Equal(titles(list), []string{"Hers", "His"}) || list[1].Owner != "bobby" || shared.LineupCount != 2 || shared.Editable {
		t.Errorf("SharedSet() = %+v with %+v, %v, want all lineups, read-only", shared, list, err)
	}
	if _, err := svc.SharedSetMedia(ctx, token, media.ID); err != nil {
		t.Errorf("SharedSetMedia() = %v", err)
	}

	if _, _, err := svc.CopySharedSet(ctx, carol, token); err != nil || count(t, svc, carol) != 2 {
		t.Errorf("CopySharedSet() = %v, want two copied lineups", err)
	}
	// Bobby gets no copy of the lineup that is already his.
	id, _, err := svc.CopySharedSet(ctx, bobby, token)
	if err != nil {
		t.Fatal(err)
	}
	if _, list, err := svc.GetSet(ctx, member(bobby), id); err != nil || len(list) != 2 || list[1].ID != his || count(t, svc, bobby) != 2 {
		t.Errorf("GetSet() of the copy = %+v, %v, want the own lineup in it", list, err)
	}
}
