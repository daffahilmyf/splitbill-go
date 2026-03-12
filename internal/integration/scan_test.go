package integration

import (
    "context"
    "testing"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/google/uuid"
)

func TestScanEnqueueProcessing(t *testing.T) {
    db, pg := startPostgres(t)
    t.Cleanup(func() {
        _ = db.Close()
        _ = pg.Terminate(context.Background())
    })

    userID := uuid.NewString()
    scanID := uuid.NewString()

    _, err := db.Exec(`INSERT INTO users (id, email, password_hash, display_name) VALUES ($1, $2, $3, $4)`,
        userID, "user@example.com", "hash", "User",
    )
    if err != nil {
        t.Fatalf("insert user: %v", err)
    }

    repo := postgres.NewScanRepo(db)
    scan := &domain.Scan{
        ID:        scanID,
        UserID:    userID,
        FileKey:   "scans/test.jpg",
        Status:    domain.ScanPending,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    if err := repo.Create(context.Background(), scan); err != nil {
        t.Fatalf("create scan: %v", err)
    }

    if err := repo.EnqueueProcessing(context.Background(), scanID); err != nil {
        t.Fatalf("enqueue: %v", err)
    }

    got, err := repo.GetByID(context.Background(), scanID)
    if err != nil {
        t.Fatalf("get scan: %v", err)
    }
    if got.Status != domain.ScanProcessing {
        t.Fatalf("expected status processing, got %s", got.Status)
    }

    var count int
    if err := db.QueryRow(`SELECT count(*) FROM outbox WHERE event_type = 'scan.ocr'`).Scan(&count); err != nil {
        t.Fatalf("count outbox: %v", err)
    }
    if count == 0 {
        t.Fatalf("expected outbox event")
    }
}
