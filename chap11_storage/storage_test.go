package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestObjectStoreAndSignedURL(t *testing.T) {
	bucket, err := NewLocalFileBucket(t.TempDir(), []byte("super-secret-key"))
	if err != nil {
		t.Fatal(err)
	}

	objID := "1-demo-pkg-0.1.tar.gz"
	if err := bucket.WriteObject(objID, []byte("tarball-content")); err != nil {
		t.Fatal(err)
	}

	signed, err := bucket.SignedURL(objID, 15*time.Minute)
	if err != nil || !strings.Contains(signed, "sig=") {
		t.Fatalf("expected valid signed URL, got %q (err=%v)", signed, err)
	}
}

func TestSQLTransactionsAndNullHandling(t *testing.T) {
	db, err := initTestSQLite()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// 1. Успешная транзакция с валидным RepoURL
	err = insertPackageTx(context.Background(), db, PkgRow{
		OwnerID:       1,
		Name:          "net-cli",
		Version:       "1.0.0",
		ObjectStoreID: "1-net-cli-1.0.0.tgz",
		RepoURL:       sql.NullString{String: "https://github.com", Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 2. Откат транзакции при отменённом контексте (гл. 11)
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	err = insertPackageTx(canceledCtx, db, PkgRow{OwnerID: 2, Name: "canceled-pkg", Version: "0.1", ObjectStoreID: "x"})
	if err == nil {
		t.Fatal("expected error on canceled context transaction")
	}

	// 3. Проверка выборки (должна вернуться только 1 зафиксированная запись)
	rows, err := queryPackages(context.Background(), db, 1, "net-cli")
	if err != nil || len(rows) != 1 || !rows[0].RepoURL.Valid {
		t.Fatalf("unexpected query result: %+v (err=%v)", rows, err)
	}
}
