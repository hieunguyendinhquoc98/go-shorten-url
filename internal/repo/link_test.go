package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
)

func newMockRepo(t *testing.T) (LinkRepo, pgxmock.PgxPoolIface) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create pgxmock: %v", err)
	}
	return &linkRepoImpl{pool: mock}, mock
}

func TestGetByIDOrURL_Found(t *testing.T) {
	repo, mock := newMockRepo(t)
	createdAt := time.Now()
	mock.ExpectQuery("SELECT id,url,created_at FROM links WHERE id=\\$1 OR url=\\$2").WithArgs("abc123", "abc123").WillReturnRows(
		pgxmock.NewRows([]string{"id", "url", "created_at"}).AddRow("abc123", "https://x.com", createdAt),
	)
	link, err := repo.GetByIDOrURL(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if link == nil || link.ID != "abc123" || link.URL != "https://x.com" {
		t.Fatalf("bad link: %+v", link)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetByIDOrURL_NotFound(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery("SELECT id,url,created_at FROM links WHERE id=\\$1 OR url=\\$2").WithArgs("missing", "missing").WillReturnRows(
		pgxmock.NewRows([]string{"id", "url", "created_at"}),
	)
	link, err := repo.GetByIDOrURL(context.Background(), "missing")
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if link != nil {
		t.Fatalf("expected nil link")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetByIDOrURL_DBError(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery("SELECT id,url,created_at FROM links WHERE id=\\$1 OR url=\\$2").WithArgs("abc123", "abc123").WillReturnError(errors.New("db fail"))
	_, err := repo.GetByIDOrURL(context.Background(), "abc123")
	if err == nil {
		t.Fatalf("expected error")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreate_Success(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectExec("INSERT INTO links\\(id, url\\) VALUES \\(\\$1,\\$2\\) ON CONFLICT \\(url\\) DO NOTHING").WithArgs("a", "https://x.com").WillReturnResult(pgxmock.NewResult("INSERT", 1))
	if err := repo.Create(context.Background(), &entity.Link{ID: "a", URL: "https://x.com"}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreate_Error(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectExec("INSERT INTO links\\(id, url\\) VALUES \\(\\$1,\\$2\\) ON CONFLICT \\(url\\) DO NOTHING").WithArgs("a", "https://x.com").WillReturnError(errors.New("write fail"))
	if err := repo.Create(context.Background(), &entity.Link{ID: "a", URL: "https://x.com"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetSequence_Success(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery("SELECT nextval\\('link_seq'\\)").WillReturnRows(pgxmock.NewRows([]string{"nextval"}).AddRow(uint64(42)))
	seq, err := repo.GetSequence(context.Background())
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if seq != 42 {
		t.Fatalf("expected 42 got %d", seq)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetSequence_NotFound(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery("SELECT nextval\\('link_seq'\\)").WillReturnRows(pgxmock.NewRows([]string{"nextval"}))
	seq, err := repo.GetSequence(context.Background())
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if seq != 0 {
		t.Fatalf("expected 0 got %d", seq)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetSequence_Error(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery("SELECT nextval\\('link_seq'\\)").WillReturnError(errors.New("seq fail"))
	_, err := repo.GetSequence(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
