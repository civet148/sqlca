package models

import (
	"time"
)

const TableNameInventoryIn = "inventory_in"

const (
	InventoryInColumn_Id         = "id"
	InventoryInColumn_IsDeleted  = "is_deleted"
	InventoryInColumn_DeleteTime = "delete_time"
	InventoryInColumn_ProductId  = "product_id"
	InventoryInColumn_OrderNo    = "order_no"
	InventoryInColumn_UserId     = "user_id"
	InventoryInColumn_UserName   = "user_name"
	InventoryInColumn_Quantity   = "quantity"
	InventoryInColumn_Weight     = "weight"
	InventoryInColumn_Remark     = "remark"
	InventoryInColumn_CreateId   = "create_id"
	InventoryInColumn_CreateName = "create_name"
	InventoryInColumn_UpdateId   = "update_id"
	InventoryInColumn_UpdateName = "update_name"
)

type InventoryIn struct {
	Id         uint64     `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	IsDeleted  int8       `json:"is_deleted" gorm:"column:is_deleted;type:tinyint(1);default:0;null;" sqlca:"nullable" db:"is_deleted"`
	DeleteTime *time.Time `json:"delete_time" gorm:"column:delete_time;type:datetime;null;" sqlca:"nullable" db:"delete_time"`
	ProductId  uint64     `json:"product_id" gorm:"column:product_id;type:bigint unsigned;index:i_p_u,priority:2;index:idx_prod_create_id,priority:1;null;" sqlca:"nullable" db:"product_id"`
	OrderNo    string     `json:"order_no" gorm:"column:order_no;type:varchar(64);uniqueIndex:UNIQ_ORDER_NO,priority:1;null;" sqlca:"nullable" db:"order_no"`
	UserId     uint64     `json:"user_id" gorm:"column:user_id;type:bigint unsigned;index:i_p_u,priority:1;default:0;null;" sqlca:"nullable" db:"user_id"`
	UserName   string     `json:"user_name" gorm:"column:user_name;type:varchar(64);null;" sqlca:"nullable" db:"user_name"`
	Quantity   float64    `json:"quantity" gorm:"column:quantity;type:decimal(16,6);default:0.000000;null;" sqlca:"nullable" db:"quantity"`
	Weight     float64    `json:"weight" gorm:"column:weight;type:decimal(16,6);default:0.000000;null;" sqlca:"nullable" db:"weight"`
	Remark     string     `json:"remark" gorm:"column:remark;type:varchar(512);null;" sqlca:"nullable" db:"remark"`
	CreateId   uint64     `json:"create_id" gorm:"column:create_id;type:bigint unsigned;index:idx_prod_create_id,priority:2;default:0;null;" sqlca:"nullable" db:"create_id"`
	CreateName string     `json:"create_name" gorm:"column:create_name;type:varchar(64);null;" sqlca:"nullable" db:"create_name"`
	UpdateId   uint64     `json:"update_id" gorm:"column:update_id;type:bigint unsigned;default:0;null;" sqlca:"nullable" db:"update_id"`
	UpdateName string     `json:"update_name" gorm:"column:update_name;type:varchar(64);null;" sqlca:"nullable" db:"update_name"`
	BaseModel  `json:"base_model" gorm:"embedded"`
}

func (do InventoryIn) DatabaseName() string { return "test" }

func (do InventoryIn) TableName() string { return TableNameInventoryIn }

func (do InventoryIn) GetId() uint64 { return do.Id }

func (do InventoryIn) GetIsDeleted() int8 { return do.IsDeleted }

func (do InventoryIn) GetDeleteTime() *time.Time { return do.DeleteTime }

func (do InventoryIn) GetProductId() uint64 { return do.ProductId }

func (do InventoryIn) GetOrderNo() string { return do.OrderNo }

func (do InventoryIn) GetUserId() uint64 { return do.UserId }

func (do InventoryIn) GetUserName() string { return do.UserName }

func (do InventoryIn) GetQuantity() float64 { return do.Quantity }

func (do InventoryIn) GetWeight() float64 { return do.Weight }

func (do InventoryIn) GetRemark() string { return do.Remark }

func (do InventoryIn) GetCreateId() uint64 { return do.CreateId }

func (do InventoryIn) GetCreateName() string { return do.CreateName }

func (do InventoryIn) GetUpdateId() uint64 { return do.UpdateId }

func (do InventoryIn) GetUpdateName() string { return do.UpdateName }

func (do *InventoryIn) SetId(v uint64) { do.Id = v }

func (do *InventoryIn) SetIsDeleted(v int8) { do.IsDeleted = v }

func (do *InventoryIn) SetDeleteTime(v *time.Time) { do.DeleteTime = v }

func (do *InventoryIn) SetProductId(v uint64) { do.ProductId = v }

func (do *InventoryIn) SetOrderNo(v string) { do.OrderNo = v }

func (do *InventoryIn) SetUserId(v uint64) { do.UserId = v }

func (do *InventoryIn) SetUserName(v string) { do.UserName = v }

func (do *InventoryIn) SetQuantity(v float64) { do.Quantity = v }

func (do *InventoryIn) SetWeight(v float64) { do.Weight = v }

func (do *InventoryIn) SetRemark(v string) { do.Remark = v }

func (do *InventoryIn) SetCreateId(v uint64) { do.CreateId = v }

func (do *InventoryIn) SetCreateName(v string) { do.CreateName = v }

func (do *InventoryIn) SetUpdateId(v uint64) { do.UpdateId = v }

func (do InventoryIn) GetCreatedAt() time.Time { return do.CreatedAt }

func (do InventoryIn) GetUpdatedAt() time.Time { return do.UpdatedAt }

func (do *InventoryIn) SetCreatedAt(v time.Time) { do.CreatedAt = v }

func (do *InventoryIn) SetUpdatedAt(v time.Time) { do.UpdatedAt = v }

func (do *InventoryIn) SetUpdateName(v string) { do.UpdateName = v }
