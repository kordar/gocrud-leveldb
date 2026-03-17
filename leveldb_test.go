package gocrud_leveldb

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kordar/gocrud"
	"github.com/syndtr/goleveldb/leveldb"
)

type Demo struct {
	Name string `json:"name"`
	Age  int64  `json:"age"`
}

func openDB(t *testing.T) (*leveldb.DB, func()) {
	t.Helper()
	root := os.Getenv("GOCRUD_LEVELDB_PATH")
	if root == "" {
		t.Skip("GOCRUD_LEVELDB_PATH is empty")
	}
	path := filepath.Join(root, "gocrud_leveldb_test")
	db, err := leveldb.OpenFile(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return db, func() {
		_ = db.Close()
	}
}

func TestGocrudIntegration(t *testing.T) {
	db, closeFn := openDB(t)
	defer closeFn()

	InitExec()

	tbl := NewLevelTable(db, "demo", "name")
	table := &tbl

	formBody := gocrud.NewFormBody("leveldb", context.Background())
	formBody.Object = map[string]interface{}{
		"name": "tom",
		"age":  82,
	}
	form := NewLevelFormBody(formBody)
	model := Demo{}
	if _, err := form.Create(&model, table, nil); err != nil {
		t.Fatal(err)
	}

	searchBody := gocrud.NewSearchBody("leveldb", context.Background())
	searchBody.Page = 1
	searchBody.PageSize = 10
	searchBody.Conditions = []gocrud.Condition{
		{Key: "name", Type: "EQ", Value: "tom"},
	}
	searchBody.Sorts = []gocrud.Sort{
		{Key: "age", Type: "DESC"},
	}

	search := NewLevelSearchBody(searchBody)
	tx, err := search.LevelPaginate(table, nil)
	if err != nil {
		t.Fatal(err)
	}
	list := make([]Demo, 0)
	tx.Find(&list)
	if tx.Err() != nil {
		t.Fatal(tx.Err())
	}
	if len(list) == 0 {
		t.Fatal("expect non-empty list")
	}
}
