package main

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/civet148/log/v2"
	"github.com/civet148/sqlca/v3"
	"github.com/civet148/sqlca/v3/example/models"
)

var db *sqlca.Engine

func init() {
	var err error
	var opts = []sqlca.Option{
		sqlca.WithDebug(),
		sqlca.WithMaxConn(100),
		sqlca.WithIdleConn(5),
		//sqlca.WithSSH(&sqlca.SSH{ //SSH tunnel config
		//	User:     "root",
		//	Password: "123456",
		//	Host:     "192.168.0.19:22",
		//}),
		sqlca.WithRedisConfig(&sqlca.RedisConfig{ //redis distribution lock config
			Address:  "127.0.0.1:6379",
			Password: "123456",
			//SentinelConfig: &redigo.SentinelConfig{
			//	MasterName:       "redis-master",
			//	SentinelPassword: "",
			//},
		}),
		sqlca.WithAutoMigrate(),
		sqlca.WithReplicas("127.0.0.1:3306"),
	}
	db, err = sqlca.NewEngine("mysql://root:123456@127.0.0.1:3306/test?charset=utf8mb4", opts...)
	if err != nil {
		log.Errorf("connect database error: %s", err)
		return
	}
	// 1. 自动迁移模型
	requireNoError(MigrateAllModels(db))

	// 2. 清理所有数据，确保数据库为空
	requireNoError(CleanAllData(db))

	// 3. 插入测试数据
	requireNoError(InsertTestData(db))

	// 4. 验证数据插入
	requireNoError(VerifyTestData(db))
}

func main() {
	// 测试普通变量查询
	requireNoError(TestQueryByNormalVars(db))

	// 测试左右值树(users表)
	requireNoError(TestLrvTreeUsers(db))

	// 测试关联查询
	requireNoError(TestPreload(db))

	// 测试更新功能
	requireNoError(TestUpdate(db))

	// 测试删除功能
	requireNoError(TestDelete(db))

	// 测试事务处理
	requireNoError(TestTransaction(db))

	// 测试批量插入
	requireNoError(TestInsertBatch(db))

	// 测试查询限制
	requireNoError(TestQueryLimit(db))

	// 测试查询无结果
	requireError(TestQueryErrNotFound(db))

	// 测试分页查询
	requireNoError(TestQueryByPage(db))

	// 测试条件查询
	requireNoError(TestQueryByCondition(db))

	// 测试分组查询
	requireNoError(TestQueryByGroup(db))

	// 测试统计行数
	requireNoError(TestQueryCountRows(db))

	// 测试联表查询
	requireNoError(TestQueryJoins(db))

	// 测试 OR 条件查询
	requireNoError(TestQueryOr(db))

	// 测试原始 SQL 查询
	requireNoError(TestQueryRawSQL(db))

	// 测试 JSON 字段查询
	requireNoError(TestQueryWithJsonColumn(db))

	// 测试通过 Map 更新
	requireNoError(TestUpdateByMap(db))

	// 测试事务封装
	requireNoError(TestTransactionWrapper(db))

	// 测试执行原始 SQL
	requireNoError(TestExecRawSQL(db))

	// 测试地理位置坐标操作
	requireNoError(TestUpsertPoint(db))
	requireNoError(TestUpdatePointByExpress(db))

	// 测试通过sqlca.Engine对象获取Where条件
	requireNoError(TestConditionFromSqlcaEngine(db))

	// 测试批量保存数据（不同对象类型）
	requireNoError(TestSaveModels(db))

	log.Infof("所有数据库测试验证通过！")

	// 测试分布式锁
	requireNoError(TestDistributionLock(db))
}

func requireNoError(err error) {
	if err != nil {
		log.Panic(err)
	}
}

func requireError(err error) {
	if err == nil {
		log.Panic(err)
	}
}

func MigrateAllModels(db *sqlca.Engine) (err error) {
	return db.AutoMigrate(context.Background(), AfterMigrate,
		&models.User{}, &models.UserProfile{}, &models.Role{}, &models.UserRole{},
		&models.InventoryData{}, &models.InventoryIn{}, &models.InventoryOut{})
}

func AfterMigrate(ctx context.Context, db *sqlca.Engine) {
	log.Infof("数据表迁移成功...")
}

func CleanAllData(db *sqlca.Engine) (err error) {
	// 按依赖关系顺序删除数据
	tables := []string{"user_roles", "user_profiles", "roles", "users", "inventory_in", "inventory_out", "inventory_data"}
	for _, table := range tables {
		_, _, err = db.Model(nil).ExecRaw(fmt.Sprintf("DELETE FROM %s", table))
		if err != nil {
			return log.Errorf("清理表 %s 数据失败: %s", table, err)
		}
	}
	log.Infof("所有表数据清理完成")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func InsertTestData(db *sqlca.Engine) (err error) {
	// 1. 插入角色数据
	roles := []*models.Role{
		{
			Id: 1,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Name: "admin",
		},
		{
			Id: 2,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Name: "user",
		},
	}

	for _, role := range roles {
		_, err = db.Model(role).Upsert()
		if err != nil {
			return log.Errorf("插入角色数据失败: %s", err)
		}
	}

	// 2. 插入用户数据
	users := []*models.User{
		{
			Id: 1,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "admin",
			Email:    "admin@hotmail.com",
		},
		{
			Id: 2,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "civet148",
			Email:    "civet148@126.com",
		},
		{
			Id: 3,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "lory",
			Email:    "lory@126.com",
		},
	}

	for _, user := range users {
		err = db.TxFunc(func(tx *sqlca.Engine) error {
			if _, _, err := tx.Model(user).Insert(); err != nil {
				return log.Errorf("插入用户数据失败: %s", err)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	// 3. 插入用户资料数据
	profiles := []*models.UserProfile{
		{
			Id: 1,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId:  1,
			Avatar:  "https://www.hello.com/lory.jpg",
			Address: "中国北京市朝阳区A座",
		},
		{
			Id: 2,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId:  2,
			Avatar:  "https://www.hello.com/civet148.jpg",
			Address: "中国上海市浦东新区B座",
		},
	}

	for _, profile := range profiles {
		_, err = db.Model(profile).Upsert()
		if err != nil {
			return log.Errorf("插入用户资料数据失败: %s", err)
		}
	}

	// 4. 插入用户角色关联数据
	userRoles := []*models.UserRole{
		{
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId: 1,
			RoleId: 1,
		},
		{
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId: 1,
			RoleId: 2,
		},
		{
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId: 2,
			RoleId: 2,
		},
	}

	for _, userRole := range userRoles {
		_, err = db.Model(userRole).Upsert()
		if err != nil {
			return log.Errorf("插入用户角色关联数据失败: %s", err)
		}
	}

	// 5. 插入库存数据
	price := float64(12.33)
	inventoryData := &models.InventoryData{
		Id: uint64(db.NewID()),
		BaseModel: models.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		IsFrozen: models.FrozenState_False,
		Name:     "齿轮",
		SerialNo: "SNO_001",
		Quantity: 1000,
		Price:    &price,
		ProductExtra: &models.ProductExtraData{
			SpecsValue: "齿数：30",
			AvgPrice:   sqlca.NewDecimal(30.8),
		},
	}

	_, _, err = db.Model(inventoryData).Insert()
	if err != nil {
		return log.Errorf("插入库存数据失败: %s", err)
	}

	log.Infof("测试数据插入完成")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func VerifyTestData(db *sqlca.Engine) (err error) {
	// 1. 验证角色数据
	var roles []*models.Role
	count, err := db.Model(&roles).UseReplica().UseReplica().Query()
	if err != nil {
		return log.Errorf("查询角色数据失败: %s", err)
	}
	if count != 2 {
		return log.Errorf("角色数据数量不正确，期望 2，实际 %d", count)
	}
	log.Infof("角色数据验证通过，共 %d 条", count)

	// 2. 验证用户数据
	var users []*models.User
	count, err = db.Model(&users).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询用户数据失败: %s", err)
	}
	if count != 3 {
		return log.Errorf("用户数据数量不正确，期望 3，实际 %d", count)
	}
	log.Infof("用户数据验证通过，共 %d 条", count)

	// 3. 验证用户资料数据
	var profiles []*models.UserProfile
	count, err = db.Model(&profiles).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询用户资料数据失败: %s", err)
	}
	if count != 2 {
		return log.Errorf("用户资料数据数量不正确，期望 2，实际 %d", count)
	}
	log.Infof("用户资料数据验证通过，共 %d 条", count)

	// 4. 验证库存数据
	var inventoryData []*models.InventoryData
	count, err = db.Model(&inventoryData).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存数据失败: %s", err)
	}
	if count != 1 {
		return log.Errorf("库存数据数量不正确，期望 1，实际 %d", count)
	}
	log.Infof("库存数据验证通过，共 %d 条", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestLrvTreeUsers(db *sqlca.Engine) (err error) {
	// 独立的左右值树测试：在事务中往 users 表插入 14 个用户节点，
	// 校验左右值、深度、父 ID、路径和嵌套区间关系，最后回滚不污染现有数据。
	db.TxFunc(func(tx *sqlca.Engine) error {

		// 查询现有用户，计算新树起始左值，避免与已有树的区间冲突
		var existingUsers []*models.User
		if _, err = tx.Model(&existingUsers).Query(); err != nil {
			return log.Errorf("查询现有用户失败: %s", err)
		}
		var maxRight int64
		for _, user := range existingUsers {
			if user.RightVal > maxRight {
				maxRight = user.RightVal
			}
		}
		baseLeft := maxRight + 1

		// 最终树结构（14 个用户）：
		// root
		// ├── A
		// │   ├── A1
		// │   │   ├── A1a
		// │   │   └── A1b
		// │   └── A2
		// ├── B
		// │   ├── B1
		// │   ├── B2
		// │   │   └── B2a
		// │   └── B3
		// ├── C
		// │   └── C1
		// └── D
		type lrvNodeSpec struct {
			key      string
			userName string
			parent   string
			left     int64
			right    int64
			depth    int64
		}
		// specs 顺序即插入顺序，覆盖多层嵌套、根节点第3/4个子节点、
		// 以及给已有后续兄弟节点的非根节点添加子节点等场景。
		specs := []lrvNodeSpec{
			{key: "root", userName: "lrv_tree_root", left: 1, right: 28, depth: 0},
			{key: "A", userName: "lrv_tree_a", parent: "root", left: 2, right: 11, depth: 1},
			{key: "A1", userName: "lrv_tree_a1", parent: "A", left: 3, right: 8, depth: 2},
			{key: "A1a", userName: "lrv_tree_a1a", parent: "A1", left: 4, right: 5, depth: 3},
			{key: "A1b", userName: "lrv_tree_a1b", parent: "A1", left: 6, right: 7, depth: 3},
			{key: "A2", userName: "lrv_tree_a2", parent: "A", left: 9, right: 10, depth: 2},
			{key: "B", userName: "lrv_tree_b", parent: "root", left: 12, right: 21, depth: 1},
			{key: "B1", userName: "lrv_tree_b1", parent: "B", left: 13, right: 14, depth: 2},
			{key: "B2", userName: "lrv_tree_b2", parent: "B", left: 15, right: 18, depth: 2},
			{key: "B2a", userName: "lrv_tree_b2a", parent: "B2", left: 16, right: 17, depth: 3},
			{key: "C", userName: "lrv_tree_c", parent: "root", left: 22, right: 25, depth: 1},
			{key: "C1", userName: "lrv_tree_c1", parent: "C", left: 23, right: 24, depth: 2},
			{key: "D", userName: "lrv_tree_d", parent: "root", left: 26, right: 27, depth: 1},
			{key: "B3", userName: "lrv_tree_b3", parent: "B", left: 19, right: 20, depth: 2},
		}
		if len(specs) < 10 {
			return log.Errorf("左右值树测试用户数量不足10个: %d", len(specs))
		}

		ids := make(map[string]uint64, len(specs))
		paths := make(map[string][]int64, len(specs))

		// 插入根节点
		rootUser := &models.User{
			Id: tx.NewID().Uint64(),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: specs[0].userName,
			Email:    specs[0].userName + "@test.com",
		}
		rootTree := sqlca.NewLrvRoot()
		rootTree.LeftVal = int(baseLeft)
		rootTree.RightVal = int(baseLeft + 1)
		rootUser.LrvTree = rootTree
		if _, _, err = tx.Model(rootUser).Insert(); err != nil {
			return log.Errorf("插入左右值树根用户失败: %s", err)
		}
		ids[specs[0].key] = rootUser.Id
		paths[specs[0].key] = nil

		// 依次插入子节点
		for _, spec := range specs[1:] {
			parentId, ok := ids[spec.parent]
			if !ok {
				return log.Errorf("左右值树测试数据父节点不存在: %s", spec.parent)
			}
			parent := &models.User{}
			if _, err = tx.Model(&parent).Id(parentId).ForUpdate().Query(); err != nil {
				return log.Errorf("查询父节点 [%s] 失败: %s", spec.parent, err)
			}
			childTree := parent.LrvTree.NewChild(int64(parentId))
			if err = tx.ShiftLRV("users", childTree.LeftVal); err != nil {
				return log.Errorf("调整左右值树失败 [%s]: %s", spec.key, err)
			}
			user := &models.User{
				Id: tx.NewID().Uint64(),
				BaseModel: models.BaseModel{
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				},
				UserName: spec.userName,
				Email:    spec.userName + "@test.com",
				LrvTree:  childTree,
			}
			if _, _, err = tx.Model(user).Insert(); err != nil {
				return log.Errorf("插入左右值树节点 [%s] 失败: %s", spec.key, err)
			}
			ids[spec.key] = user.Id
			paths[spec.key] = append(append([]int64{}, paths[spec.parent]...), int64(parentId))
		}

		// 查询所有用户并按用户名前缀过滤出本次测试创建的节点
		var allUsers []*models.User
		if _, err = tx.Model(&allUsers).Query(); err != nil {
			return log.Errorf("查询左右值树测试用户失败: %s", err)
		}
		testUsers := make(map[uint64]*models.User, len(specs))
		for _, user := range allUsers {
			if strings.HasPrefix(user.UserName, "lrv_tree_") {
				testUsers[user.Id] = user
			}
		}
		if len(testUsers) != len(specs) {
			return log.Errorf("左右值树测试用户数量不正确，期望 %d，实际 %d", len(specs), len(testUsers))
		}

		// 校验每个节点的左右值、深度、父 ID 和路径
		usedValues := make(map[int64]uint64, len(specs)*2)
		for _, spec := range specs {
			id := ids[spec.key]
			user, ok := testUsers[id]
			if !ok {
				return log.Errorf("左右值树测试节点 [%s] 未找到", spec.key)
			}
			wantLeft := baseLeft + spec.left - 1
			wantRight := baseLeft + spec.right - 1
			gotLeft := int64(user.LrvTree.GetLeftVal())
			gotRight := int64(user.LrvTree.GetRightVal())
			gotDepth := int64(user.LrvTree.GetDepth())
			gotParentId := user.LrvTree.GetParentId()
			if gotLeft != wantLeft || gotRight != wantRight {
				return log.Errorf("节点 [%s] 左右值不正确，期望 [%d,%d]，实际 [%d,%d]",
					spec.key, wantLeft, wantRight, gotLeft, gotRight)
			}
			if gotLeft >= gotRight {
				return log.Errorf("节点 [%s] 区间非法: [%d,%d]", spec.key, gotLeft, gotRight)
			}
			if gotDepth != spec.depth {
				return log.Errorf("节点 [%s] 深度不正确，期望 %d，实际 %d", spec.key, spec.depth, gotDepth)
			}
			var wantParentId int64
			if spec.parent != "" {
				wantParentId = int64(ids[spec.parent])
			}
			if gotParentId != wantParentId {
				return log.Errorf("节点 [%s] 父ID不正确，期望 %d，实际 %d", spec.key, wantParentId, gotParentId)
			}
			if !reflect.DeepEqual([]int64(user.LrvTree.GetRootPath()), paths[spec.key]) {
				return log.Errorf("节点 [%s] 路径不正确，期望 %v，实际 %v", spec.key, paths[spec.key], user.LrvTree.GetRootPath())
			}
			for _, value := range []int64{gotLeft, gotRight} {
				if ownerId, exists := usedValues[value]; exists {
					return log.Errorf("左右值重复 [%d]，节点 [%d] 和节点 [%d]", value, ownerId, id)
				}
				usedValues[value] = id
			}
			// 校验非根节点必须被父节点区间包含
			if spec.parent != "" {
				parentId := ids[spec.parent]
				parent, ok := testUsers[parentId]
				if !ok {
					return log.Errorf("节点 [%s] 的父节点 [%s] 未找到", spec.key, spec.parent)
				}
				parentLeft := int64(parent.LrvTree.GetLeftVal())
				parentRight := int64(parent.LrvTree.GetRightVal())
				if !(parentLeft < gotLeft && gotRight < parentRight) {
					return log.Errorf("节点 [%s] 区间 [%d,%d] 未被父节点 [%s] 区间 [%d,%d] 包含",
						spec.key, gotLeft, gotRight, spec.parent, parentLeft, parentRight)
				}
			}
		}

		log.Infof("左右值树测试通过，共验证 %d 个 users 用户节点", len(specs))
		fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
		return nil
	})
	return nil
}

func TestPreload(db *sqlca.Engine) (err error) {
	// 测试关联查询
	var users []*models.User
	rows, err := db.Model(&users).UseReplica().Preload("Roles", "id > ?", 0).Preload("Profile").Limit(2).Query()
	if err != nil {
		return log.Errorf("关联查询失败: %s", err)
	}

	if len(users) != 2 {
		return log.Errorf("关联查询用户数量不正确，期望 2，实际 %d", len(users))
	}

	// 验证第一个用户的关联数据
	user1 := users[0]
	if len(user1.Roles) != 2 {
		return log.Errorf("用户 %s 的角色数量不正确，期望 2，实际 %d", user1.UserName, len(user1.Roles))
	}
	if user1.Profile.UserId != user1.Id {
		return log.Errorf("用户 %s 的资料关联不正确", user1.UserName)
	}
	log.Json("user1", user1)

	// 验证第二个用户的关联数据
	user2 := users[1]
	if len(user2.Roles) != 1 {
		return log.Errorf("用户 %s 的角色数量不正确，期望 1，实际 %d", user2.UserName, len(user2.Roles))
	}
	if user2.Profile.UserId != user2.Id {
		return log.Errorf("用户 %s 的资料关联不正确", user2.UserName)
	}
	log.Json("user2", user2)
	log.Infof("关联查询测试通过，共 %d 条记录", rows)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestUpdate(db *sqlca.Engine) (err error) {
	// 1. 更新用户信息
	var user *models.User
	_, err = db.Model(&user).Id(1).MustFind()
	if err != nil {
		return log.Errorf("查询用户失败: %s", err)
	}

	oldEmail := user.Email
	user.Email = "lory_updated@hotmail.com"
	_, err = db.Model(&user).Select("email").Update()
	if err != nil {
		return log.Errorf("更新用户失败: %s", err)
	}

	// 验证更新结果
	var updatedUser *models.User
	_, err = db.Model(&updatedUser).Id(1).MustFind()
	if err != nil {
		return log.Errorf("查询更新后的用户失败: %s", err)
	}

	if updatedUser.Email == oldEmail {
		return log.Errorf("用户邮箱未更新")
	}

	// 2. 更新库存信息
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	oldQuantity := inventory.Quantity
	inventory.Quantity = 1500
	_, err = db.Model(&inventory).Select("quantity").Update()
	if err != nil {
		return log.Errorf("更新库存失败: %s", err)
	}

	// 验证更新结果
	var updatedInventory *models.InventoryData
	_, err = db.Model(&updatedInventory).Id(inventory.Id).MustFind()
	if err != nil {
		return log.Errorf("查询更新后的库存失败: %s", err)
	}

	if updatedInventory.Quantity == oldQuantity {
		return log.Errorf("库存数量未更新")
	}

	log.Infof("更新功能测试通过")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestDelete(db *sqlca.Engine) (err error) {
	// 1. 删除用户角色关联
	_, err = db.Model(&models.UserRole{}).Where("user_id = ? AND role_id = ?", 1, 1).Delete()
	if err != nil {
		return log.Errorf("删除用户角色关联失败: %s", err)
	}

	// 验证删除结果
	var userRoles []*models.UserRole
	count, err := db.Model(&userRoles).Where("user_id = ?", 1).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询用户角色关联失败: %s", err)
	}

	if count != 1 {
		return log.Errorf("用户角色关联删除失败，期望 1，实际 %d", count)
	}

	// 2. 删除库存数据
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	inventoryId := inventory.Id
	_, err = db.Model(&models.InventoryData{}).Id(inventoryId).Delete()
	if err != nil {
		return log.Errorf("删除库存失败: %s", err)
	}

	// 验证删除结果
	var deletedInventory *models.InventoryData
	_, err = db.Model(&deletedInventory).Id(inventoryId).MustFind()
	if err == nil {
		return log.Errorf("库存数据未删除")
	}
	// 确认错误是因为记录未找到
	if !strings.Contains(err.Error(), "record not found") {
		return log.Errorf("查询删除后的库存失败: %s", err)
	}

	log.Infof("删除功能测试通过")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestTransaction(db *sqlca.Engine) (err error) {
	// 测试事务处理

	err = db.TxFunc(func(tx *sqlca.Engine) error {

		// 1. 在事务中插入新用户
		newUser := &models.User{
			Id: 9,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "txuser",
			Email:    "txuser@example.com",
		}

		_, err = tx.Model(newUser).Upsert()
		if err != nil {
			return log.Errorf("事务中插入用户失败: %s", err)
		}

		// 2. 在事务中插入用户资料
		newProfile := &models.UserProfile{
			Id: 9,
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserId:  9,
			Avatar:  "https://www.hello.com/test.jpg",
			Address: "中国广州市天河区C座",
		}

		_, err = tx.Model(newProfile).Upsert()
		if err != nil {
			return log.Errorf("事务中插入用户资料失败: %s", err)
		}

		return nil
	})
	if err != nil {
		return log.Errorf("事务处理失败: %s", err)
	}

	// 验证事务结果
	var user *models.User
	_, err = db.Model(&user).Id(9).Preload("Profile").UseReplica().Query()
	if err != nil {
		return log.Errorf("查询事务中创建的用户失败: %s", err)
	}

	if user == nil {
		return log.Errorf("事务中创建的用户未找到")
	}

	if user.Profile.UserId != user.Id {
		return log.Errorf("事务中创建的用户资料关联不正确")
	}

	log.Infof("事务处理测试通过")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestInsertBatch(db *sqlca.Engine) (err error) {
	// 批量插入测试
	var dos = []models.InventoryData{
		{
			Id: uint64(db.NewID()),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			IsFrozen:     models.FrozenState_False,
			Name:         "齿轮",
			SerialNo:     "SNO_002",
			Quantity:     1000,
			ProductExtra: nil,
		},
		{
			Id: uint64(db.NewID()),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			IsFrozen: models.FrozenState_False,
			Name:     "轮胎",
			SerialNo: "SNO_003",
			Quantity: 2000,
			ProductExtra: &models.ProductExtraData{
				SpecsValue: "17英寸",
				AvgPrice:   sqlca.NewDecimal(450.5),
			},
		},
	}

	_, rowsAffected, err := db.Model(&dos).Ignore().Insert()
	if err != nil {
		return log.Errorf("批量数据插入错误: %s", err)
	}
	log.Infof("批量数据插入数量：%v", rowsAffected)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryLimit(db *sqlca.Engine) (err error) {
	// 测试查询限制
	var dos []*models.InventoryData
	count, err := db.Model(&dos).
		Select("id, name, serial_no, quantity, product_extra").
		Limit(5).
		Desc("created_at").
		Query()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("1.查询结果数据条数: %d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryErrNotFound(db *sqlca.Engine) (err error) {
	// 测试查询无结果
	var do *models.InventoryData
	_, err = db.Model(&do).Id(uint64(9999999999999999999)).MustFind()
	if err == nil {
		return log.Errorf("应该返回错误，但没有返回")
	}
	log.Infof("查询无结果测试通过: %s", err)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return err
}

func TestQueryByPage(db *sqlca.Engine) (err error) {
	// 测试分页查询
	var dos []*models.InventoryData
	count, total, err := db.Model(&dos).
		Page(1, 20).
		Desc("created_at").
		QueryEx()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("查询结果条数: %d 数据库总数：%v", count, total)
	for _, d := range dos {
		log.Infof("库存记录 ID: %d, Name: %s, Serial No: %s, Quantity: %f", d.Id, d.Name, d.SerialNo, d.Quantity)
	}
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryByCondition(db *sqlca.Engine) (err error) {
	// 测试条件查询
	var dos []*models.InventoryData
	count, err := db.Model(&dos).
		Where("is_frozen in (?)", []int{models.FrozenState_False, models.FrozenState_Ture}).
		Gt("quantity", 0).
		Gte("created_at", "2026-01-01 00:00:00").
		Desc("created_at").
		Query()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("查询结果数据条数: %d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryByGroup(db *sqlca.Engine) (err error) {
	// 测试分组查询
	var dos []*models.InventoryData
	count, total, err := db.Model(&dos).
		Select("is_frozen", "SUM(quantity) AS quantity").
		Gt("quantity", 0).
		GroupBy("is_frozen").
		QueryEx()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("查询返回数据条数: %d 总数：%d", count, total)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryCountRows(db *sqlca.Engine) (err error) {
	// 测试统计行数
	count, err := db.Model(&models.InventoryData{}).Where("is_frozen", models.FrozenState_False).CountRows()
	if err != nil {
		return log.Errorf(err.Error())
	}
	log.Infof("select 统计总行数：%d", count)

	count, err = db.Model(&models.InventoryData{}).
		GroupBy("is_frozen").
		Where("created_at > ? AND is_frozen = ?", "2026-01-01 00:00:00", models.FrozenState_False).
		CountRows()
	if err != nil {
		return log.Errorf(err.Error())
	}
	log.Infof("group by 统计总行数：%d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryJoins(db *sqlca.Engine) (err error) {
	// 测试联表查询
	var do struct{}
	count, err := db.Model(&do).
		Select("a.id as product_id", "a.name AS product_name", "b.quantity", "b.weight").
		Table("inventory_data a").
		LeftJoin("inventory_in b").
		On("a.id=b.product_id").
		Gt("a.quantity", 0).
		Eq("a.is_frozen", 0).
		Gte("a.created_at", "2026-01-01 00:00:00").
		Query()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("查询结果数据条数: %d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryOr(db *sqlca.Engine) (err error) {
	// 测试 OR 条件查询
	var dos []*models.InventoryData

	count, err := db.Model(&dos).
		And("create_id = ?", 0).
		Or("name = ?", "齿轮").
		Or("serial_no = ?", "SNO_001").
		Desc("created_at").
		Limit(5).
		Query()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("查询结果数据条数: %d", count)

	// 测试 AND 和 OR 组合条件
	var andConditions = make(map[string]interface{})
	var orConditions = make(map[string]interface{})

	andConditions["create_id"] = 0    //create_id = 0
	andConditions["is_frozen"] = 0    //is_frozen = 0
	andConditions["quantity > ?"] = 0 //quantity > 0

	orConditions["name = ?"] = "齿轮"
	orConditions["serial_no = ?"] = "SNO_001"

	count, err = db.Model(&dos).
		And(andConditions).
		Or(orConditions).
		Desc("created_at").
		Limit(5).
		Query()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("组合条件查询结果数据条数: %d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryRawSQL(db *sqlca.Engine) (err error) {
	// 测试原始 SQL 查询
	var rows []*models.InventoryData

	_, err = db.Model(&rows).UseReplica().QueryRaw("SELECT * FROM inventory_data WHERE is_frozen in (?) AND quantity > ?", []models.FrozenState{0, 1}, 10)
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("原始 SQL 查询成功，返回 %d 条记录", len(rows))
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryByNormalVars(db *sqlca.Engine) (err error) {
	// 测试普通变量查询
	var name, serialNo string
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	_, err = db.Model(&name, &serialNo).
		Table("inventory_data").
		Select("name, serial_no").
		Id(inventory.Id).
		MustFind()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("数据ID: %v name=%s serial_no=%s", inventory.Id, name, serialNo)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestQueryWithJsonColumn(db *sqlca.Engine) (err error) {
	// 测试 JSON 字段查询
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	var do models.InventoryData
	_, err = db.Model(&do).
		Table("inventory_data").
		Id(inventory.Id).
		MustFind()
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Json(do)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestUpdateByMap(db *sqlca.Engine) (err error) {
	// 测试通过 Map 更新
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	var updates = map[string]interface{}{
		"quantity":      2100, //更改库存
		"price":         300,  //更改价格
		"product_extra": nil,  //设置产品扩展数据为NULL
	}

	_, err = db.Model(updates).Table("inventory_data").Id(inventory.Id).Update()
	if err != nil {
		return log.Errorf("更新错误：%s", err)
	}
	log.Infof("通过 Map 更新成功")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestTransactionWrapper(db *sqlca.Engine) (err error) {
	// 测试事务封装
	strOrderNo := time.Now().Format("20060102150405.000000000")
	err = db.TxFunc(func(tx *sqlca.Engine) error {
		var err error
		// 执行事务操作
		quantity := float64(20)
		weight := float64(200.3)
		_, _, err = tx.Model(&models.InventoryIn{
			Id: uint64(db.NewID()),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			ProductId: 1,
			OrderNo:   strOrderNo,
			UserId:    3,
			UserName:  "testuser",
			Quantity:  quantity,
			Weight:    weight,
			Remark:    "产品入库",
		}).Insert()
		if err != nil {
			return log.Errorf("数据插入错误: %s", err)
		}
		return nil
	})

	if err != nil {
		return log.Errorf("事务失败：%s", err)
	}
	log.Infof("事务封装测试通过")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestExecRawSQL(db *sqlca.Engine) (err error) {
	// 测试执行原始 SQL
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	var sb = sqlca.NewStringBuilder()
	sb.Append("UPDATE inventory_data")
	sb.Append("SET quantity = ?", 10)
	sb.Append("WHERE id = ?", inventory.Id)

	strQuery := sb.String()
	affectedRows, lastInsertId, err := db.Model(nil).ExecRaw(strQuery)
	if err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("受影响的行数：%d 最后插入的ID：%d", affectedRows, lastInsertId)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestUpsertPoint(db *sqlca.Engine) (err error) {
	// 测试地理位置坐标插入/更新
	price := 243.3
	do := &models.InventoryData{
		Id: uint64(db.NewID()),
		BaseModel: models.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		IsFrozen: models.FrozenState_Ture,
		Name:     "测试坐标",
		SerialNo: "SNO_004",
		Quantity: 1000,
		Price:    &price,
		Location: sqlca.Point{
			X: 112.34232,
			Y: -20.32432,
		},
	}
	_, _, err = db.Model(&do).Insert()
	if err != nil {
		return log.Errorf(err.Error())
	}
	do.Location.X = 111.23
	do.Location.Y = -21.53
	_, err = db.Model(&do).Select("location").Update()
	if err != nil {
		return log.Errorf(err.Error())
	}
	log.Infof("地理位置坐标操作测试通过")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestUpdatePointByExpress(db *sqlca.Engine) (err error) {
	// 测试通过表达式更新地理位置坐标
	var inventory *models.InventoryData
	_, err = db.Model(&inventory).UseReplica().Query()
	if err != nil {
		return log.Errorf("查询库存失败: %s", err)
	}

	var upmap = map[string]any{
		"location": sqlca.NewExpr("POINT(?, ?)", 113.234, 22.39236),
	}
	rows, err := db.Model(upmap).Table("inventory_data").Id(inventory.Id).Update()
	if err != nil {
		return log.Errorf(err.Error())
	}
	log.Infof("通过表达式更新地理位置坐标，受影响的行数：%d", rows)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestDistributionLock(db *sqlca.Engine) (err error) {
	// 测试分布式锁
	key := fmt.Sprintf("test:inventory_data:product_id:%v", 1)
	unlock, err := db.Lock(key, 10*time.Second)
	if err != nil {
		return log.Errorf(err.Error())
	}
	defer unlock()

	var upmap = map[string]any{
		"location": sqlca.NewExpr("POINT(?, ?)", 116.2, 22.0),
	}
	rows, err := db.Model(upmap).Table("inventory_data").Id(1).Update()
	if err != nil {
		return log.Errorf(err.Error())
	}
	log.Infof("分布式锁测试通过，受影响的行数：%d", rows)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestConditionFromSqlcaEngine(db *sqlca.Engine) (err error) {
	// 测试查询限制
	var dos []*models.InventoryData
	db.Model(&models.InventoryData{}).
		Select("id, name, serial_no, quantity, product_extra").
		Limit(5).
		Desc("created_at")

	db2 := db.Model(&dos).Select("*").Where(db).Where("id > ?", 0)

	var count int64
	if count, err = db2.UseReplica().Query(); err != nil {
		return log.Errorf("数据查询错误：%s", err)
	}
	log.Infof("1.查询结果数据条数: %d", count)
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}

func TestSaveModels(db *sqlca.Engine) (err error) {
	do := &models.InventoryData{
		Id: uint64(db.NewID()),
		BaseModel: models.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		IsFrozen: models.FrozenState_Ture,
		Name:     "测试坐标",
		SerialNo: "SNO_009",
		Quantity: 1200,
		Location: sqlca.Point{
			X: 112.34232,
			Y: -20.32432,
		},
	}
	// 2. 插入用户数据
	users := []*models.User{
		{
			Id: db.NewID().Uint64(),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "test1",
			Email:    "test1@hotmail.com",
		},
		{
			Id: db.NewID().Uint64(),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "test2",
			Email:    "test2@126.com",
		},
		{
			Id: db.NewID().Uint64(),
			BaseModel: models.BaseModel{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			UserName: "test3",
			Email:    "test3@126.com",
		},
	}
	var dos []any
	dos = append(dos, do)
	for _, user := range users {
		dos = append(dos, user)
	}
	if err = db.Save(context.Background(), dos); err != nil {
		return log.Errorf("Save方法数据保存错误：%s", err)
	}
	log.Infof("批量不同对象类型数据保存成功")
	fmt.Println("-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------\n")
	return nil
}
