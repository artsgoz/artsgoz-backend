package document_test

import (
	"context"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/document"
	"github.com/google/uuid"
)

type stubRepo struct {
	docs      map[string]document.Document
	bookmarks map[string]map[string]bool
}

func newStubRepo() *stubRepo {
	return &stubRepo{
		docs:      map[string]document.Document{},
		bookmarks: map[string]map[string]bool{},
	}
}

func (r *stubRepo) List(ctx context.Context, filter document.ListFilter) ([]document.Document, int64, error) {
	out := []document.Document{}
	for _, d := range r.docs {
		if !filter.IncludeInactive && !d.IsActive {
			continue
		}
		if filter.Category != "" && d.Category != filter.Category {
			continue
		}
		out = append(out, d)
	}
	return out, int64(len(out)), nil
}

func (r *stubRepo) FindByID(ctx context.Context, id string) (*document.Document, error) {
	d, ok := r.docs[id]
	if !ok {
		return nil, nil
	}
	return &d, nil
}

func (r *stubRepo) Create(ctx context.Context, doc *document.Document) error {
	r.docs[doc.ID] = *doc
	return nil
}

func (r *stubRepo) Update(ctx context.Context, doc *document.Document) error {
	r.docs[doc.ID] = *doc
	return nil
}

func (r *stubRepo) SoftDelete(ctx context.Context, id string) error {
	d, ok := r.docs[id]
	if !ok {
		return document.ErrNotFound
	}
	d.IsActive = false
	r.docs[id] = d
	return nil
}

func (r *stubRepo) ListUserBookmarkIDs(ctx context.Context, userID string) ([]string, error) {
	var ids []string
	for id := range r.bookmarks[userID] {
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *stubRepo) IsBookmarked(ctx context.Context, userID string, docID string) (bool, error) {
	return r.bookmarks[userID][docID], nil
}

func (r *stubRepo) ListBookmarked(ctx context.Context, userID string) ([]document.Document, error) {
	out := []document.Document{}
	for id := range r.bookmarks[userID] {
		if d, ok := r.docs[id]; ok {
			d.IsBookmarked = true
			out = append(out, d)
		}
	}
	return out, nil
}

func (r *stubRepo) AddBookmark(ctx context.Context, userID string, docID string) error {
	if r.bookmarks[userID] == nil {
		r.bookmarks[userID] = map[string]bool{}
	}
	r.bookmarks[userID][docID] = true
	return nil
}

func (r *stubRepo) RemoveBookmark(ctx context.Context, userID string, docID string) error {
	delete(r.bookmarks[userID], docID)
	return nil
}

func TestDocumentService_CRUDAndBookmarks(t *testing.T) {
	repo := newStubRepo()
	svc := document.NewService(repo)
	ctx := context.Background()
	uid := uuid.NewString()

	if _, err := svc.Create(ctx, document.UpsertInput{Name: "Missing URL"}); err == nil {
		t.Fatal("expected error when file_url is missing")
	}
	if _, err := svc.Create(ctx, document.UpsertInput{Name: "Bad URL", FileURL: "javascript:alert(1)"}); err == nil {
		t.Fatal("expected error when file_url uses non-http scheme")
	}
	if _, err := svc.Create(ctx, document.UpsertInput{Name: "Negative Size", FileURL: "https://example.com/a.pdf", FileSize: -1}); err == nil {
		t.Fatal("expected error when file_size is negative")
	}

	doc, err := svc.Create(ctx, document.UpsertInput{
		Name:     "คำร้อง จท.26",
		Category: "courses",
		FileURL:  "https://example.com/jt26.pdf",
	})
	if err != nil || doc.Status != "none" {
		t.Fatalf("Create got=%#v err=%v", doc, err)
	}

	if err := svc.AddBookmark(ctx, uid, doc.ID); err != nil {
		t.Fatalf("AddBookmark error = %v", err)
	}
	res, err := svc.List(ctx, document.ListFilter{Category: "courses"}, uid)
	if err != nil || len(res.Items) != 1 || !res.Items[0].IsBookmarked {
		t.Fatalf("List got=%#v err=%v", res, err)
	}
	pubDoc, err := svc.GetPublicByID(ctx, doc.ID, uid)
	if err != nil || !pubDoc.IsBookmarked {
		t.Fatalf("GetPublicByID got=%#v err=%v", pubDoc, err)
	}

	if err := svc.Delete(ctx, doc.ID); err != nil {
		t.Fatalf("Delete error = %v", err)
	}
	if _, err := svc.GetPublicByID(ctx, doc.ID, uid); err != document.ErrNotFound {
		t.Fatalf("expected ErrNotFound for inactive document on GetPublicByID, got %v", err)
	}
	if err := svc.AddBookmark(ctx, uid, doc.ID); err != document.ErrNotFound {
		t.Fatalf("expected ErrNotFound for bookmarking inactive document, got %v", err)
	}
	if adminDoc, err := svc.GetAdminByID(ctx, doc.ID); err != nil || adminDoc.ID != doc.ID {
		t.Fatalf("GetAdminByID should still see inactive doc: got=%#v err=%v", adminDoc, err)
	}
	after, _ := svc.List(ctx, document.ListFilter{}, uid)
	if after.Total != 0 {
		t.Fatalf("expected 0 active documents after soft delete, got %d", after.Total)
	}
}
