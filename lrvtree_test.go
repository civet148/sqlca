package sqlca

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	types2 "github.com/civet148/sqlca/v3/internal/types"
)

type lrvTestNode struct {
	Id int64 `gorm:"column:id;primaryKey;autoIncrement"`
	LrvTree
}

func (lrvTestNode) TableName() string {
	return "lrv_test_nodes"
}

func newLRVTestEngine(t *testing.T) *Engine {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "lrv_tree.db")
	e, err := NewEngine("sqlite://"+dbPath, WithMaxConn(1), WithIdleConn(1))
	if err != nil {
		t.Fatalf("open sqlite engine error: %v", err)
	}
	t.Cleanup(func() {
		_ = e.Close()
	})
	_, _, err = e.ExecRaw(`CREATE TABLE lrv_test_nodes (
		id INTEGER PRIMARY KEY,
		left_val INTEGER NOT NULL,
		right_val INTEGER NOT NULL,
		depth INTEGER NOT NULL DEFAULT 0,
		parent_id INTEGER NOT NULL DEFAULT 0,
		root_path TEXT
	)`)
	if err != nil {
		t.Fatalf("create table error: %v", err)
	}
	return e
}

func insertLRVNode(t *testing.T, e *Engine, id int64, tree LrvTree) {
	t.Helper()
	rootPath, err := json.Marshal(tree.RootPath)
	if err != nil {
		t.Fatalf("marshal root path error: %v", err)
	}
	_, _, err = e.ExecRaw(`INSERT INTO lrv_test_nodes(id, left_val, right_val, depth, parent_id, root_path)
		VALUES (?, ?, ?, ?, ?, ?)`,
		id, tree.LeftVal, tree.RightVal, tree.Depth, tree.ParentId, string(rootPath))
	if err != nil {
		t.Fatalf("insert node [%d] error: %v", id, err)
	}
}

func insertLRVChild(t *testing.T, e *Engine, parentId, id int64) LrvTree {
	t.Helper()
	tx, err := e.TxBegin()
	if err != nil {
		t.Fatalf("begin tx error: %v", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.TxRollback()
		}
	}()

	var parent lrvTestNode
	if _, err = tx.Model(&parent).Id(parentId).Query(); err != nil {
		t.Fatalf("query parent [%d] error: %v", parentId, err)
	}
	childTree := parent.NewChild(parentId)
	if err = tx.ShiftLRV("lrv_test_nodes", childTree.LeftVal); err != nil {
		t.Fatalf("shift lrv tree error: %v", err)
	}
	insertLRVNode(t, tx, id, childTree)
	if err = tx.TxCommit(); err != nil {
		t.Fatalf("commit tx error: %v", err)
	}
	committed = true
	return childTree
}

func TestNewLrvRootAndNewChild(t *testing.T) {
	root := NewLrvRoot()
	if root.LeftVal != 1 || root.RightVal != 2 || root.Depth != 0 || root.ParentId != 0 || len(root.RootPath) != 0 {
		t.Fatalf("unexpected root: %+v", root)
	}

	child := root.NewChild(1)
	if child.LeftVal != 2 || child.RightVal != 3 || child.Depth != 1 || child.ParentId != 1 {
		t.Fatalf("unexpected child: %+v", child)
	}
	if !reflect.DeepEqual([]int64(child.RootPath), []int64{1}) {
		t.Fatalf("unexpected child root path: %v", child.RootPath)
	}
	// 计算子节点不能修改父节点
	if root.LeftVal != 1 || root.RightVal != 2 || root.Depth != 0 {
		t.Fatalf("parent changed after NewChild: %+v", root)
	}

	grandchild := child.NewChild(2)
	if grandchild.LeftVal != 3 || grandchild.RightVal != 4 || grandchild.Depth != 2 || grandchild.ParentId != 2 {
		t.Fatalf("unexpected grandchild: %+v", grandchild)
	}
	if !reflect.DeepEqual([]int64(grandchild.RootPath), []int64{1, 2}) {
		t.Fatalf("unexpected grandchild root path: %v", grandchild.RootPath)
	}
	if !reflect.DeepEqual([]int64(child.RootPath), []int64{1}) {
		t.Fatalf("child root path was mutated: %v", child.RootPath)
	}

	// parentId == 0 应返回全新根节点，不能污染原节点
	newRoot := child.NewChild(0)
	if newRoot.LeftVal != 1 || newRoot.RightVal != 2 || newRoot.Depth != 0 || newRoot.ParentId != 0 || len(newRoot.RootPath) != 0 {
		t.Fatalf("unexpected root from NewChild(0): %+v", newRoot)
	}
	if child.LeftVal != 2 || child.RightVal != 3 || child.Depth != 1 || child.ParentId != 1 {
		t.Fatalf("child changed after NewChild(0): %+v", child)
	}
	if !reflect.DeepEqual([]int64(child.RootPath), []int64{1}) {
		t.Fatalf("child root path changed after NewChild(0): %v", child.RootPath)
	}
}

func TestShiftLRVInsertTree(t *testing.T) {
	e := newLRVTestEngine(t)

	// 插入根节点
	insertLRVNode(t, e, 1, NewLrvRoot())

	// root -> A
	insertLRVChild(t, e, 1, 2)
	// A -> G
	insertLRVChild(t, e, 2, 3)
	// root -> B
	insertLRVChild(t, e, 1, 4)
	// root -> C (根节点第 3 个子节点)
	insertLRVChild(t, e, 1, 5)
	// root -> D (根节点第 4 个子节点)
	insertLRVChild(t, e, 1, 6)
	// B -> E (给有后续兄弟节点的非根节点添加子节点)
	insertLRVChild(t, e, 4, 7)

	var nodes []*lrvTestNode
	if _, err := e.Model(&nodes).Query(); err != nil {
		t.Fatalf("query nodes error: %v", err)
	}
	got := make(map[int64]lrvTestNode, len(nodes))
	for _, node := range nodes {
		got[node.Id] = *node
	}

	want := map[int64]struct {
		left, right int
		depth       int
		parent      int64
		rootPath    []int64
	}{
		1: {1, 14, 0, 0, nil},
		2: {2, 5, 1, 1, []int64{1}},
		3: {3, 4, 2, 2, []int64{1, 2}},
		4: {6, 9, 1, 1, []int64{1}},
		5: {10, 11, 1, 1, []int64{1}},
		6: {12, 13, 1, 1, []int64{1}},
		7: {7, 8, 2, 4, []int64{1, 4}},
	}
	if len(got) != len(want) {
		t.Fatalf("node count mismatch: got %d want %d", len(got), len(want))
	}
	for id, w := range want {
		n, ok := got[id]
		if !ok {
			t.Fatalf("missing node [%d]", id)
		}
		if n.LeftVal != w.left || n.RightVal != w.right || n.Depth != w.depth || n.ParentId != w.parent {
			t.Fatalf("node [%d] mismatch: got left=%d right=%d depth=%d parent=%d, want left=%d right=%d depth=%d parent=%d",
				id, n.LeftVal, n.RightVal, n.Depth, n.ParentId, w.left, w.right, w.depth, w.parent)
		}
		if !reflect.DeepEqual([]int64(n.RootPath), w.rootPath) {
			t.Fatalf("node [%d] root path mismatch: got %v want %v", id, n.RootPath, w.rootPath)
		}
	}

	// 校验所有节点左右值唯一且子树包含关系正确
	used := make(map[int]int64, len(nodes)*2)
	for _, n := range nodes {
		if n.LeftVal >= n.RightVal {
			t.Fatalf("invalid node interval [%d]: %d..%d", n.Id, n.LeftVal, n.RightVal)
		}
		for _, v := range []int{n.LeftVal, n.RightVal} {
			if owner, exists := used[v]; exists {
				t.Fatalf("duplicated value [%d] between nodes [%d] and [%d]", v, owner, n.Id)
			}
			used[v] = n.Id
		}
	}
	for _, n := range nodes {
		if n.ParentId == 0 {
			continue
		}
		parent, ok := got[n.ParentId]
		if !ok {
			t.Fatalf("node [%d] parent [%d] not found", n.Id, n.ParentId)
		}
		if !(parent.LeftVal < n.LeftVal && n.RightVal < parent.RightVal) {
			t.Fatalf("node [%d] %d..%d is not inside parent [%d] %d..%d",
				n.Id, n.LeftVal, n.RightVal, parent.Id, parent.LeftVal, parent.RightVal)
		}
		if n.Depth != parent.Depth+1 {
			t.Fatalf("node [%d] depth [%d] mismatch parent [%d] depth [%d]", n.Id, n.Depth, parent.Id, parent.Depth)
		}
	}
}

func TestShiftLRVCustomColumnsAndValidation(t *testing.T) {
	e := newLRVTestEngine(t)
	if _, _, err := e.ExecRaw(`CREATE TABLE alt_lrv_nodes (
		id INTEGER PRIMARY KEY,
		l_col INTEGER NOT NULL,
		r_col INTEGER NOT NULL
	)`); err != nil {
		t.Fatalf("create alt table error: %v", err)
	}
	if _, _, err := e.ExecRaw(`INSERT INTO alt_lrv_nodes(id, l_col, r_col) VALUES(1, 1, 2)`); err != nil {
		t.Fatalf("insert alt root error: %v", err)
	}
	if err := e.ShiftLRV("alt_lrv_nodes", 2, WithLeftCol("l_col"), WithRightCol("r_col")); err != nil {
		t.Fatalf("shift alt tree error: %v", err)
	}
	type altNode struct {
		Id    int64 `gorm:"column:id;primaryKey"`
		Left  int   `gorm:"column:l_col"`
		Right int   `gorm:"column:r_col"`
	}
	var alt altNode
	if _, err := e.Model(&alt).Table("alt_lrv_nodes").Id(1).Query(); err != nil {
		t.Fatalf("query alt root error: %v", err)
	}
	if alt.Left != 1 || alt.Right != 4 {
		t.Fatalf("unexpected alt root interval: %d..%d", alt.Left, alt.Right)
	}

	if err := e.ShiftLRV("", 2); err == nil {
		t.Fatalf("expected error for empty table name")
	}
	if err := e.ShiftLRV("alt_lrv_nodes", 0); err == nil {
		t.Fatalf("expected error for invalid left value")
	}
}

func TestForUpdateQuerySQL(t *testing.T) {
	e := &Engine{adapterType: types2.AdapterSqlx_MySQL}
	e.setTableName("users")
	e.setSelectColumns("id")
	e.operType = types2.OperType_Tx
	e.ForUpdate()
	query, _ := e.makeSqlxQuery(true)
	if !strings.Contains(query, "FOR UPDATE") {
		t.Fatalf("expected FOR UPDATE in query, got: %s", query)
	}
}
