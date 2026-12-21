package models

import (
	"time"
)

const TableNameUserProfiles = "user_profiles"

const (
	UserProfilesColumn_Id      = "id"
	UserProfilesColumn_UserId  = "user_id"
	UserProfilesColumn_Avatar  = "avatar"
	UserProfilesColumn_Address = "address"
)

type UserProfile struct {
	Id        uint64 `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	UserId    uint64 `json:"user_id" gorm:"column:user_id;type:bigint unsigned;uniqueIndex:idx_user_profiles_user_id,priority:1;null;" sqlca:"nullable" db:"user_id"`
	Avatar    string `json:"avatar" gorm:"column:avatar;type:varchar(512);null;" sqlca:"nullable" db:"avatar"`
	Address   string `json:"address" gorm:"column:address;type:varchar(128);null;" sqlca:"nullable" db:"address"`
	BaseModel `json:"base_model" gorm:"embedded"`
}

func (do UserProfile) DatabaseName() string { return "test" }

func (do UserProfile) TableName() string { return TableNameUserProfiles }

func (do UserProfile) GetId() uint64 { return do.Id }

func (do UserProfile) GetUserId() uint64 { return do.UserId }

func (do UserProfile) GetAvatar() string { return do.Avatar }

func (do *UserProfile) SetId(v uint64) { do.Id = v }

func (do *UserProfile) SetUserId(v uint64) { do.UserId = v }

func (do *UserProfile) SetAvatar(v string) { do.Avatar = v }

func (do UserProfile) GetCreatedAt() time.Time { return do.CreatedAt }

func (do UserProfile) GetUpdatedAt() time.Time { return do.UpdatedAt }

func (do *UserProfile) SetCreatedAt(v time.Time) { do.CreatedAt = v }

func (do *UserProfile) SetUpdatedAt(v time.Time) { do.UpdatedAt = v }

func (do *UserProfile) SetAddress(v string) { do.Address = v }

func (do UserProfile) GetAddress() string { return do.Address }
