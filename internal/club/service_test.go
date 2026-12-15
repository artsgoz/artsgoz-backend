package club_test

import (
	"context"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/club"
)

type stubRepo struct {
	clubs map[string]club.Club
}

func newStubRepo() *stubRepo {
	return &stubRepo{clubs: map[string]club.Club{}}
}

func (r *stubRepo) List(ctx context.Context, filter club.ListFilter) ([]club.Club, int64, error) {
	out := []club.Club{}
	for _, c := range r.clubs {
		if !filter.IncludeInactive && !c.IsActive {
			continue
		}
		out = append(out, c)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindByIDOrSlug(ctx context.Context, idOrSlug string) (*club.Club, error) {
	if c, ok := r.clubs[idOrSlug]; ok {
		return &c, nil
	}
	for _, c := range r.clubs {
		if c.Slug == idOrSlug {
			cp := c
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *stubRepo) Create(ctx context.Context, c *club.Club) error {
	r.clubs[c.ID] = *c
	return nil
}

func (r *stubRepo) Update(ctx context.Context, c *club.Club) error {
	r.clubs[c.ID] = *c
	return nil
}

func (r *stubRepo) SoftDelete(ctx context.Context, id string) error {
	c, ok := r.clubs[id]
	if !ok {
		return club.ErrNotFound
	}
	c.IsActive = false
	r.clubs[id] = c
	return nil
}

func TestClubService_CRUDByIDAndSlug(t *testing.T) {
	repo := newStubRepo()
	svc := club.NewService(repo)
	ctx := context.Background()

	if _, err := svc.Create(ctx, club.UpsertInput{}); err == nil {
		t.Fatal("expected error for missing club name")
	}
	if _, err := svc.Create(ctx, club.UpsertInput{Name: "Bad URL Club", ImageURL: "javascript:alert(1)"}); err == nil {
		t.Fatal("expected error for non-http image_url")
	}
	if _, err := svc.Create(ctx, club.UpsertInput{Name: "Bad Gallery Club", GalleryImages: []string{"ftp://bad.example/img.png"}}); err == nil {
		t.Fatal("expected error for non-http gallery image")
	}

	created, err := svc.Create(ctx, club.UpsertInput{
		Slug:     "club-drama",
		Name:     "ชมรมละครเวทีอักษรฯ",
		Category: "ศิลปะการแสดง",
	})
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}

	got, err := svc.GetPublic(ctx, "club-drama")
	if err != nil || got.ID != created.ID {
		t.Fatalf("GetPublic by slug got=%#v err=%v", got, err)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete error = %v", err)
	}
	if _, err := svc.GetPublic(ctx, "club-drama"); err != club.ErrNotFound {
		t.Fatalf("expected ErrNotFound for inactive club on GetPublic, got %v", err)
	}
	if adminClub, err := svc.GetAdmin(ctx, "club-drama"); err != nil || adminClub.ID != created.ID {
		t.Fatalf("GetAdmin should still see inactive club: got=%#v err=%v", adminClub, err)
	}
	list, _ := svc.List(ctx, club.ListFilter{})
	if list.Total != 0 {
		t.Fatalf("expected 0 active clubs after delete, got %d", list.Total)
	}
}
