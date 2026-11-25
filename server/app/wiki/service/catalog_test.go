package service

import (
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-admin/app/wiki/models"
)

var nineChapters = []string{
	"ch-phonics", "word-class", "sentence-elements", "basic-sentence-patterns",
	"sentence-mood", "tense", "non-finite", "clause", "vocabulary",
}

// 旧结构的顶层分类 code,种子不允许再建
var legacyCodes = []string{
	"english-system", "foundations", "parts-of-speech", "verb-system", "voice-nonfinite",
	"grammar-topics", "functional-english", "listening", "speaking", "reading", "writing",
	"learning-path", "exam-roadmap", "noun-article-preposition", "grammar",
}

func openDB(t *testing.T, path string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return db
}

func TestCatalogNodes_Shape(t *testing.T) {
	nodes := catalogNodes()
	seen := map[string]bool{}
	var top []string
	titles := map[string]bool{}
	for _, n := range nodes {
		if seen[n.code] {
			t.Fatalf("duplicate code %q", n.code)
		}
		if n.parent == "" {
			top = append(top, n.code)
		} else if !seen[n.parent] {
			t.Fatalf("%q: parent %q must come earlier", n.code, n.parent)
		}
		seen[n.code] = true
		if n.entry != nil {
			if n.entry.md == "" || n.entry.title == "" {
				t.Fatalf("%q: empty entry", n.code)
			}
			titles[n.entry.title] = true
		}
	}
	if !reflect.DeepEqual(top, nineChapters) {
		t.Fatalf("top-level = %v, want %v", top, nineChapters)
	}
	for _, e := range tenseEntries {
		if !seen[e.catCode] {
			t.Errorf("tenseEntries %q not placed in catalog", e.catCode)
		}
	}
	for _, u := range unplacedCatalog {
		if titles[u.title] {
			t.Errorf("unplaced entry %q is also seeded", u.title)
		}
		if u.md == "" || u.reason == "" {
			t.Errorf("unplaced entry %q missing md/reason", u.title)
		}
	}
}

func TestMigrate_EmptyDB(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), "empty.db"))
	if err := Migrate(db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	var top []string
	db.Model(&models.WikiCategory{}).Where("parent_id = 0").Order("sort").Pluck("code", &top)
	if !reflect.DeepEqual(top, nineChapters) {
		t.Fatalf("top-level = %v, want %v", top, nineChapters)
	}
	var n int64
	db.Model(&models.WikiCategory{}).Where("code IN ?", legacyCodes).Count(&n)
	if n != 0 {
		t.Fatalf("legacy categories created: %d", n)
	}
	var cats, entries int64
	db.Model(&models.WikiCategory{}).Count(&cats)
	db.Model(&models.WikiEntry{}).Count(&entries)
	if int(cats) != len(catalogNodes()) {
		t.Fatalf("categories = %d, want %d", cats, len(catalogNodes()))
	}

	// 管理员删掉的分类/条目,再次启动不能复活,也不能撞唯一索引
	var themes models.WikiCategory
	db.Where("code = ?", "vocabulary-themes").First(&themes)
	db.Delete(&themes)
	var ph models.WikiCategory
	db.Where("code = ?", "phonetics").First(&ph)
	db.Where("category_id = ?", ph.Id).Delete(&models.WikiEntry{})

	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var cats2, entries2 int64
	db.Model(&models.WikiCategory{}).Count(&cats2)
	db.Model(&models.WikiEntry{}).Count(&entries2)
	if cats2 != cats-1 || entries2 != entries-1 {
		t.Fatalf("after deletes + re-migrate: categories %d→%d, entries %d→%d (deleted rows resurrected?)", cats, cats2, entries, entries2)
	}
}

type catRow struct {
	Id, ParentId     int
	Name, Code, Icon string
	Sort             int
	DeletedAt        sql.NullString
}

type entryRow struct {
	Id, CategoryId            int
	Title, Summary, ContentMd string
	CefrMin, CefrMax          int
	Status                    string
	Sort                      int
	DeletedAt                 sql.NullString
}

func snapshot(t *testing.T, db *gorm.DB) (map[int]catRow, map[int]entryRow) {
	t.Helper()
	var cs []catRow
	var es []entryRow
	if err := db.Table("wiki_category").Select("id, parent_id, name, code, icon, sort, deleted_at").Scan(&cs).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("wiki_entry").Select("id, category_id, title, summary, content_md, cefr_min, cefr_max, status, sort, deleted_at").Scan(&es).Error; err != nil {
		t.Fatal(err)
	}
	cm, em := map[int]catRow{}, map[int]entryRow{}
	for _, c := range cs {
		cm[c.Id] = c
	}
	for _, e := range es {
		em[e.Id] = e
	}
	return cm, em
}

// 对仓库内容主库的一份拷贝跑迁移:已有分类/条目一字不改,只补 catalog 里的缺口,且幂等。
func TestMigrate_RepoDBCopy(t *testing.T) {
	src := filepath.Join("..", "..", "..", "go-admin-db.db")
	in, err := os.Open(src)
	if err != nil {
		t.Skipf("repo db not found: %v", err)
	}
	defer in.Close()
	dst := filepath.Join(t.TempDir(), "copy.db")
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	out.Close()

	db := openDB(t, dst)
	beforeCats, beforeEntries := snapshot(t, db)
	nonEmpty := map[int]bool{}
	for _, e := range beforeEntries {
		nonEmpty[e.CategoryId] = true
	}

	if err := Migrate(db); err != nil {
		t.Fatalf("migrate on repo db copy: %v", err)
	}
	afterCats, afterEntries := snapshot(t, db)

	for id, c := range beforeCats {
		if afterCats[id] != c {
			t.Errorf("category %d changed: %+v → %+v", id, c, afterCats[id])
		}
	}
	for id, e := range beforeEntries {
		if afterEntries[id] != e {
			t.Errorf("entry %d (%s) changed", id, e.Title)
		}
	}

	catalogCodes := map[string]bool{}
	for _, n := range catalogNodes() {
		catalogCodes[n.code] = true
	}
	for id, c := range afterCats {
		if _, ok := beforeCats[id]; ok {
			continue
		}
		if !catalogCodes[c.Code] || c.ParentId == 0 {
			t.Errorf("unexpected new category %+v", c)
		}
		t.Logf("+ category %-28s %s (parent %d)", c.Code, c.Name, c.ParentId)
	}
	for id, e := range afterEntries {
		if _, ok := beforeEntries[id]; ok {
			continue
		}
		if nonEmpty[e.CategoryId] {
			t.Errorf("new entry %q added to a category that already had entries", e.Title)
		}
		t.Logf("+ entry    %-28s %s", afterCats[e.CategoryId].Code, e.Title)
	}

	// 幂等:再跑一次不再有任何变化
	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	againCats, againEntries := snapshot(t, db)
	if !reflect.DeepEqual(againCats, afterCats) || !reflect.DeepEqual(againEntries, afterEntries) {
		t.Fatalf("second migrate changed data")
	}
}
