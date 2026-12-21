package sqlca

// LrvTree 左右值树
type LrvTree struct {
	LeftVal  int                  `gorm:"column:left_val;index"`                   // 左值
	RightVal int                  `gorm:"column:right_val;index"`                  // 右值
	Depth    int                  `gorm:"column:depth;"`                           // 深度
	ParentId int64                `gorm:"column:parent_id;default:0"`              // 父ID
	RootPath KindBaseSlice[int64] `gorm:"column:root_path;type:json;default:null"` // 路径
}

// 创建左右值树根节点
func NewLrvRoot() LrvTree {
	return LrvTree{
		LeftVal:  1,
		RightVal: 2,
		Depth:    0,
	}
}

// 创建左右值树子节点
func (lr *LrvTree) NewChild(parentId int64) LrvTree {
	if parentId == 0 { // 写入节点为根节点
		return NewLrvRoot()
	}

	// 根据父节点的左右值确定当前节点的左右值
	nlr := &LrvTree{
		LeftVal:  lr.GetRightVal(),
		Depth:    lr.GetDepth() + 1,
		ParentId: parentId,
	}
	nlr.RightVal = nlr.GetLeftVal() + 1
	// 复制父节点路径后再追加，避免与父节点共享底层数组
	rootPath := make(KindBaseSlice[int64], 0, len(lr.GetRootPath())+1)
	rootPath = append(rootPath, lr.GetRootPath()...)
	nlr.RootPath = append(rootPath, parentId)
	return *nlr
}

func (lr *LrvTree) GetLeftVal() int {
	return lr.LeftVal
}
func (lr *LrvTree) GetRightVal() int {
	return lr.RightVal
}
func (lr *LrvTree) GetDepth() int {
	return lr.Depth
}
func (lr *LrvTree) GetParentId() int64 {
	return lr.ParentId
}

func (lr *LrvTree) GetRootPath() []int64 {
	return lr.RootPath
}
