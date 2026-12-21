package models

import (
	"time"
)

const TableNameInventoryOut = "inventory_out"

const (
	InventoryOutColumn_Id         = "id"
	InventoryOutColumn_IsDeleted  = "is_deleted"
	InventoryOutColumn_DeleteTime = "delete_time"
	InventoryOutColumn_ProductId  = "product_id"
	InventoryOutColumn_OrderNo    = "order_no"
	InventoryOutColumn_UserId     = "user_id"
	InventoryOutColumn_UserName   = "user_name"
	InventoryOutColumn_Quantity   = "quantity"
	InventoryOutColumn_Weight     = "weight"
	InventoryOutColumn_Remark     = "remark"
	InventoryOutColumn_CreateId   = "create_id"
	InventoryOutColumn_CreateName = "create_name"
	InventoryOutColumn_UpdateId   = "update_id"
	InventoryOutColumn_UpdateName = "update_name"
)

type InventoryOut struct {
	Id         uint64     `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	IsDeleted  int8       `json:"is_deleted" gorm:"column:is_deleted;type:tinyint(1);default:0;null;" sqlca:"nullable" db:"is_deleted"`
	DeleteTime *time.Time `json:"delete_time" gorm:"column:delete_time;type:datetime;null;" sqlca:"nullable" db:"delete_time"`
	ProductId  uint64     `json:"product_id" gorm:"column:product_id;type:bigint unsigned;index:i_product_id,priority:1;uniqueIndex:UNIQ_PROD_USER,priority:1;default:0;null;" sqlca:"nullable" db:"product_id"`
	OrderNo    string     `json:"order_no" gorm:"column:order_no;type:varchar(64);uniqueIndex:UNIQ_ORDER_NO,priority:1;null;" sqlca:"nullable" db:"order_no"`
	UserId     uint64     `json:"user_id" gorm:"column:user_id;type:bigint unsigned;index:i_user_id,priority:1;uniqueIndex:UNIQ_PROD_USER,priority:2;default:0;null;" sqlca:"nullable" db:"user_id"`
	UserName   string     `json:"user_name" gorm:"column:user_name;type:varchar(64);index:FULTXT_user_name,priority:1;null;" sqlca:"nullable" db:"user_name"`
	Quantity   float64    `json:"quantity" gorm:"column:quantity;type:decimal(16,6);default:0.000000;null;" sqlca:"nullable" db:"quantity"`
	Weight     float64    `json:"weight" gorm:"column:weight;type:decimal(16,6);default:0.000000;null;" sqlca:"nullable" db:"weight"`
	Remark     string     `json:"remark" gorm:"column:remark;type:varchar(512);null;" sqlca:"nullable" db:"remark"`
	CreateId   uint64     `json:"create_id" gorm:"column:create_id;type:bigint unsigned;default:0;null;" sqlca:"nullable" db:"create_id"`
	CreateName string     `json:"create_name" gorm:"column:create_name;type:varchar(64);null;" sqlca:"nullable" db:"create_name"`
	UpdateId   uint64     `json:"update_id" gorm:"column:update_id;type:bigint unsigned;default:0;null;" sqlca:"nullable" db:"update_id"`
	UpdateName string     `json:"update_name" gorm:"column:update_name;type:varchar(64);null;" sqlca:"nullable" db:"update_name"`
	BaseModel  `json:"base_model" gorm:"embedded"`
}

func (do InventoryOut) DatabaseName() string { return "test" }

func (do InventoryOut) TableName() string { return TableNameInventoryOut }

func (do InventoryOut) GetId() uint64 { return do.Id }

func (do InventoryOut) GetIsDeleted() int8 { return do.IsDeleted }

func (do InventoryOut) GetDeleteTime() *time.Time { return do.DeleteTime }

func (do InventoryOut) GetProductId() uint64 { return do.ProductId }

func (do InventoryOut) GetOrderNo() string { return do.OrderNo }

func (do InventoryOut) GetUserId() uint64 { return do.UserId }

func (do InventoryOut) GetUserName() string { return do.UserName }

func (do InventoryOut) GetQuantity() float64 { return do.Quantity }

func (do InventoryOut) GetWeight() float64 { return do.Weight }

func (do InventoryOut) GetRemark() string { return do.Remark }

func (do InventoryOut) GetCreateId() uint64 { return do.CreateId }

func (do InventoryOut) GetCreateName() string { return do.CreateName }

func (do InventoryOut) GetUpdateId() uint64 { return do.UpdateId }

func (do *InventoryOut) SetId(v uint64) { do.Id = v }

func (do *InventoryOut) SetIsDeleted(v int8) { do.IsDeleted = v }

func (do *InventoryOut) SetDeleteTime(v *time.Time) { do.DeleteTime = v }

func (do *InventoryOut) SetProductId(v uint64) { do.ProductId = v }

func (do *InventoryOut) SetOrderNo(v string) { do.OrderNo = v }

func (do *InventoryOut) SetUserId(v uint64) { do.UserId = v }

func (do *InventoryOut) SetUserName(v string) { do.UserName = v }

func (do *InventoryOut) SetQuantity(v float64) { do.Quantity = v }

func (do *InventoryOut) SetWeight(v float64) { do.Weight = v }

func (do *InventoryOut) SetRemark(v string) { do.Remark = v }

func (do *InventoryOut) SetCreateId(v uint64) { do.CreateId = v }

func (do *InventoryOut) SetCreateName(v string) { do.CreateName = v }

func (do *InventoryOut) SetUpdateId(v uint64) { do.UpdateId = v }

func (do InventoryOut) GetCreatedAt() time.Time { return do.CreatedAt }

func (do InventoryOut) GetUpdatedAt() time.Time { return do.UpdatedAt }

func (do *InventoryOut) SetCreatedAt(v time.Time) { do.CreatedAt = v }

func (do *InventoryOut) SetUpdatedAt(v time.Time) { do.UpdatedAt = v }

func (do *InventoryOut) SetUpdateName(v string) { do.UpdateName = v }

func (do InventoryOut) GetUpdateName() string { return do.UpdateName }
