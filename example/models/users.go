package models

import (
	"github.com/civet148/sqlca/v3"
)

const TableNameUsers = "users"

const (
	UsersColumn_Id        = "id"
	UsersColumn_UserName  = "user_name"
	UsersColumn_State     = "state"
	UsersColumn_Email     = "email"
	UsersColumn_ExtraData = "extra_data"
	UsersColumn_LeftVal   = "left_val"
	UsersColumn_RightVal  = "right_val"
	UsersColumn_Depth     = "depth"
	UsersColumn_ParentId  = "parent_id"
	UsersColumn_RootPath  = "root_path"
)

const (
	USERS_COLUMN_ID         = "id"
	USERS_COLUMN_CREATED_AT = "created_at"
	USERS_COLUMN_UPDATED_AT = "updated_at"
	USERS_COLUMN_USER_NAME  = "user_name"
	USERS_COLUMN_EMAIL      = "email"
)

type User struct {
	Id            uint64                              `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	UserName      string                              `json:"user_name" gorm:"column:user_name;type:varchar(32);uniqueIndex:idx_users_user_name,priority:1;null;" sqlca:"nullable" db:"user_name"`
	State         int8                                `json:"state" gorm:"column:state;type:tinyint(1);default:0;null;" sqlca:"nullable" db:"state"`
	Email         string                              `json:"email" gorm:"column:email;type:varchar(64);uniqueIndex:idx_users_email,priority:1;null;" sqlca:"nullable" db:"email"`
	ExtraData     struct{}                            `json:"extra_data" gorm:"column:extra_data;type:json;serializer:json;null;" sqlca:"nullable" db:"extra_data"`
	LeftVal       int64                               `json:"left_val" gorm:"column:left_val;type:bigint;index:idx_users_left_val,priority:1;null;" sqlca:"nullable"`
	RightVal      int64                               `json:"right_val" gorm:"column:right_val;type:bigint;index:idx_users_right_val,priority:1;null;" sqlca:"nullable"`
	Depth         int64                               `json:"depth" gorm:"column:depth;type:bigint;null;" sqlca:"nullable"`
	ParentId      int64                               `json:"parent_id" gorm:"column:parent_id;type:bigint;default:0;null;" sqlca:"nullable"`
	RootPath      any                                 `json:"root_path" gorm:"column:root_path;type:json;serializer:json;null;" sqlca:"nullable"`
	Roles         []*Role                             `json:"roles,omitempty" db:"-" gorm:"many2many:user_roles;"` // 用户角色列表
	Profile       UserProfile                         `json:"profile,omitempty" db:"-" gorm:"foreignKey:UserId;"`  // 用户资料明细
	BaseModel     `json:"base_model" gorm:"embedded"` // 基础模型(嵌入结构体)
	sqlca.LrvTree `json:"-" gorm:"embedded"`          // 左右值树(嵌入结构体)
}

func (do User) DatabaseName() string { return "test" }

func (do User) TableName() string { return TableNameUsers }

func (do User) GetId() uint64 { return do.Id }

func (do User) GetUserName() string { return do.UserName }

func (do User) GetState() int8 { return do.State }

func (do User) GetEmail() string { return do.Email }

func (do User) GetExtraData() struct{} { return do.ExtraData }

func (do User) GetLeftVal() int64 { return do.LeftVal }

func (do User) GetRightVal() int64 { return do.RightVal }

func (do User) GetDepth() int64 { return do.Depth }

func (do User) GetParentId() int64 { return do.ParentId }

func (do *User) SetId(v uint64) { do.Id = v }

func (do *User) SetUserName(v string) { do.UserName = v }

func (do *User) SetState(v int8) { do.State = v }

func (do *User) SetEmail(v string) { do.Email = v }

func (do *User) SetExtraData(v struct{}) { do.ExtraData = v }

func (do *User) SetLeftVal(v int64) { do.LeftVal = v }

func (do *User) SetRightVal(v int64) { do.RightVal = v }

func (do *User) SetDepth(v int64) { do.Depth = v }

func (do *User) SetParentId(v int64) { do.ParentId = v }

func (do *User) AfterQueryData(db *sqlca.Engine, ok bool) error {
	do.isExist = true
	return nil
}

func (do *User) SetRootPath(v any) { do.RootPath = v }

func (do User) GetRootPath() any { return do.RootPath }
