package integration

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		fmt.Println("TEST_DATABASE_URL tidak di-set: integration test akan dilewati")
		os.Exit(m.Run())
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		fmt.Println("TEST_DATABASE_URL tidak valid:", err)
		os.Exit(1)
	}
	// Pengaman: test ini mengosongkan tabel, jadi hanya boleh jalan di database uji.
	if !strings.Contains(cfg.ConnConfig.Database, "test") {
		fmt.Println("nama database harus mengandung 'test', ditolak:", cfg.ConnConfig.Database)
		os.Exit(1)
	}
	// Pool dibuat besar supaya request bersamaan tidak saling menunggu koneksi.
	cfg.MaxConns = 50

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		fmt.Println("gagal membuka koneksi database uji:", err)
		os.Exit(1)
	}
	if err := pool.Ping(ctx); err != nil {
		fmt.Println("database uji tidak dapat dihubungi:", err)
		os.Exit(1)
	}

	testPool = pool
	code := m.Run()
	pool.Close()
	os.Exit(code)
}