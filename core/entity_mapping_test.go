package core

import (
	"context"
	"os"
	"testing"
	"time"
)

type ignoredFieldUser struct {
	ID      int64             `db:"id" jet:"primary_key,auto_increment"`
	Profile *ignoredFieldUser `db:"-" jet:"one_to_one:Profile"`
	Name    string            `db:"name"`
}

// Entities with relationship fields (db:"-") must be saved and read without
// treating those fields as columns.
func TestRepositorySkipsIgnoredFields(t *testing.T) {
	url := os.Getenv("JETORM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("JETORM_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := ConnectURL(url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Pool().Exec(ctx, `CREATE TABLE ignored_field_user (id bigserial PRIMARY KEY, name text)`); err != nil {
		t.Fatal(err)
	}
	defer db.Pool().Exec(ctx, `DROP TABLE ignored_field_user`)

	repo, err := NewBaseRepository[ignoredFieldUser, int64](db)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := repo.Save(ctx, &ignoredFieldUser{Name: "ann", Profile: &ignoredFieldUser{}})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	saved.Name = "bob"
	if _, err := repo.Save(ctx, saved); err != nil {
		t.Fatalf("update: %v", err)
	}
	found, err := repo.FindByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if found.Name != "bob" {
		t.Errorf("Name = %q, want bob", found.Name)
	}
}

type customTableUser struct {
	ID int64 `db:"id" jet:"primary_key"`
}

func (*customTableUser) TableName() string { return "users" }

func TestEntityMetadataUsesTableNameMethod(t *testing.T) {
	meta, err := EntityMetadata(customTableUser{})
	if err != nil {
		t.Fatal(err)
	}
	if meta.TableName != "users" {
		t.Errorf("TableName = %q, want users", meta.TableName)
	}
}

type autoNowUser struct {
	ID        int64     `db:"id" jet:"primary_key,auto_increment"`
	UpdatedAt time.Time `db:"updated_at" jet:"auto_now"`
	Name      string    `db:"name"`
}

func TestRepositoryUpdateRefreshesAutoNow(t *testing.T) {
	url := os.Getenv("JETORM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("JETORM_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := ConnectURL(url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Pool().Exec(ctx, `CREATE TABLE auto_now_user (id bigserial PRIMARY KEY, updated_at timestamptz DEFAULT now(), name text)`); err != nil {
		t.Fatal(err)
	}
	defer db.Pool().Exec(ctx, `DROP TABLE auto_now_user`)

	repo, err := NewBaseRepository[autoNowUser, int64](db)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := repo.Save(ctx, &autoNowUser{Name: "ann"})
	if err != nil {
		t.Fatal(err)
	}
	before := saved.UpdatedAt
	saved.Name = "bob"
	updated, err := repo.Update(ctx, saved)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.UpdatedAt.After(before) {
		t.Errorf("UpdatedAt = %v, want a time after %v", updated.UpdatedAt, before)
	}
	if updated.Name != "bob" {
		t.Errorf("Name = %q, want bob", updated.Name)
	}
}
